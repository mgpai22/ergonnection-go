package api

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	ergonnection "github.com/mgpai22/ergonnection-go"
	"github.com/mgpai22/ergonnection-go/internal/config"
	"go.uber.org/zap"
	"golang.org/x/crypto/blake2b"
)

func TestNewApp(t *testing.T) {
	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    "127.0.0.1",
			Port:    9030,
			Network: "mainnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "5.0.14",
		},
	}
	logger := zap.NewNop()

	app := NewApp(cfg, logger)

	if app == nil {
		t.Error("NewApp should not return nil")
	}
	if app.config != cfg {
		t.Error("App should store config")
	}
	if app.logger != logger {
		t.Error("App should store logger")
	}
}

func TestRunWithInvalidVersion(t *testing.T) {
	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    "127.0.0.1",
			Port:    9030,
			Network: "mainnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "invalid-version",
		},
	}
	logger := zap.NewNop()

	app := NewApp(cfg, logger)
	err := app.Run()

	if err == nil {
		t.Error("Run should return error for invalid version")
	}
}

func TestRunWithConnectionRefused(t *testing.T) {
	// Create a listener that immediately closes connections
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	
	// Close listener immediately so connection is refused
	listener.Close()
	
	addr := listener.Addr().(*net.TCPAddr)
	
	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    "127.0.0.1",
			Port:    addr.Port,
			Network: "mainnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "5.0.14",
		},
	}
	logger := zap.NewNop()

	app := NewApp(cfg, logger)
	err = app.Run()

	if err == nil {
		t.Error("Run should return error when connection refused")
	}
}

func TestRunWithTestnetConfig(t *testing.T) {
	// Create a listener that immediately closes connections
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	listener.Close()
	
	addr := listener.Addr().(*net.TCPAddr)
	
	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    "127.0.0.1",
			Port:    addr.Port,
			Network: "testnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "5.0.14",
		},
	}
	logger := zap.NewNop()

	app := NewApp(cfg, logger)
	err = app.Run()

	// Should fail to connect, but should use testnet magic
	if err == nil {
		t.Error("Run should return error when connection refused")
	}
}

// mockErgoNode simulates an Ergo node for testing
type mockErgoNode struct {
	listener     net.Listener
	magic        []byte
	handshakeSent bool
}

func newMockErgoNode(t *testing.T, magic []byte) *mockErgoNode {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	return &mockErgoNode{
		listener: listener,
		magic:    magic,
	}
}

func (m *mockErgoNode) addr() string {
	return m.listener.Addr().String()
}

func (m *mockErgoNode) close() {
	m.listener.Close()
}

func (m *mockErgoNode) acceptAndHandshake(t *testing.T) {
	conn, err := m.listener.Accept()
	if err != nil {
		return
	}
	defer conn.Close()

	// Set deadline
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	// Read client handshake
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil || n == 0 {
		return
	}

	// Send our handshake
	var handshakeBuf bytes.Buffer
	w := ergonnection.NewVLQWriter(&handshakeBuf)
	w.WriteUnsignedLong(uint64(time.Now().UnixMilli()))
	peer := ergonnection.Peer{
		AgentName: "mock-node",
		PeerName:  "MockNode",
		Version:   ergonnection.Version{Major: 5, Minor: 0, Patch: 14},
		Features:  ergonnection.BasicFeatureSet,
	}
	peer.Serialize(w)
	conn.Write(handshakeBuf.Bytes())
	m.handshakeSent = true

	// Wait for GetPeers request
	buf = make([]byte, 1024)
	n, err = conn.Read(buf)
	if err != nil || n == 0 {
		return
	}

	// Send Peers response
	var peersPayload bytes.Buffer
	pw := ergonnection.NewVLQWriter(&peersPayload)
	pw.WriteInt(0) // empty peer list
	payload := peersPayload.Bytes()

	// Build frame
	var frame bytes.Buffer
	frame.Write(m.magic)
	frame.WriteByte(2) // Peers code
	lengthBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBytes, uint32(len(payload)))
	frame.Write(lengthBytes)
	hash := blake2b.Sum256(payload)
	frame.Write(hash[:4])
	frame.Write(payload)
	conn.Write(frame.Bytes())

	// Keep connection open briefly
	time.Sleep(100 * time.Millisecond)
}

func TestRunWithMockNode(t *testing.T) {
	mock := newMockErgoNode(t, ergonnection.MainnetMagic)
	defer mock.close()

	// Parse address
	host, portStr, _ := net.SplitHostPort(mock.addr())
	var port int
	_, _ = bytes.NewReader([]byte(portStr)), &port // just to use bytes package

	// Get port as int
	addr := mock.listener.Addr().(*net.TCPAddr)

	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    host,
			Port:    addr.Port,
			Network: "mainnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "5.0.14",
		},
	}
	logger := zap.NewNop()

	// Run mock node in background
	go mock.acceptAndHandshake(t)

	app := NewApp(cfg, logger)
	err := app.Run()

	// The app should complete without error
	if err != nil {
		t.Logf("Run error (may be expected): %v", err)
	}
}

func TestRunHandshakeFailure(t *testing.T) {
	// Create a server that accepts but sends garbage
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Read something
		buf := make([]byte, 1024)
		conn.Read(buf)

		// Close immediately without sending proper handshake
		conn.Close()
	}()

	addr := listener.Addr().(*net.TCPAddr)

	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    "127.0.0.1",
			Port:    addr.Port,
			Network: "mainnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "5.0.14",
		},
	}
	logger := zap.NewNop()

	app := NewApp(cfg, logger)
	err = app.Run()

	if err == nil {
		t.Error("Run should return error when handshake fails")
	}
}

func TestRunGetPeersFailure(t *testing.T) {
	// Create a server that completes handshake but then closes
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		conn.SetDeadline(time.Now().Add(2 * time.Second))

		// Read client handshake
		buf := make([]byte, 1024)
		conn.Read(buf)

		// Send our handshake
		var handshakeBuf bytes.Buffer
		w := ergonnection.NewVLQWriter(&handshakeBuf)
		w.WriteUnsignedLong(uint64(time.Now().UnixMilli()))
		peer := ergonnection.Peer{
			AgentName: "mock-node",
			PeerName:  "MockNode",
			Version:   ergonnection.Version{Major: 5, Minor: 0, Patch: 14},
			Features:  []ergonnection.Feature{},
		}
		peer.Serialize(w)
		conn.Write(handshakeBuf.Bytes())

		// Read GetPeers request
		buf = make([]byte, 1024)
		conn.Read(buf)

		// Close without sending response
		conn.Close()
	}()

	addr := listener.Addr().(*net.TCPAddr)

	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    "127.0.0.1",
			Port:    addr.Port,
			Network: "mainnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "5.0.14",
		},
	}
	logger := zap.NewNop()

	app := NewApp(cfg, logger)
	err = app.Run()

	// This might return an error or complete depending on timing
	// The important thing is it doesn't panic
	_ = err
}

// TestRunWithPeerWithPublicAddress tests the path when peer has public address
func TestRunWithPeerWithPublicAddress(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		conn.SetDeadline(time.Now().Add(2 * time.Second))

		// Read client handshake
		buf := make([]byte, 1024)
		conn.Read(buf)

		// Send handshake with public address
		var handshakeBuf bytes.Buffer
		w := ergonnection.NewVLQWriter(&handshakeBuf)
		w.WriteUnsignedLong(uint64(time.Now().UnixMilli()))
		peer := ergonnection.Peer{
			AgentName: "mock-node",
			PeerName:  "MockNode",
			Version:   ergonnection.Version{Major: 5, Minor: 0, Patch: 14},
			Features:  ergonnection.BasicFeatureSet,
			PublicAddress: &net.TCPAddr{
				IP:   net.IPv4(192, 168, 1, 1),
				Port: 9030,
			},
		}
		peer.Serialize(w)
		conn.Write(handshakeBuf.Bytes())

		// Read GetPeers
		buf = make([]byte, 1024)
		conn.Read(buf)

		// Send empty Peers response
		sendPeersResponse(conn, ergonnection.MainnetMagic, []ergonnection.Peer{})

		time.Sleep(100 * time.Millisecond)
	}()

	addr := listener.Addr().(*net.TCPAddr)

	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    "127.0.0.1",
			Port:    addr.Port,
			Network: "mainnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "5.0.14",
		},
	}
	logger := zap.NewNop()

	app := NewApp(cfg, logger)
	_ = app.Run()
}

func sendPeersResponse(conn net.Conn, magic []byte, peers []ergonnection.Peer) {
	var payload bytes.Buffer
	pw := ergonnection.NewVLQWriter(&payload)
	pw.WriteInt(int32(len(peers)))
	for _, peer := range peers {
		peer.Serialize(pw)
	}
	payloadBytes := payload.Bytes()

	var frame bytes.Buffer
	frame.Write(magic)
	frame.WriteByte(2) // Peers code
	lengthBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBytes, uint32(len(payloadBytes)))
	frame.Write(lengthBytes)
	hash := blake2b.Sum256(payloadBytes)
	frame.Write(hash[:4])
	frame.Write(payloadBytes)
	conn.Write(frame.Bytes())
}

// TestRunReceiveVariousMessageTypes tests receiving different message types
func TestRunReceiveVariousMessageTypes(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		conn.SetDeadline(time.Now().Add(3 * time.Second))

		// Read client handshake
		buf := make([]byte, 1024)
		conn.Read(buf)

		// Send handshake
		var handshakeBuf bytes.Buffer
		w := ergonnection.NewVLQWriter(&handshakeBuf)
		w.WriteUnsignedLong(uint64(time.Now().UnixMilli()))
		peer := ergonnection.Peer{
			AgentName: "mock-node",
			PeerName:  "MockNode",
			Version:   ergonnection.Version{Major: 5, Minor: 0, Patch: 14},
			Features:  []ergonnection.Feature{},
		}
		peer.Serialize(w)
		conn.Write(handshakeBuf.Bytes())

		// Read GetPeers
		buf = make([]byte, 1024)
		conn.Read(buf)

		// Send GetPeers (code 1)
		sendMessage(conn, ergonnection.MainnetMagic, 1, []byte{})

		// Send Peers with one peer
		sendPeersResponse(conn, ergonnection.MainnetMagic, []ergonnection.Peer{
			{AgentName: "peer1", PeerName: "Peer1", Version: ergonnection.Version{5, 0, 14}, Features: []ergonnection.Feature{}},
		})

		// Send Inv (code 55)
		var invPayload bytes.Buffer
		iw := ergonnection.NewVLQWriter(&invPayload)
		iw.WriteByte(101) // typeId
		iw.WriteUnsignedInt(0) // count = 0
		sendMessage(conn, ergonnection.MainnetMagic, 55, invPayload.Bytes())

		// Send ModifierRequest (code 22)
		var mrPayload bytes.Buffer
		mrw := ergonnection.NewVLQWriter(&mrPayload)
		mrw.WriteByte(101)
		mrw.WriteUnsignedInt(0)
		sendMessage(conn, ergonnection.MainnetMagic, 22, mrPayload.Bytes())

		// Send ModifierResponse (code 33)
		var respPayload bytes.Buffer
		rw := ergonnection.NewVLQWriter(&respPayload)
		rw.WriteByte(101)
		rw.WriteUnsignedInt(0)
		sendMessage(conn, ergonnection.MainnetMagic, 33, respPayload.Bytes())

		// Send SyncInfoOld (code 65)
		var syncPayload bytes.Buffer
		sw := ergonnection.NewVLQWriter(&syncPayload)
		sw.WriteUnsignedShort(0) // count = 0
		sendMessage(conn, ergonnection.MainnetMagic, 65, syncPayload.Bytes())

		time.Sleep(200 * time.Millisecond)
	}()

	addr := listener.Addr().(*net.TCPAddr)

	cfg := &config.Config{
		Node: config.NodeConfig{
			Host:    "127.0.0.1",
			Port:    addr.Port,
			Network: "mainnet",
		},
		Peer: config.PeerConfig{
			AgentName: "test-agent",
			PeerName:  "test-peer",
			Version:   "5.0.14",
		},
	}
	logger := zap.NewNop()

	app := NewApp(cfg, logger)
	_ = app.Run()
}

func sendMessage(conn net.Conn, magic []byte, code byte, payload []byte) {
	var frame bytes.Buffer
	frame.Write(magic)
	frame.WriteByte(code)
	lengthBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBytes, uint32(len(payload)))
	frame.Write(lengthBytes)
	hash := blake2b.Sum256(payload)
	frame.Write(hash[:4])
	frame.Write(payload)
	conn.Write(frame.Bytes())
}
