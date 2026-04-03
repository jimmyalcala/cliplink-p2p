package main

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/medanosoft/cliplink/internal/logger"
	"github.com/medanosoft/cliplink/internal/p2p"
	"github.com/medanosoft/cliplink/internal/service"
)

var version = "1.0.0"
var buildTime = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "connect":
			runConnect()
		case "start":
			runStart()
		case "stop":
			runStop()
		case "restart":
			runRestart()
		case "status":
			runStatus()
		case "logs":
			runLogs()
		case "install":
			runInstall()
		case "uninstall":
			runUninstall()
		case "run":
			// Internal: used by 'start' to run in background
			runDaemon()
		case "version", "--version", "-v":
			fmt.Printf("ClipLink v%s build %s (%s/%s)\n", version, buildTime, runtime.GOOS, runtime.GOARCH)
		case "help", "--help", "-h":
			printHelp()
		default:
			fmt.Printf("  Unknown command: %s\n", os.Args[1])
			fmt.Println("  Run 'cliplink help' for usage.")
			os.Exit(1)
		}
		return
	}

	printHelp()
}

// ─── flag parsing ─────────────────────────────────────────────────────

func parseFlags() (peerAddr, password string) {
	args := os.Args[2:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--password", "-p":
			if i+1 < len(args) {
				password = args[i+1]
				i++
			}
		default:
			if !strings.HasPrefix(args[i], "-") && peerAddr == "" {
				peerAddr = args[i]
			}
		}
	}
	return
}

// ─── connect (foreground, interactive) ────────────────────────────────

func runConnect() {
	log := logger.New(slog.LevelDebug)
	peerAddr, password := parseFlags()

	if password == "" {
		reader := bufio.NewReader(os.Stdin)
		fmt.Println()
		fmt.Println("  ╔═══════════════════════════════╗")
		fmt.Println("  ║       ClipLink — Connect       ║")
		fmt.Println("  ╚═══════════════════════════════╝")
		fmt.Println()
		fmt.Print("  Encryption password: ")
		line, _ := reader.ReadString('\n')
		password = strings.TrimSpace(line)
		if password == "" {
			fmt.Println("  Password is required for encryption.")
			os.Exit(1)
		}
		fmt.Println()
	}

	runNode(log, peerAddr, password)
}

// ─── start (background service) ──────────────────────────────────────

func runStart() {
	_, password := parseFlags()
	if password == "" {
		fmt.Println("  Password is required for background mode.")
		fmt.Println("  Usage: cliplink start -p <password>")
		fmt.Println("  Or:    cliplink start <ip> -p <password>")
		os.Exit(1)
	}

	if running, pid := service.IsRunning(); running {
		fmt.Printf("  ClipLink is already running (PID %d).\n", pid)
		return
	}

	if err := service.EnsureDir(); err != nil {
		fmt.Printf("  Error: %v\n", err)
		os.Exit(1)
	}

	logFile, _ := service.Paths()

	logOut, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		fmt.Printf("  Error opening log file: %v\n", err)
		os.Exit(1)
	}

	selfPath, err := os.Executable()
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
		os.Exit(1)
	}

	// Build args: run [ip] -p password
	args := []string{"run"}
	args = append(args, os.Args[2:]...)

	cmd := exec.Command(selfPath, args...)
	cmd.Stdout = logOut
	cmd.Stderr = logOut
	cmd.Stdin = nil
	setSysProcAttr(cmd)

	if err := cmd.Start(); err != nil {
		fmt.Printf("  Error starting: %v\n", err)
		os.Exit(1)
	}

	pid := cmd.Process.Pid
	service.WritePID(pid)
	cmd.Process.Release()

	fmt.Printf("  ClipLink started (PID %d).\n", pid)
	fmt.Printf("  Logs: %s\n", logFile)

	// Show IPs for the peer to connect
	ips := p2p.GetLocalIPs()
	if len(ips) > 0 {
		fmt.Println()
		fmt.Println("  Connect from the other device:")
		for _, ip := range ips {
			fmt.Printf("    cliplink connect %s -p <same-password>\n", ip)
		}
	}
}

// ─── stop ─────────────────────────────────────────────────────────────

func runStop() {
	running, pid := service.IsRunning()
	if !running {
		fmt.Println("  ClipLink is not running.")
		return
	}
	if err := service.StopProcess(); err != nil {
		fmt.Printf("  Error stopping: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  ClipLink stopped (PID %d).\n", pid)
}

// ─── restart ──────────────────────────────────────────────────────────

func runRestart() {
	if running, _ := service.IsRunning(); running {
		runStop()
		// Wait for process to exit
		for i := 0; i < 10; i++ {
			if running, _ := service.IsRunning(); !running {
				break
			}
			time.Sleep(300 * time.Millisecond)
		}
	}
	runStart()
}

// ─── status ───────────────────────────────────────────────────────────

func runStatus() {
	running, pid := service.IsRunning()
	logFile, _ := service.Paths()

	status := "stopped"
	if running {
		status = fmt.Sprintf("running (PID %d)", pid)
	}

	fmt.Println()
	fmt.Println("  ClipLink")
	fmt.Println("  ────────")
	autostart := "no"
	if service.IsAutostartInstalled() {
		autostart = "yes"
	}

	fmt.Printf("  Version:   v%s (build %s)\n", version, buildTime)
	fmt.Printf("  Status:    %s\n", status)
	fmt.Printf("  Autostart: %s\n", autostart)

	// Show mode and connected peers if running
	if running {
		si := service.ReadStatus()
		if si != nil {
			fmt.Printf("  Mode:      %s\n", si.Mode)
			if len(si.Peers) > 0 {
				for _, peer := range si.Peers {
					fmt.Printf("  Peer:      %s\n", peer)
				}
			}
		}
	}

	fmt.Printf("  Logs:      %s\n", logFile)

	ips := p2p.GetLocalIPs()
	if len(ips) > 0 {
		fmt.Println()
		fmt.Println("  Network IPs:")
		for _, ip := range ips {
			fmt.Printf("    %s\n", ip)
		}
	}
	fmt.Println()
}

// ─── logs ─────────────────────────────────────────────────────────────

func runLogs() {
	logFile, _ := service.Paths()

	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		fmt.Println("  No logs yet.")
		return
	}

	follow := false
	lines := "50"
	for _, arg := range os.Args[2:] {
		if arg == "-f" || arg == "--follow" {
			follow = true
		} else {
			lines = arg
		}
	}

	if follow {
		if runtime.GOOS == "windows" {
			cmd := exec.Command("powershell", "-NoProfile", "-Command",
				fmt.Sprintf("Get-Content -Path '%s' -Tail 50 -Wait", logFile))
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		} else {
			cmd := exec.Command("tail", "-f", logFile)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		}
	} else {
		if runtime.GOOS == "windows" {
			cmd := exec.Command("powershell", "-NoProfile", "-Command",
				fmt.Sprintf("Get-Content -Path '%s' -Tail %s", logFile, lines))
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		} else {
			cmd := exec.Command("tail", "-n", lines, logFile)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
		}
	}
}

// ─── install (autostart on boot) ──────────────────────────────────────

func runInstall() {
	peerAddr, password := parseFlags()
	if password == "" {
		fmt.Println("  Password is required.")
		fmt.Println("  Usage: cliplink install -p <password>")
		fmt.Println("  Or:    cliplink install <ip> -p <password>")
		os.Exit(1)
	}

	execPath, err := os.Executable()
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
		os.Exit(1)
	}

	if err := service.InstallAutostart(execPath, peerAddr, password); err != nil {
		fmt.Printf("  Error installing autostart: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("  Autostart installed.")

	// Also start now if not already running
	if running, _ := service.IsRunning(); !running {
		fmt.Println("  Starting now...")
		// Reuse os.Args to pass the same flags to start
		runStart()
	} else {
		fmt.Println("  Already running.")
	}

	fmt.Println()
	fmt.Println("  To remove: cliplink uninstall")
}

func runUninstall() {
	if !service.IsAutostartInstalled() {
		fmt.Println("  Autostart is not installed.")
		return
	}

	if err := service.UninstallAutostart(); err != nil {
		fmt.Printf("  Error removing autostart: %v\n", err)
		os.Exit(1)
	}

	// Also stop if running
	if running, _ := service.IsRunning(); running {
		runStop()
	}

	fmt.Println("  Autostart removed. ClipLink will no longer start on login.")
}

// ─── daemon (internal, used by start) ─────────────────────────────────

func runDaemon() {
	log := logger.New(slog.LevelDebug)
	peerAddr, password := parseFlags()

	if password == "" {
		log.Error("no password provided")
		os.Exit(1)
	}

	service.WritePID(os.Getpid())
	defer service.RemovePID()
	defer service.RemoveStatus()

	runNode(log, peerAddr, password)
}

// ─── shared node runner ───────────────────────────────────────────────

func runNode(log *slog.Logger, peerAddr, password string) {
	deviceID, _ := os.Hostname()
	node := p2p.NewNode(p2p.DefaultPort, deviceID, password, log)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Info("shutting down")
		cancel()
		time.Sleep(2 * time.Second)
		os.Exit(0)
	}()

	if peerAddr != "" {
		node.ConnectToPeer(ctx, peerAddr)
	}

	if err := node.Start(ctx); err != nil {
		log.Error("error", "error", err)
	}
}

// ─── help ─────────────────────────────────────────────────────────────

func printHelp() {
	fmt.Println()
	fmt.Println("  ClipLink — Clipboard sync between devices")
	fmt.Println()
	fmt.Println("  Interactive:")
	fmt.Println("    cliplink connect                          Listen for connections")
	fmt.Println("    cliplink connect <ip>                     Connect to a device")
	fmt.Println()
	fmt.Println("  Background service:")
	fmt.Println("    cliplink start -p <password>              Start listening in background")
	fmt.Println("    cliplink start <ip> -p <password>         Start and connect in background")
	fmt.Println("    cliplink stop                             Stop background service")
	fmt.Println("    cliplink restart <ip> -p <password>       Restart service")
	fmt.Println("    cliplink status                           Show if running")
	fmt.Println("    cliplink logs                             View recent logs")
	fmt.Println("    cliplink logs -f                          Follow logs in real time")
	fmt.Println()
	fmt.Println("  Autostart (run on login):")
	fmt.Println("    cliplink install -p <password>            Start on login (listener)")
	fmt.Println("    cliplink install <ip> -p <password>       Start on login (connect to peer)")
	fmt.Println("    cliplink uninstall                        Remove autostart")
	fmt.Println()
	fmt.Println("  Other:")
	fmt.Println("    cliplink version                          Show version")
	fmt.Println("    cliplink help                             Show this help")
	fmt.Println()
	fmt.Println("  How to use:")
	fmt.Println("    1. On device A:  cliplink connect")
	fmt.Println("    2. On device B:  cliplink connect <device-A-ip>")
	fmt.Println("    3. Enter the same password on both")
	fmt.Println("    4. Copy on one, paste on the other")
	fmt.Println()
}
