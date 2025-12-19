package ergonnection

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"golang.org/x/crypto/blake2b"
)

// TestSocketClose tests Socket.Close method
func TestSocketClose(t *testing.T) {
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

	err = socket.Close()
	if err != nil {
		t.Errorf("Close should not return error: %v", err)
	}
}

// TestSocketSetReadDeadline tests SetReadDeadline method
func TestSocketSetReadDeadline(t *testing.T) {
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

	err = socket.SetReadDeadline(time.Now().Add(1 * time.Second))
	if err != nil {
		t.Errorf("SetReadDeadline should not return error: %v", err)
	}
}

// TestIsHandshakeReceivedFalse tests IsHandshakeReceived before handshake
func TestIsHandshakeReceivedFalse(t *testing.T) {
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

	if socket.IsHandshakeReceived() {
		t.Error("IsHandshakeReceived should return false before handshake")
	}
}

// TestGetPeerInfoNil tests GetPeerInfo before handshake
func TestGetPeerInfoNil(t *testing.T) {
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

	if socket.GetPeerInfo() != nil {
		t.Error("GetPeerInfo should return nil before handshake")
	}
}

// TestMessageListenerAndStop tests Listen and Stop methods
func TestMessageListenerAndStop(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	serverConn := make(chan net.Conn, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		serverConn <- conn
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

	// Wait for server connection
	conn := <-serverConn
	defer conn.Close()

	// Before Listen, should be blocking mode
	if !socket.IsBlockingMode() {
		t.Error("Should be blocking mode before Listen")
	}

	// Start listener
	ml := socket.Listen()
	if ml == nil {
		t.Fatal("Listen should return MessageListener")
	}

	// After Listen, should not be blocking mode
	if socket.IsBlockingMode() {
		t.Error("Should not be blocking mode after Listen")
	}

	// Listen again should return same listener
	ml2 := socket.Listen()
	if ml2 != ml {
		t.Error("Listen should return same listener on subsequent calls")
	}

	// Stop the listener
	ml.Stop()

	// Give time for goroutine to process
	time.Sleep(10 * time.Millisecond)
}

// TestMessageListenerAll tests the All method
func TestMessageListenerAll(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	serverConn := make(chan net.Conn, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		serverConn <- conn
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

	conn := <-serverConn
	defer conn.Close()

	// Start listener
	ml := socket.Listen()

	// Register consumer
	received := make(chan Message, 1)
	ml.All(func(msg Message) {
		received <- msg
	})

	// Send a GetPeers message from server
	go func() {
		// Magic
		conn.Write(MainnetMagic)
		// Code (GetPeers = 1)
		conn.Write([]byte{1})
		// Length (0) as 4 bytes big-endian
		conn.Write([]byte{0, 0, 0, 0})
		// Checksum (Blake2b256 of empty)
		checksum := blake2b.Sum256([]byte{})
		conn.Write(checksum[:4])
	}()

	// Wait for message
	select {
	case msg := <-received:
		if _, ok := msg.(GetPeers); !ok {
			t.Errorf("Expected GetPeers, got %T", msg)
		}
	case <-time.After(time.Second):
		t.Error("Timeout waiting for message")
	}

	ml.Stop()
}

// TestAcceptMessageWithPayload tests accepting a message with payload
func TestAcceptMessageWithPayload(t *testing.T) {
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

		// Create Peers message with empty list
		var payload bytes.Buffer
		w := NewVLQWriter(&payload)
		w.WriteInt(0) // zigzag encoded 0
		
		payloadBytes := payload.Bytes()

		// Magic
		conn.Write(MainnetMagic)
		// Code (Peers = 2)
		conn.Write([]byte{2})
		// Length
		lengthBytes := make([]byte, 4)
		binary.BigEndian.PutUint32(lengthBytes, uint32(len(payloadBytes)))
		conn.Write(lengthBytes)
		// Checksum
		checksum := blake2b.Sum256(payloadBytes)
		conn.Write(checksum[:4])
		// Payload
		conn.Write(payloadBytes)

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

	peers, ok := msg.(Peers)
	if !ok {
		t.Fatalf("Expected Peers, got %T", msg)
	}

	if len(peers.PeerList) != 0 {
		t.Errorf("Expected 0 peers, got %d", len(peers.PeerList))
	}
}

// TestSendInvMessage tests sending Inv message
func TestSendInvMessage(t *testing.T) {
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

	// Create and send Inv message
	id := make([]byte, 32)
	for i := range id {
		id[i] = byte(i)
	}
	inv := Inv{TypeId: 101, Elements: [][]byte{id}}

	err = socket.Send(inv)
	if err != nil {
		t.Fatalf("Send error: %v", err)
	}

	select {
	case data := <-captured:
		// Verify frame structure
		if len(data) < 13 {
			t.Fatalf("Frame should be at least 13 bytes, got %d", len(data))
		}
		// Check code (Inv = 55)
		if data[4] != 55 {
			t.Errorf("Code should be 55 (Inv), got %d", data[4])
		}
	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for captured data")
	}
}

// TestSendModifierRequest tests sending ModifierRequest message
func TestSendModifierRequest(t *testing.T) {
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

	id := make([]byte, 32)
	req := ModifierRequest{TypeId: 101, Elements: [][]byte{id}}

	err = socket.Send(req)
	if err != nil {
		t.Fatalf("Send error: %v", err)
	}

	select {
	case data := <-captured:
		if data[4] != 22 {
			t.Errorf("Code should be 22 (ModifierRequest), got %d", data[4])
		}
	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for captured data")
	}
}

// TestAcceptMessageReadError tests AcceptMessage with read error
func TestAcceptMessageReadError(t *testing.T) {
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
		// Close immediately to cause read error
		conn.Close()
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

	_, err = socket.AcceptMessage()
	if err == nil {
		t.Error("AcceptMessage should return error when connection closed")
	}
}

// TestSendHandshakeError tests SendHandshake with a large peer that may fail
func TestSendHandshakeError(t *testing.T) {
	// This test verifies SendHandshake can handle errors
	// We test by closing our side of the socket before sending
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, _ := listener.Accept()
		if conn != nil {
			// Keep connection open briefly then close
			time.Sleep(50 * time.Millisecond)
			conn.Close()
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
	
	// Close our side first
	socket.Close()

	// Now sending should fail
	err = socket.SendHandshake()
	if err == nil {
		t.Error("SendHandshake should return error when socket is closed")
	}
}

// TestAcceptHandshakeError tests AcceptHandshake with closed connection
func TestAcceptHandshakeError(t *testing.T) {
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
		conn.Close()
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
	if err == nil {
		t.Error("AcceptHandshake should return error when connection closed")
	}
}
