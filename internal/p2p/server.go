package p2p

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/medanosoft/cliplink/internal/clipboard"
	"github.com/medanosoft/cliplink/internal/crypto"
	"github.com/medanosoft/cliplink/internal/service"
	"github.com/medanosoft/cliplink/internal/hashing"
)

const (
	DefaultPort    = 19283
	pollInterval   = 500 * time.Millisecond
	debounceWindow = 2 * time.Second
)

// Message is sent between peers.
type Message struct {
	Type      string `json:"type"` // "clipboard"
	Content   string `json:"content"`
	Hash      string `json:"hash"`
	DeviceID  string `json:"device_id"`
	Timestamp int64  `json:"timestamp"`
}

// Node is a P2P clipboard sync node that can both serve and connect to peers.
type Node struct {
	port       int
	deviceID   string
	encKey     []byte
	logger     *slog.Logger

	mu             sync.RWMutex
	peers          map[*websocket.Conn]string // conn -> remote addr
	lastLocalHash  string
	lastRemoteHash string
	lastRemoteAt   time.Time
}

// NewNode creates a new P2P node.
func NewNode(port int, deviceID string, password string, logger *slog.Logger) *Node {
	return &Node{
		port:     port,
		deviceID: deviceID,
		encKey:   crypto.DeriveKey(password),
		logger:   logger,
		peers:    make(map[*websocket.Conn]string),
	}
}

// GetLocalIPs returns all non-loopback IPv4 addresses.
func GetLocalIPs() []string {
	return getLocalIPs()
}

func getLocalIPs() []string {
	var ips []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ips
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() && ipNet.IP.To4() != nil {
			ips = append(ips, ipNet.IP.String())
		}
	}
	return ips
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Start runs the P2P node: listens for incoming connections and watches clipboard.
func (n *Node) Start(ctx context.Context) error {
	// Start WebSocket server
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			n.logger.Error("p2p: upgrade failed", "error", err)
			return
		}
		n.handlePeer(ctx, conn, r.RemoteAddr)
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", n.port),
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		server.Close()
	}()

	// Start clipboard watcher
	go n.watchClipboard(ctx)

	// Show local IPs so the user knows what to connect to
	ips := getLocalIPs()
	n.logger.Info("p2p: listening", "port", n.port)
	for _, ip := range ips {
		n.logger.Info("p2p: connect from other device with:", "command", fmt.Sprintf("cliplink connect %s", ip))
	}
	n.logger.Info("p2p: waiting for peer connections...")

	// Write initial status
	service.WriteStatus(service.StatusInfo{Mode: "listening"})

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		return fmt.Errorf("p2p server: %w", err)
	}
	return nil
}

// ConnectToPeer connects to a remote peer with auto-reconnect.
func (n *Node) ConnectToPeer(ctx context.Context, addr string) {
	go n.connectLoop(ctx, addr)
}

func (n *Node) connectLoop(ctx context.Context, addr string) {
	url := fmt.Sprintf("ws://%s:%d/ws", addr, n.port)
	delay := 1 * time.Second
	maxDelay := 10 * time.Second

	for {
		if ctx.Err() != nil {
			return
		}

		n.logger.Info("p2p: connecting to peer", "addr", addr)

		conn, _, err := websocket.DefaultDialer.DialContext(ctx, url, nil)
		if err != nil {
			n.logger.Warn("p2p: could not connect, retrying", "addr", addr, "in", delay)
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			delay *= 2
			if delay > maxDelay {
				delay = maxDelay
			}
			continue
		}

		// Connected — reset delay
		delay = 1 * time.Second
		n.logger.Info("p2p: connected to peer", "addr", addr)

		// handlePeer blocks until the connection drops
		n.handlePeer(ctx, conn, addr)

		if ctx.Err() != nil {
			return
		}

		n.logger.Warn("p2p: connection lost, reconnecting", "addr", addr, "in", delay)
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

func (n *Node) handlePeer(ctx context.Context, conn *websocket.Conn, addr string) {
	n.mu.Lock()
	n.peers[conn] = addr
	n.mu.Unlock()
	n.updateStatus()

	n.logger.Info("p2p: peer connected", "addr", addr)

	defer func() {
		conn.Close()
		n.mu.Lock()
		delete(n.peers, conn)
		n.mu.Unlock()
		n.updateStatus()
		n.logger.Info("p2p: peer disconnected", "addr", addr)
	}()

	// Close when context cancelled
	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	for {
		_, raw, err := conn.ReadMessage()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			return
		}

		var msg Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		if msg.Type == "clipboard" && msg.DeviceID != n.deviceID {
			n.handleRemoteClipboard(msg)
		}
	}
}

func (n *Node) handleRemoteClipboard(msg Message) {
	n.mu.RLock()
	if msg.Hash == n.lastRemoteHash {
		n.mu.RUnlock()
		return
	}
	n.mu.RUnlock()

	// Decrypt
	content, err := crypto.Decrypt(msg.Content, n.encKey)
	if err != nil {
		n.logger.Error("p2p: decrypt failed", "error", err)
		return
	}

	n.logger.Info("p2p: received clipboard", "from", msg.DeviceID, "hash", msg.Hash[:12])

	// Write to local clipboard
	if err := clipboard.WriteText(content); err != nil {
		n.logger.Error("p2p: write clipboard failed", "error", err)
		return
	}

	// Update state
	n.mu.Lock()
	n.lastRemoteHash = msg.Hash
	n.lastLocalHash = msg.Hash
	n.lastRemoteAt = time.Now()
	n.mu.Unlock()
}

func (n *Node) watchClipboard(ctx context.Context) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	// Seed
	if content, err := clipboard.ReadText(); err == nil && content != "" {
		hash := hashing.SHA256(content)
		n.mu.Lock()
		n.lastLocalHash = hash
		n.mu.Unlock()
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n.pollClipboard()
		}
	}
}

func (n *Node) pollClipboard() {
	content, err := clipboard.ReadText()
	if err != nil || content == "" {
		return
	}

	hash := hashing.SHA256(content)

	n.mu.RLock()
	if hash == n.lastLocalHash {
		n.mu.RUnlock()
		return
	}
	// Skip if this came from a remote write recently
	if hash == n.lastRemoteHash || time.Since(n.lastRemoteAt) < debounceWindow {
		n.mu.RUnlock()
		return
	}
	n.mu.RUnlock()

	n.mu.Lock()
	n.lastLocalHash = hash
	n.mu.Unlock()

	// Encrypt
	encrypted, err := crypto.Encrypt(content, n.encKey)
	if err != nil {
		n.logger.Error("p2p: encrypt failed", "error", err)
		return
	}

	msg := Message{
		Type:      "clipboard",
		Content:   encrypted,
		Hash:      hash,
		DeviceID:  n.deviceID,
		Timestamp: time.Now().UnixMilli(),
	}

	n.logger.Info("p2p: sending clipboard", "hash", hash[:12])
	n.broadcast(msg)
}

func (n *Node) broadcast(msg Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	n.mu.RLock()
	defer n.mu.RUnlock()

	for conn := range n.peers {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			n.logger.Debug("p2p: send failed to peer", "error", err)
		}
	}
}

func (n *Node) updateStatus() {
	n.mu.RLock()
	defer n.mu.RUnlock()

	var peers []string
	for _, addr := range n.peers {
		peers = append(peers, addr)
	}

	mode := "listening"
	if len(peers) > 0 {
		mode = "connected"
	}

	service.WriteStatus(service.StatusInfo{
		Mode:  mode,
		Peers: peers,
	})
}
