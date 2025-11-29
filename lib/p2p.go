package lib

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
	"github.com/multiformats/go-multiaddr"
)

const (
	ServiceTag         = "shadowy-p2p"
	P2PIdentityKeyPath = ".sn/p2p_identity.key" // Persistent peer identity
)

// loadOrCreateIdentity loads a persistent libp2p identity or creates a new one
func loadOrCreateIdentity() (crypto.PrivKey, error) {
	// Expand home directory
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}
	keyPath := filepath.Join(home, P2PIdentityKeyPath)

	// Try to load existing identity
	if _, err := os.Stat(keyPath); err == nil {
		keyData, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read identity key: %w", err)
		}

		privKey, err := crypto.UnmarshalPrivateKey(keyData)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal identity key: %w", err)
		}

		peerID, err := peer.IDFromPrivateKey(privKey)
		if err != nil {
			return nil, fmt.Errorf("failed to derive peer ID: %w", err)
		}

		fmt.Printf("[P2P] Loaded persistent identity: %s\n", peerID.String())
		return privKey, nil
	}

	// Generate new identity
	privKey, _, err := crypto.GenerateKeyPair(crypto.Ed25519, -1)
	if err != nil {
		return nil, fmt.Errorf("failed to generate identity key: %w", err)
	}

	// Marshal and save to disk
	keyData, err := crypto.MarshalPrivateKey(privKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal identity key: %w", err)
	}

	// Ensure directory exists
	keyDir := filepath.Dir(keyPath)
	if err := os.MkdirAll(keyDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create identity directory: %w", err)
	}

	// Write with restrictive permissions
	if err := os.WriteFile(keyPath, keyData, 0600); err != nil {
		return nil, fmt.Errorf("failed to write identity key: %w", err)
	}

	peerID, err := peer.IDFromPrivateKey(privKey)
	if err != nil {
		return nil, fmt.Errorf("failed to derive peer ID: %w", err)
	}

	fmt.Printf("[P2P] Created new persistent identity: %s (saved to %s)\n", peerID.String(), keyPath)
	return privKey, nil
}

// P2PNode represents a libp2p network node
type P2PNode struct {
	Host     host.Host
	ctx      context.Context
	cancel   context.CancelFunc
	peers    map[peer.ID]peer.AddrInfo
	peerLock sync.RWMutex
}

// discoveryNotifee implements the mdns.Notifee interface for peer discovery
type discoveryNotifee struct {
	node *P2PNode
}

func (n *discoveryNotifee) HandlePeerFound(pi peer.AddrInfo) {
	// Skip if it's ourselves
	if pi.ID == n.node.Host.ID() {
		return
	}

	// Check if already connected
	if n.node.Host.Network().Connectedness(pi.ID) == 1 { // 1 = Connected
		return
	}

	n.node.peerLock.Lock()
	n.node.peers[pi.ID] = pi
	n.node.peerLock.Unlock()

	fmt.Printf("[P2P] Discovered peer: %s\n", pi.ID.String())

	// Try to connect with retries (to handle simultaneous dial issues)
	go func() {
		maxRetries := 5
		for i := 0; i < maxRetries; i++ {
			if n.node.Host.Network().Connectedness(pi.ID) == 1 {
				fmt.Printf("[P2P] Successfully connected to peer: %s\n", pi.ID.String())
				return
			}

			err := n.node.Host.Connect(context.Background(), pi)
			if err == nil {
				fmt.Printf("[P2P] Successfully connected to peer: %s\n", pi.ID.String())
				return
			}

			if i == maxRetries-1 {
				fmt.Printf("[P2P] Failed to connect to peer %s after %d attempts: %v\n", pi.ID.String(), maxRetries, err)
				return
			}

			// Wait before retry (exponential backoff)
			backoff := time.Duration(100*(i+1)) * time.Millisecond
			time.Sleep(backoff)
		}
	}()
}

// NewP2PNode creates a new libp2p node
func NewP2PNode(listenPort int) (*P2PNode, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Load or create persistent identity
	privKey, err := loadOrCreateIdentity()
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to load identity: %w", err)
	}

	// Create multiaddr for listening
	listenAddr, err := multiaddr.NewMultiaddr(fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", listenPort))
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create listen address: %w", err)
	}

	// Create libp2p host with persistent identity
	h, err := libp2p.New(
		libp2p.Identity(privKey),             // Use persistent identity
		libp2p.ListenAddrs(listenAddr),
		libp2p.DisableRelay(), // We don't need relay for local network
	)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create libp2p host: %w", err)
	}

	node := &P2PNode{
		Host:   h,
		ctx:    ctx,
		cancel: cancel,
		peers:  make(map[peer.ID]peer.AddrInfo),
	}

	// Setup mDNS discovery (for local network)
	discoveryService := mdns.NewMdnsService(h, ServiceTag, &discoveryNotifee{node})
	if err := discoveryService.Start(); err != nil {
		h.Close()
		cancel()
		return nil, fmt.Errorf("failed to start mDNS discovery: %w", err)
	}

	fmt.Printf("[P2P] Node started with ID: %s\n", h.ID().String())
	fmt.Printf("[P2P] Listening on: %v\n", h.Addrs())

	return node, nil
}

// GetPeers returns the list of connected peers
func (n *P2PNode) GetPeers() []peer.ID {
	n.peerLock.RLock()
	defer n.peerLock.RUnlock()

	peers := make([]peer.ID, 0, len(n.peers))
	for id := range n.peers {
		// Only include if we're actually connected
		if n.Host.Network().Connectedness(id) == 1 { // 1 = Connected
			peers = append(peers, id)
		}
	}
	return peers
}

// PrintPeerStatus prints current peer connection status
func (n *P2PNode) PrintPeerStatus() {
	peers := n.GetPeers()
	fmt.Printf("\n[P2P] Connected to %d peers:\n", len(peers))
	for _, p := range peers {
		fmt.Printf("  - %s\n", p.String())
	}
	fmt.Println()
}

// WaitForPeers waits until we have at least minPeers connected
func (n *P2PNode) WaitForPeers(minPeers int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for peers (have %d, want %d)", len(n.GetPeers()), minPeers)
		}

		peers := n.GetPeers()
		if len(peers) >= minPeers {
			return nil
		}

		select {
		case <-ticker.C:
			fmt.Printf("[P2P] Waiting for peers... (have %d, want %d)\n", len(peers), minPeers)
		case <-n.ctx.Done():
			return fmt.Errorf("context cancelled")
		}
	}
}

// ConnectToPeer manually connects to a peer by multiaddr string
func (n *P2PNode) ConnectToPeer(addrStr string) error {
	maddr, err := multiaddr.NewMultiaddr(addrStr)
	if err != nil {
		return fmt.Errorf("invalid multiaddr: %w", err)
	}

	// Try to parse as full peer info with peer ID
	peerInfo, err := peer.AddrInfoFromP2pAddr(maddr)
	if err != nil {
		// If no peer ID in multiaddr, try connecting directly to the address
		// and discover the peer ID during connection
		return n.ConnectToPeerAddr(addrStr)
	}

	if err := n.Host.Connect(n.ctx, *peerInfo); err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	n.peerLock.Lock()
	n.peers[peerInfo.ID] = *peerInfo
	n.peerLock.Unlock()

	fmt.Printf("[P2P] Manually connected to peer: %s\n", peerInfo.ID.String())
	return nil
}

// ConnectToPeerAddr connects to a peer using just an address (IP:PORT)
// without knowing the peer ID in advance. The peer ID is discovered via HTTP.
func (n *P2PNode) ConnectToPeerAddr(addrStr string) error {
	maddr, err := multiaddr.NewMultiaddr(addrStr)
	if err != nil {
		return fmt.Errorf("invalid multiaddr: %w", err)
	}

	// Extract IP and port from multiaddr
	var ipAddr, port string
	multiaddr.ForEach(maddr, func(c multiaddr.Component) bool {
		switch c.Protocol().Code {
		case multiaddr.P_IP4:
			ipAddr = c.Value()
		case multiaddr.P_TCP:
			port = c.Value()
		}
		return true
	})

	if ipAddr == "" || port == "" {
		return fmt.Errorf("invalid multiaddr: missing IP or port")
	}

	// Try to discover peer ID via HTTP API
	peerID, err := n.discoverPeerIDViaHTTP(ipAddr, port)
	if err != nil {
		return fmt.Errorf("failed to discover peer ID for %s:%s: %w (hint: use PEERID@IP:PORT format for authenticated connections)", ipAddr, port, err)
	}

	// Now connect with the discovered peer ID
	fullAddr := fmt.Sprintf("%s/p2p/%s", addrStr, peerID)
	return n.ConnectToPeer(fullAddr)
}

// discoverPeerIDViaHTTP attempts to discover a peer's ID by querying its HTTP API
func (n *P2PNode) discoverPeerIDViaHTTP(ip, port string) (string, error) {
	// Try common API ports and endpoints
	attempts := []string{
		fmt.Sprintf("http://%s:%s/api/peer/id", ip, port),
		fmt.Sprintf("http://%s:6969/api/peer/id", ip),  // Default API port
		fmt.Sprintf("http://%s:8080/api/peer/id", ip),  // Alternative API port
	}

	client := &http.Client{Timeout: 5 * time.Second}

	for _, url := range attempts {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				continue
			}

			peerID := strings.TrimSpace(string(body))
			if peerID != "" && strings.HasPrefix(peerID, "12D3Koo") {
				return peerID, nil
			}
		}
	}

	return "", fmt.Errorf("could not discover peer ID via HTTP")
}

// Close shuts down the P2P node
func (n *P2PNode) Close() error {
	n.cancel()
	return n.Host.Close()
}
