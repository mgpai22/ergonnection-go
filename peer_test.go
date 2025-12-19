package ergonnection

import (
	"bytes"
	"net"
	"testing"
)

func serializePeer(p Peer) ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := p.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func deserializePeer(data []byte) (Peer, error) {
	r := NewVLQReader(bytes.NewReader(data))
	return DeserializePeer(r)
}

// TestPeerRoundtripWithoutPublicAddress tests roundtrip without publicAddress
func TestPeerRoundtripWithoutPublicAddress(t *testing.T) {
	original := Peer{
		AgentName: "ergo-mainnet-5.0",
		PeerName:  "MyNode",
		Version:   Version{5, 0, 14},
		Features:  []Feature{},
	}
	data, err := serializePeer(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if original.AgentName != deserialized.AgentName {
		t.Errorf("AgentName mismatch: got %q, want %q", deserialized.AgentName, original.AgentName)
	}
	if original.PeerName != deserialized.PeerName {
		t.Errorf("PeerName mismatch: got %q, want %q", deserialized.PeerName, original.PeerName)
	}
	if original.Version != deserialized.Version {
		t.Errorf("Version mismatch: got %v, want %v", deserialized.Version, original.Version)
	}
	if len(deserialized.Features) != 0 {
		t.Errorf("Features should be empty, got %d", len(deserialized.Features))
	}
	if deserialized.PublicAddress != nil {
		t.Error("PublicAddress should be nil")
	}
}

// TestPeerRoundtripWithIPv4PublicAddress tests roundtrip with IPv4 publicAddress
func TestPeerRoundtripWithIPv4PublicAddress(t *testing.T) {
	addr := &net.TCPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: 9030,
	}
	original := Peer{
		AgentName:     "ergo-mainnet-5.0",
		PeerName:      "MyNode",
		Version:       Version{5, 0, 14},
		Features:      []Feature{},
		PublicAddress: addr,
	}
	data, err := serializePeer(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if deserialized.PublicAddress == nil {
		t.Fatal("PublicAddress should not be nil")
	}
	if !original.PublicAddress.IP.Equal(deserialized.PublicAddress.IP) {
		t.Errorf("IP mismatch: got %v, want %v", deserialized.PublicAddress.IP, original.PublicAddress.IP)
	}
	if original.PublicAddress.Port != deserialized.PublicAddress.Port {
		t.Errorf("Port mismatch: got %d, want %d", deserialized.PublicAddress.Port, original.PublicAddress.Port)
	}
}

// TestPeerRoundtripWithIPv6PublicAddress tests roundtrip with IPv6 publicAddress
func TestPeerRoundtripWithIPv6PublicAddress(t *testing.T) {
	// IPv6 loopback ::1
	ipv6 := make([]byte, 16)
	ipv6[15] = 1
	addr := &net.TCPAddr{
		IP:   ipv6,
		Port: 9030,
	}
	original := Peer{
		AgentName:     "ergo-mainnet-5.0",
		PeerName:      "MyNode",
		Version:       Version{5, 0, 14},
		Features:      []Feature{},
		PublicAddress: addr,
	}
	data, err := serializePeer(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if deserialized.PublicAddress == nil {
		t.Fatal("PublicAddress should not be nil")
	}
	if !bytes.Equal(ipv6, deserialized.PublicAddress.IP) {
		t.Errorf("IPv6 mismatch: got %v, want %v", deserialized.PublicAddress.IP, ipv6)
	}
	if deserialized.PublicAddress.Port != 9030 {
		t.Errorf("Port mismatch: got %d, want 9030", deserialized.PublicAddress.Port)
	}
}

// TestPeerRoundtripWithFeatures tests roundtrip with features
func TestPeerRoundtripWithFeatures(t *testing.T) {
	features := []Feature{
		{ID: 1, Data: []byte{1, 2, 3}},
		{ID: 2, Data: []byte{}},
		{ID: 255, Data: []byte{0xFF}},
	}
	original := Peer{
		AgentName: "ergo-mainnet-5.0",
		PeerName:  "MyNode",
		Version:   Version{5, 0, 14},
		Features:  features,
	}
	data, err := serializePeer(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if len(deserialized.Features) != 3 {
		t.Fatalf("Expected 3 features, got %d", len(deserialized.Features))
	}
	if deserialized.Features[0].ID != 1 {
		t.Errorf("First feature ID should be 1, got %d", deserialized.Features[0].ID)
	}
	if !bytes.Equal(deserialized.Features[0].Data, []byte{1, 2, 3}) {
		t.Errorf("First feature data mismatch")
	}
}

// TestPeerRoundtripWithEmptyStrings tests roundtrip with empty strings
func TestPeerRoundtripWithEmptyStrings(t *testing.T) {
	original := Peer{
		AgentName: "",
		PeerName:  "",
		Version:   Version{0, 0, 0},
		Features:  []Feature{},
	}
	data, err := serializePeer(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if deserialized.AgentName != "" {
		t.Errorf("AgentName should be empty, got %q", deserialized.AgentName)
	}
	if deserialized.PeerName != "" {
		t.Errorf("PeerName should be empty, got %q", deserialized.PeerName)
	}
}

// TestPeerRoundtripWithMaxLengthStrings tests roundtrip with max length strings (255 chars)
func TestPeerRoundtripWithMaxLengthStrings(t *testing.T) {
	maxString := ""
	for i := 0; i < 255; i++ {
		maxString += "a"
	}
	original := Peer{
		AgentName: maxString,
		PeerName:  maxString,
		Version:   Version{1, 2, 3},
		Features:  []Feature{},
	}
	data, err := serializePeer(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if len(deserialized.AgentName) != 255 {
		t.Errorf("AgentName length should be 255, got %d", len(deserialized.AgentName))
	}
	if len(deserialized.PeerName) != 255 {
		t.Errorf("PeerName length should be 255, got %d", len(deserialized.PeerName))
	}
}

// TestPeerASCIIStringsRoundtrip tests ASCII strings roundtrip correctly
func TestPeerASCIIStringsRoundtrip(t *testing.T) {
	original := Peer{
		AgentName: "ergo-mainnet-5.0",
		PeerName:  "TestNode123",
		Version:   Version{5, 0, 14},
		Features:  []Feature{},
	}
	data, err := serializePeer(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if original.AgentName != deserialized.AgentName {
		t.Errorf("AgentName mismatch")
	}
	if original.PeerName != deserialized.PeerName {
		t.Errorf("PeerName mismatch")
	}
}

// TestPeerAgentNameTooLongRejected tests that agentName exceeding 255 chars is rejected
func TestPeerAgentNameTooLongRejected(t *testing.T) {
	tooLong := ""
	for i := 0; i < 256; i++ {
		tooLong += "x"
	}
	_, err := NewPeer(tooLong, "valid", Version{1, 0, 0}, []Feature{})
	if err == nil {
		t.Error("NewPeer should reject agentName > 255 chars")
	}
}

// TestPeerPeerNameTooLongRejected tests that peerName exceeding 255 chars is rejected
func TestPeerPeerNameTooLongRejected(t *testing.T) {
	tooLong := ""
	for i := 0; i < 256; i++ {
		tooLong += "x"
	}
	_, err := NewPeer("valid", tooLong, Version{1, 0, 0}, []Feature{})
	if err == nil {
		t.Error("NewPeer should reject peerName > 255 chars")
	}
}

// TestPeerVersionBytesEncoded tests version bytes are encoded correctly
func TestPeerVersionBytesEncoded(t *testing.T) {
	peer := Peer{
		AgentName: "a",
		PeerName:  "b",
		Version:   Version{5, 0, 14},
		Features:  []Feature{},
	}
	data, err := serializePeer(peer)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	// bytes[0] = agentName length (1)
	// bytes[1] = 'a'
	// bytes[2..4] = version major, minor, patch
	if data[2] != 5 {
		t.Errorf("Major version should be 5, got %d", data[2])
	}
	if data[3] != 0 {
		t.Errorf("Minor version should be 0, got %d", data[3])
	}
	if data[4] != 14 {
		t.Errorf("Patch version should be 14, got %d", data[4])
	}
}

// TestPeerVersionZeroSerializes tests Version 0.0.0 serializes correctly
func TestPeerVersionZeroSerializes(t *testing.T) {
	peer := Peer{
		AgentName: "a",
		PeerName:  "b",
		Version:   Version{0, 0, 0},
		Features:  []Feature{},
	}
	data, err := serializePeer(peer)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if deserialized.Version != (Version{0, 0, 0}) {
		t.Errorf("Version should be 0.0.0, got %v", deserialized.Version)
	}
}

// TestPeerVersionLargePatch tests version with large patch number serializes correctly
func TestPeerVersionLargePatch(t *testing.T) {
	peer := Peer{
		AgentName: "a",
		PeerName:  "b",
		Version:   Version{5, 0, 127},
		Features:  []Feature{},
	}
	data, err := serializePeer(peer)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if deserialized.Version != (Version{5, 0, 127}) {
		t.Errorf("Version should be 5.0.127, got %v", deserialized.Version)
	}
}

// TestPeerIPv4LengthEncoding tests IPv4 address length encoded as length + 4
func TestPeerIPv4LengthEncoding(t *testing.T) {
	addr := &net.TCPAddr{
		IP:   net.IPv4(10, 0, 0, 1).To4(),
		Port: 9030,
	}
	peer := Peer{
		AgentName:     "a",
		PeerName:      "b",
		Version:       Version{1, 0, 0},
		Features:      []Feature{},
		PublicAddress: addr,
	}
	data, err := serializePeer(peer)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	// Find the address length byte (after agentName, version, peerName, hasPublicAddress)
	// agentName: 1 byte len + 1 byte data = 2
	// version: 3 bytes
	// peerName: 1 byte len + 1 byte data = 2
	// hasPublicAddress: 1 byte (true)
	// addressLength: 1 byte = 4 + 4 = 8
	addressLengthOffset := 2 + 3 + 2 + 1
	if data[addressLengthOffset] != 8 {
		t.Errorf("Address length should be 8 (4 + 4), got %d", data[addressLengthOffset])
	}
}

// TestPeerIPv6LengthEncoding tests IPv6 address length encoded as length + 4
func TestPeerIPv6LengthEncoding(t *testing.T) {
	ipv6 := make([]byte, 16)
	ipv6[0] = 0xfe
	ipv6[1] = 0x80
	addr := &net.TCPAddr{
		IP:   ipv6,
		Port: 9030,
	}
	peer := Peer{
		AgentName:     "a",
		PeerName:      "b",
		Version:       Version{1, 0, 0},
		Features:      []Feature{},
		PublicAddress: addr,
	}
	data, err := serializePeer(peer)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	addressLengthOffset := 2 + 3 + 2 + 1
	if data[addressLengthOffset] != 20 {
		t.Errorf("Address length should be 20 (16 + 4), got %d", data[addressLengthOffset])
	}
}

// TestPeerPortEncodedAsUnsignedInt tests port encoded as unsigned int (VLQ)
func TestPeerPortEncodedAsUnsignedInt(t *testing.T) {
	addr := &net.TCPAddr{
		IP:   net.IPv4(127, 0, 0, 1).To4(),
		Port: 65535,
	}
	peer := Peer{
		AgentName:     "a",
		PeerName:      "b",
		Version:       Version{1, 0, 0},
		Features:      []Feature{},
		PublicAddress: addr,
	}
	data, err := serializePeer(peer)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializePeer(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}

	if deserialized.PublicAddress.Port != 65535 {
		t.Errorf("Port should be 65535, got %d", deserialized.PublicAddress.Port)
	}
}

// TestPeerDeterministicEncoding tests same peer produces identical bytes
func TestPeerDeterministicEncoding(t *testing.T) {
	features := []Feature{
		{ID: 1, Data: []byte{1, 2}},
		{ID: 2, Data: []byte{3, 4}},
	}
	addr := &net.TCPAddr{
		IP:   net.IPv4(192, 168, 1, 1).To4(),
		Port: 9030,
	}
	peer := Peer{
		AgentName:     "ergo-mainnet",
		PeerName:      "TestNode",
		Version:       Version{5, 0, 14},
		Features:      features,
		PublicAddress: addr,
	}

	bytes1, _ := serializePeer(peer)
	bytes2, _ := serializePeer(peer)

	if !bytes.Equal(bytes1, bytes2) {
		t.Error("Serialization should be deterministic")
	}
}

// TestPeerHasPublicAddressTrue tests HasPublicAddress returns true when address set
func TestPeerHasPublicAddressTrue(t *testing.T) {
	addr := &net.TCPAddr{
		IP:   net.IPv4(127, 0, 0, 1).To4(),
		Port: 9030,
	}
	peer := Peer{
		AgentName:     "a",
		PeerName:      "b",
		Version:       Version{1, 0, 0},
		Features:      []Feature{},
		PublicAddress: addr,
	}
	if !peer.HasPublicAddress() {
		t.Error("HasPublicAddress should return true")
	}
}

// TestPeerHasPublicAddressFalse tests HasPublicAddress returns false when address null
func TestPeerHasPublicAddressFalse(t *testing.T) {
	peer := Peer{
		AgentName: "a",
		PeerName:  "b",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}
	if peer.HasPublicAddress() {
		t.Error("HasPublicAddress should return false")
	}
}

// TestPeerEmptyStreamThrows tests empty stream throws exception during deserialization
func TestPeerEmptyStreamThrows(t *testing.T) {
	_, err := deserializePeer([]byte{})
	if err == nil {
		t.Error("Deserializing empty stream should throw error")
	}
}

// TestPeerTruncatedStreamThrows tests truncated stream throws exception
func TestPeerTruncatedStreamThrows(t *testing.T) {
	original := Peer{
		AgentName: "agent",
		PeerName:  "peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
	}
	full, _ := serializePeer(original)
	truncated := full[:len(full)/2]

	_, err := deserializePeer(truncated)
	if err == nil {
		t.Error("Deserializing truncated stream should throw error")
	}
}

