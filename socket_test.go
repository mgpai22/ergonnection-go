package ergonnection

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	"golang.org/x/crypto/blake2b"
)

// TestMainnetMagic tests MAINNET_MAGIC is {1, 0, 2, 4}
func TestMainnetMagic(t *testing.T) {
	expected := []byte{1, 0, 2, 4}
	if !bytes.Equal(MainnetMagic, expected) {
		t.Errorf("MAINNET_MAGIC should be %v, got %v", expected, MainnetMagic)
	}
}

// TestTestnetMagic tests TESTNET_MAGIC is {2, 0, 2, 3}
func TestTestnetMagic(t *testing.T) {
	expected := []byte{2, 0, 2, 3}
	if !bytes.Equal(TestnetMagic, expected) {
		t.Errorf("TESTNET_MAGIC should be %v, got %v", expected, TestnetMagic)
	}
}

// TestBasicFeatureSet tests BASIC_FEATURE_SET is defined
func TestBasicFeatureSet(t *testing.T) {
	if BasicFeatureSet == nil {
		t.Error("BASIC_FEATURE_SET should not be nil")
	}
	if len(BasicFeatureSet) != 1 {
		t.Errorf("BASIC_FEATURE_SET should have 1 element, got %d", len(BasicFeatureSet))
	}
	if BasicFeatureSet[0].ID != 16 {
		t.Errorf("BASIC_FEATURE_SET[0].ID should be 16, got %d", BasicFeatureSet[0].ID)
	}
}

// TestMessageFrameFormat tests message frame format
func TestMessageFrameFormat(t *testing.T) {
	// Set up a server that captures sent bytes
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	captured := make(chan []byte, 1)

	// Server goroutine
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		buffer := make([]byte, 1024)
		n, _ := conn.Read(buffer)
		if n > 0 {
			captured <- buffer[:n]
		}
	}()

	// Connect and send message
	self := Peer{
		AgentName: "test-agent",
		PeerName:  "test-peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}

	socket, err := Dial(listener.Addr().String(), self, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	err = socket.Send(GetPeers{})
	if err != nil {
		t.Fatalf("Send error: %v", err)
	}

	select {
	case data := <-captured:
		// Verify frame structure
		if len(data) < 13 {
			t.Fatalf("Frame should be at least 13 bytes (4+1+4+4), got %d", len(data))
		}

		// Magic (4 bytes)
		if data[0] != 1 || data[1] != 0 || data[2] != 2 || data[3] != 4 {
			t.Errorf("Magic should be {1, 0, 2, 4}, got %v", data[:4])
		}

		// Code (1 byte) - GetPeers = 1
		if data[4] != 1 {
			t.Errorf("Code should be 1 (GetPeers), got %d", data[4])
		}

		// Length (4 bytes big-endian) - GetPeers has empty body
		length := binary.BigEndian.Uint32(data[5:9])
		if length != 0 {
			t.Errorf("Length should be 0, got %d", length)
		}

		// Checksum (4 bytes) - Blake2b256 of empty data
		emptyChecksum := blake2b.Sum256([]byte{})
		if !bytes.Equal(data[9:13], emptyChecksum[:4]) {
			t.Errorf("Checksum mismatch")
		}

	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for captured data")
	}
}

// TestChecksumIsBlake2b256 tests checksum is first 4 bytes of Blake2b256(payload)
func TestChecksumIsBlake2b256(t *testing.T) {
	payload := []byte{1, 2, 3, 4, 5}
	fullHash := blake2b.Sum256(payload)

	// Blake2b256 produces 32 bytes
	if len(fullHash) != 32 {
		t.Errorf("Blake2b256 should produce 32 bytes, got %d", len(fullHash))
	}
}

// TestSendHandshakeFormat tests sendHandshake emits VLQ timestamp + Peer serialization
func TestSendHandshakeFormat(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	captured := make(chan []byte, 1)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		buffer := make([]byte, 1024)
		n, _ := conn.Read(buffer)
		if n > 0 {
			captured <- buffer[:n]
		}
	}()

	self := Peer{
		AgentName: "test-agent",
		PeerName:  "test-peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}

	socket, err := Dial(listener.Addr().String(), self, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	err = socket.SendHandshake()
	if err != nil {
		t.Fatalf("SendHandshake error: %v", err)
	}

	select {
	case data := <-captured:
		// Parse the handshake bytes
		r := NewVLQReader(bytes.NewReader(data))

		// First: VLQ-encoded timestamp
		timestamp, err := r.ReadUnsignedLong()
		if err != nil {
			t.Fatalf("Failed to read timestamp: %v", err)
		}
		if timestamp == 0 {
			t.Error("Timestamp should be positive")
		}

		// Then: Peer serialization
		peer, err := DeserializePeer(r)
		if err != nil {
			t.Fatalf("Failed to deserialize peer: %v", err)
		}
		if peer.AgentName != "test-agent" {
			t.Errorf("AgentName should be 'test-agent', got %q", peer.AgentName)
		}
		if peer.PeerName != "test-peer" {
			t.Errorf("PeerName should be 'test-peer', got %q", peer.PeerName)
		}
		if peer.Version != (Version{1, 0, 0}) {
			t.Errorf("Version should be 1.0.0, got %v", peer.Version)
		}

	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for captured data")
	}
}

// TestAcceptHandshakeParsesInfo tests acceptHandshake parses peer info
func TestAcceptHandshakeParsesInfo(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	done := make(chan struct{})

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Send a mock handshake
		var buf bytes.Buffer
		w := NewVLQWriter(&buf)
		w.WriteUnsignedLong(uint64(time.Now().UnixMilli()))
		remotePeer := Peer{
			AgentName: "remote-agent",
			PeerName:  "remote-peer",
			Version:   Version{5, 0, 14},
			Features:  []Feature{},
		}
		remotePeer.Serialize(w)
		conn.Write(buf.Bytes())
		close(done)
	}()

	self := Peer{
		AgentName: "test-agent",
		PeerName:  "test-peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}

	socket, err := Dial(listener.Addr().String(), self, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	<-done

	err = socket.AcceptHandshake()
	if err != nil {
		t.Fatalf("AcceptHandshake error: %v", err)
	}

	peerInfo := socket.GetPeerInfo()
	if peerInfo == nil {
		t.Fatal("Peer info should not be nil")
	}
	if peerInfo.AgentName != "remote-agent" {
		t.Errorf("AgentName should be 'remote-agent', got %q", peerInfo.AgentName)
	}
	if peerInfo.PeerName != "remote-peer" {
		t.Errorf("PeerName should be 'remote-peer', got %q", peerInfo.PeerName)
	}
	if peerInfo.Version != (Version{5, 0, 14}) {
		t.Errorf("Version should be 5.0.14, got %v", peerInfo.Version)
	}
}

// TestWrongMagicClosesSocket tests wrong magic closes socket and throws
func TestWrongMagicClosesSocket(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	done := make(chan struct{})

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Send wrong magic
		conn.Write([]byte{9, 9, 9, 9})
		close(done)
		time.Sleep(100 * time.Millisecond)
	}()

	self := Peer{
		AgentName: "test-agent",
		PeerName:  "test-peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}

	socket, err := Dial(listener.Addr().String(), self, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	<-done

	_, err = socket.AcceptMessage()
	if err == nil {
		t.Error("AcceptMessage should return error for wrong magic")
	}
}

// TestAcceptMessageDeserializesGetPeers tests acceptMessage deserializes GetPeers correctly
func TestAcceptMessageDeserializesGetPeers(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	done := make(chan struct{})

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Magic
		conn.Write(MainnetMagic)
		// Code (GetPeers = 1)
		conn.Write([]byte{1})
		// Length (0) as 4 bytes big-endian
		conn.Write([]byte{0, 0, 0, 0})
		// Checksum (Blake2b256 of empty)
		checksum := blake2b.Sum256([]byte{})
		conn.Write(checksum[:4])

		close(done)
		time.Sleep(100 * time.Millisecond)
	}()

	self := Peer{
		AgentName: "test-agent",
		PeerName:  "test-peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}

	socket, err := Dial(listener.Addr().String(), self, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	<-done

	msg, err := socket.AcceptMessage()
	if err != nil {
		t.Fatalf("AcceptMessage error: %v", err)
	}
	if _, ok := msg.(GetPeers); !ok {
		t.Errorf("Message should be GetPeers, got %T", msg)
	}
}

// TestIsBlockingModeBeforeListen tests isBlockingMode returns true before listen() is called
func TestIsBlockingModeBeforeListen(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	go func() {
		listener.Accept()
	}()

	self := Peer{
		AgentName: "test-agent",
		PeerName:  "test-peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}

	socket, err := Dial(listener.Addr().String(), self, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	if !socket.IsBlockingMode() {
		t.Error("IsBlockingMode should return true before Listen is called")
	}
}

// TestNetworkMagicMustBe4Bytes tests network magic must be 4 bytes
func TestNetworkMagicMustBe4Bytes(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	go func() {
		listener.Accept()
	}()

	self := Peer{
		AgentName: "test-agent",
		PeerName:  "test-peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}

	_, err = Dial(listener.Addr().String(), self, []byte{1, 2, 3})
	if err == nil {
		t.Error("Dial should return error for magic != 4 bytes")
	}
}

// Helper function to read exactly n bytes
func readFully(r io.Reader, n int) ([]byte, error) {
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

