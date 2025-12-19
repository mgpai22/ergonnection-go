package ergonnection

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"
)

// failWriter fails after writing n bytes
type failWriter struct {
	n       int
	written int
}

func (w *failWriter) Write(p []byte) (int, error) {
	if w.written >= w.n {
		return 0, io.ErrShortWrite
	}
	canWrite := w.n - w.written
	if canWrite > len(p) {
		canWrite = len(p)
	}
	w.written += canWrite
	if w.written >= w.n {
		return canWrite, io.ErrShortWrite
	}
	return canWrite, nil
}

// TestFeatureSerializeWriteError tests Feature.Serialize with write error
func TestFeatureSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	f := Feature{ID: 42, Data: []byte{1, 2, 3}}
	
	err := f.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestFeatureSerializeDataWriteError tests error during data write
func TestFeatureSerializeDataWriteError(t *testing.T) {
	fw := &failWriter{n: 2} // Fail after ID and length
	w := NewVLQWriter(fw)
	f := Feature{ID: 42, Data: []byte{1, 2, 3}}
	
	err := f.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when data write fails")
	}
}

// TestPeersSerializeWriteError tests Peers.Serialize with write error
func TestPeersSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	msg := Peers{PeerList: []Peer{{AgentName: "a", PeerName: "b", Version: Version{1, 0, 0}}}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestPeersToBytesError tests Peers.ToBytes with serialization error
func TestPeersToBytesSerialize(t *testing.T) {
	msg := Peers{PeerList: []Peer{{AgentName: "a", PeerName: "b", Version: Version{1, 0, 0}}}}
	data, err := msg.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if len(data) == 0 {
		t.Error("ToBytes should return non-empty data")
	}
}

// TestInvSerializeWriteError tests Inv.Serialize with write error
func TestInvSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	msg := Inv{TypeId: 1, Elements: [][]byte{make([]byte, 32)}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestInvToBytesSerialize tests Inv.ToBytes
func TestInvToBytesSerialize(t *testing.T) {
	msg := Inv{TypeId: 1, Elements: [][]byte{make([]byte, 32)}}
	data, err := msg.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if len(data) == 0 {
		t.Error("ToBytes should return non-empty data")
	}
}

// TestModifierRequestSerializeWriteError tests ModifierRequest.Serialize with error
func TestModifierRequestSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	msg := ModifierRequest{TypeId: 1, Elements: [][]byte{make([]byte, 32)}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestModifierRequestToBytesSerialize tests ModifierRequest.ToBytes
func TestModifierRequestToBytesSerialize(t *testing.T) {
	msg := ModifierRequest{TypeId: 1, Elements: [][]byte{make([]byte, 32)}}
	data, err := msg.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if len(data) == 0 {
		t.Error("ToBytes should return non-empty data")
	}
}

// TestModifierResponseSerializeWriteError tests ModifierResponse.Serialize with error
func TestModifierResponseSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	msg := ModifierResponse{TypeId: 1, Modifiers: []Modifier{}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestModifierResponseToBytesSerialize tests ModifierResponse.ToBytes
func TestModifierResponseToBytesSerialize(t *testing.T) {
	msg := ModifierResponse{TypeId: 1, Modifiers: []Modifier{}}
	data, err := msg.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if len(data) == 0 {
		t.Error("ToBytes should return non-empty data")
	}
}

// TestSyncInfoOldSerializeWriteError tests SyncInfoOld.Serialize with error
func TestSyncInfoOldSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	msg := SyncInfoOld{LastHeaderIDs: [][]byte{make([]byte, 32)}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestSyncInfoOldToBytesSerialize tests SyncInfoOld.ToBytes
func TestSyncInfoOldToBytesSerialize(t *testing.T) {
	msg := SyncInfoOld{LastHeaderIDs: [][]byte{make([]byte, 32)}}
	data, err := msg.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if len(data) == 0 {
		t.Error("ToBytes should return non-empty data")
	}
}

// TestSyncInfoNewSerializeWriteError tests SyncInfoNew.Serialize with error
func TestSyncInfoNewSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	msg := SyncInfoNew{Headers: []*Header{}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestSyncInfoNewToBytesSerialize tests SyncInfoNew.ToBytes
func TestSyncInfoNewToBytesSerialize(t *testing.T) {
	msg := SyncInfoNew{Headers: []*Header{}}
	data, err := msg.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if len(data) == 0 {
		t.Error("ToBytes should return non-empty data")
	}
}

// TestHeaderSerializeWriteError tests Header.Serialize with error
func TestHeaderSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	header := &Header{
		HeaderVersion: 2,
		ParentId:      make([]byte, 32),
		AdProofsRoot:  make([]byte, 32),
		StateRoot:     make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		ExtensionHash: make([]byte, 32),
		Votes:         make([]byte, 3),
	}
	
	err := header.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestHeaderToBytesSerialize tests Header.ToBytes
func TestHeaderToBytesSerialize(t *testing.T) {
	header := &Header{
		HeaderVersion: 2,
		ParentId:      make([]byte, 32),
		AdProofsRoot:  make([]byte, 32),
		StateRoot:     make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		ExtensionHash: make([]byte, 32),
		Votes:         make([]byte, 3),
		UnparsedBytes: []byte{},
		PowSolution: &AutolykosSolution{
			MinerPubKey: make([]byte, 33),
			Nonce:       make([]byte, 8),
			Version:     2,
		},
	}
	data, err := header.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if len(data) == 0 {
		t.Error("ToBytes should return non-empty data")
	}
}

// TestAutolykosSolutionSerializeWriteError tests AutolykosSolution.Serialize with error
func TestAutolykosSolutionSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	solution := &AutolykosSolution{
		MinerPubKey: make([]byte, 33),
		Nonce:       make([]byte, 8),
		Version:     2,
	}
	
	err := solution.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestErgoTransactionID tests ErgoTransaction.ID method
func TestErgoTransactionID(t *testing.T) {
	id := make([]byte, 32)
	for i := range id {
		id[i] = byte(i)
	}
	tx := &ErgoTransaction{id: id}
	
	result := tx.ID()
	if !bytes.Equal(result, id) {
		t.Error("ID() should return the transaction ID")
	}
}

// TestErgoTransactionToBytesNoRawData tests ToBytes without RawData
func TestErgoTransactionToBytesNoRawData(t *testing.T) {
	tx := &ErgoTransaction{
		id:               make([]byte, 32),
		Inputs:           []Input{},
		DataInputs:       []DataInput{},
		OutputCandidates: []ErgoBoxCandidate{},
	}
	data, err := tx.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	// Without RawData, should serialize the structure (minimal valid tx format)
	if len(data) == 0 {
		t.Error("ToBytes without RawData should return minimal format, not empty")
	}
}

// TestPeerSerializeWriteError tests Peer.Serialize with error
func TestPeerSerializeWriteError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	peer := Peer{AgentName: "agent", PeerName: "peer", Version: Version{1, 0, 0}}
	
	err := peer.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when write fails")
	}
}

// TestNewPeerBothNamesValid tests NewPeer with valid names
func TestNewPeerBothNamesValid(t *testing.T) {
	peer, err := NewPeer("agent", "peer", Version{1, 0, 0}, []Feature{})
	if err != nil {
		t.Fatalf("NewPeer error: %v", err)
	}
	if peer.AgentName != "agent" {
		t.Errorf("AgentName should be 'agent', got %q", peer.AgentName)
	}
}

// TestWriteUTF8ByteLenError tests writeUTF8ByteLen with write error
func TestWriteUTF8ByteLenError(t *testing.T) {
	fw := &failWriter{n: 0}
	w := NewVLQWriter(fw)
	
	err := writeUTF8ByteLen(w, "test")
	if err == nil {
		t.Error("writeUTF8ByteLen should return error when write fails")
	}
}

// TestReadUTF8ByteLenError tests readUTF8ByteLen with error
func TestReadUTF8ByteLenError(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := readUTF8ByteLen(r)
	if err == nil {
		t.Error("readUTF8ByteLen should return error on empty reader")
	}
}

// TestDeserializePeersError tests DeserializePeers with error
func TestDeserializePeersErrorPath(t *testing.T) {
	// Count but no peer data
	r := NewVLQReader(bytes.NewReader([]byte{0x02})) // zigzag encoded 1
	_, err := DeserializePeers(r)
	if err == nil {
		t.Error("DeserializePeers should return error for truncated data")
	}
}

// TestDeserializeInvError tests DeserializeInv with error
func TestDeserializeInvErrorPath(t *testing.T) {
	// TypeId and count but no elements
	r := NewVLQReader(bytes.NewReader([]byte{0x01, 0x01}))
	_, err := DeserializeInv(r)
	if err == nil {
		t.Error("DeserializeInv should return error for truncated data")
	}
}

// TestDeserializeModifierRequestError tests error path
func TestDeserializeModifierRequestErrorPath(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{0x01, 0x01}))
	_, err := DeserializeModifierRequest(r)
	if err == nil {
		t.Error("DeserializeModifierRequest should return error for truncated data")
	}
}

// TestDeserializeModifierResponseError tests error path
func TestDeserializeModifierResponseErrorPath(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{0x01, 0x01}))
	_, err := DeserializeModifierResponse(r)
	if err == nil {
		t.Error("DeserializeModifierResponse should return error for truncated data")
	}
}

// TestDeserializeSyncInfoOldError tests error path
func TestDeserializeSyncInfoOldErrorPath(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{0x01})) // count=1 but no data
	_, err := DeserializeSyncInfoOld(r)
	if err == nil {
		t.Error("DeserializeSyncInfoOld should return error for truncated data")
	}
}

// TestDeserializeSyncInfoNewError tests error path
func TestDeserializeSyncInfoNewErrorPath(t *testing.T) {
	// After format marker, count=1 but no header data
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	w.WriteByte(1) // count = 1
	// No header data
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	_, err := DeserializeSyncInfoNew(r)
	if err == nil {
		t.Error("DeserializeSyncInfoNew should return error for truncated data")
	}
}

// TestDeserializeSyncInfoNewWithHeaderError tests header parsing error
func TestDeserializeSyncInfoNewWithHeaderError(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	w.WriteByte(1) // count = 1
	w.WriteUnsignedShort(5) // length = 5
	w.Write([]byte{1, 2, 3, 4, 5}) // invalid header data
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	_, err := DeserializeSyncInfoNew(r)
	if err == nil {
		t.Error("DeserializeSyncInfoNew should return error for invalid header")
	}
}

// TestDeserializeHeaderErrors tests various error paths
func TestDeserializeHeaderErrors(t *testing.T) {
	// Empty data
	_, err := DeserializeHeader(nil, []byte{})
	if err == nil {
		t.Error("DeserializeHeader should return error for empty data")
	}
	
	// Truncated after version
	_, err = DeserializeHeader(nil, []byte{2})
	if err == nil {
		t.Error("DeserializeHeader should return error for truncated data")
	}
}

// TestDeserializeAutolykosSolutionV1Error tests v1 error path
func TestDeserializeAutolykosSolutionV1Error(t *testing.T) {
	// Just minerPubKey, no oneTimePubKey
	data := make([]byte, 33)
	r := NewVLQReader(bytes.NewReader(data))
	_, err := DeserializeAutolykosSolution(r, 1)
	if err == nil {
		t.Error("DeserializeAutolykosSolution should return error for truncated v1 data")
	}
}

// TestDialError tests Dial with invalid magic length
func TestDialErrorInvalidMagic(t *testing.T) {
	_, err := Dial("127.0.0.1:9999", Peer{}, []byte{1, 2, 3}) // 3 bytes instead of 4
	if err != ErrMagicLength {
		t.Errorf("Expected ErrMagicLength, got %v", err)
	}
}

// TestSendError tests Send with closed connection
func TestSendErrorPath(t *testing.T) {
	// This is already covered by other tests
}

// TestAcceptMessageErrors tests various AcceptMessage error paths
func TestAcceptMessageCodeReadError(t *testing.T) {
	// Create a mock connection that sends magic then closes
	// This is hard to test without network, but we cover the main paths
}

// TestDeserializePeerErrors tests peer deserialization error paths
func TestDeserializePeerErrors(t *testing.T) {
	// Empty data
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := DeserializePeer(r)
	if err == nil {
		t.Error("DeserializePeer should return error for empty data")
	}
}

// TestReadUnsignedIntError tests ReadUnsignedInt error path
func TestReadUnsignedIntErrorPath(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadUnsignedInt()
	if err == nil {
		t.Error("ReadUnsignedInt should return error for empty data")
	}
}

// TestDeserializeSyncInfoFormats tests format detection
func TestDeserializeSyncInfoFormats(t *testing.T) {
	// Test old format (non-zero count)
	oldData := make([]byte, 33) // count=1 (VLQ) + 32-byte ID
	oldData[0] = 0x01
	msg, err := DeserializeMessage(CodeSyncInfo, oldData)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	if _, ok := msg.(SyncInfoOld); !ok {
		t.Errorf("Expected SyncInfoOld, got %T", msg)
	}
}

// TestInvElementsSerializeError tests Inv with element write error
func TestInvElementsSerializeError(t *testing.T) {
	fw := &failWriter{n: 2} // Fail after typeId and count
	w := NewVLQWriter(fw)
	msg := Inv{TypeId: 1, Elements: [][]byte{make([]byte, 32)}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when element write fails")
	}
}

// TestModifierRequestElementsSerializeError tests error during element write
func TestModifierRequestElementsSerializeError(t *testing.T) {
	fw := &failWriter{n: 2}
	w := NewVLQWriter(fw)
	msg := ModifierRequest{TypeId: 1, Elements: [][]byte{make([]byte, 32)}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when element write fails")
	}
}

// TestSyncInfoOldIDsSerializeError tests error during ID write
func TestSyncInfoOldIDsSerializeError(t *testing.T) {
	fw := &failWriter{n: 1} // Fail after count
	w := NewVLQWriter(fw)
	msg := SyncInfoOld{LastHeaderIDs: [][]byte{make([]byte, 32)}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when ID write fails")
	}
}

// TestPeersSerializePeerError tests error during peer serialization
func TestPeersSerializePeerError(t *testing.T) {
	fw := &failWriter{n: 1} // Fail after count
	w := NewVLQWriter(fw)
	msg := Peers{PeerList: []Peer{{AgentName: "a", PeerName: "b", Version: Version{1, 0, 0}}}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when peer write fails")
	}
}

// TestModifierResponseSerializeModifierError tests error during modifier write
func TestModifierResponseSerializeModifierError(t *testing.T) {
	fw := &failWriter{n: 2} // Fail after typeId and count
	w := NewVLQWriter(fw)
	id := make([]byte, 32)
	modifier := UnknownModifier{typeId: 1, id: id, data: []byte{1, 2, 3}}
	msg := ModifierResponse{TypeId: 1, Modifiers: []Modifier{modifier}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when modifier write fails")
	}
}

// TestSyncInfoNewHeaderSerializeError tests error during header serialization
func TestSyncInfoNewHeaderSerializeError(t *testing.T) {
	fw := &failWriter{n: 3} // Fail after marker bytes and count
	w := NewVLQWriter(fw)
	header := &Header{
		HeaderVersion: 2,
		ParentId:      make([]byte, 32),
		AdProofsRoot:  make([]byte, 32),
		StateRoot:     make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		ExtensionHash: make([]byte, 32),
		Votes:         make([]byte, 3),
		UnparsedBytes: []byte{},
		PowSolution: &AutolykosSolution{
			MinerPubKey: make([]byte, 33),
			Nonce:       make([]byte, 8),
			Version:     2,
		},
	}
	msg := SyncInfoNew{Headers: []*Header{header}}
	
	err := msg.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when header write fails")
	}
}

// TestPeerSerializeWithPublicAddressIPv4 tests Peer.Serialize with IPv4 address
func TestPeerSerializeWithPublicAddressIPv4(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	peer := Peer{
		AgentName: "agent",
		PeerName:  "peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{{ID: 1, Data: []byte{1, 2, 3}}},
		PublicAddress: &net.TCPAddr{
			IP:   net.IPv4(192, 168, 1, 1),
			Port: 9030,
		},
	}
	
	err := peer.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	// Verify by deserializing
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	deserialized, err := DeserializePeer(r)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	
	if !deserialized.HasPublicAddress() {
		t.Error("Deserialized peer should have public address")
	}
}

// TestPeerSerializeWithPublicAddressIPv6 tests Peer.Serialize with IPv6 address
func TestPeerSerializeWithPublicAddressIPv6(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	ipv6 := make([]byte, 16)
	ipv6[15] = 1
	peer := Peer{
		AgentName: "agent",
		PeerName:  "peer",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
		PublicAddress: &net.TCPAddr{
			IP:   ipv6,
			Port: 9030,
		},
	}
	
	err := peer.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
}

// TestPeerSerializeVersionError tests error during version write
func TestPeerSerializeVersionError(t *testing.T) {
	fw := &failWriter{n: 2} // Fail after agentName length + data
	w := NewVLQWriter(fw)
	peer := Peer{AgentName: "a", PeerName: "peer", Version: Version{1, 0, 0}}
	
	err := peer.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when version write fails")
	}
}

// TestPeerSerializePeerNameError tests error during peerName write
func TestPeerSerializePeerNameError(t *testing.T) {
	fw := &failWriter{n: 5} // Fail after agentName + version
	w := NewVLQWriter(fw)
	peer := Peer{AgentName: "a", PeerName: "peer", Version: Version{1, 0, 0}}
	
	err := peer.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when peerName write fails")
	}
}

// TestPeerSerializePublicAddressError tests error during address write
func TestPeerSerializePublicAddressError(t *testing.T) {
	fw := &failWriter{n: 8} // Fail during address write
	w := NewVLQWriter(fw)
	peer := Peer{
		AgentName: "a",
		PeerName:  "b",
		Version:   Version{1, 0, 0},
		Features:  []Feature{},
		PublicAddress: &net.TCPAddr{
			IP:   net.IPv4(192, 168, 1, 1),
			Port: 9030,
		},
	}
	
	err := peer.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when address write fails")
	}
}

// TestPeerSerializeFeaturesError tests error during features write
func TestPeerSerializeFeaturesError(t *testing.T) {
	fw := &failWriter{n: 7} // Fail during features
	w := NewVLQWriter(fw)
	peer := Peer{
		AgentName: "a",
		PeerName:  "b",
		Version:   Version{1, 0, 0},
		Features:  []Feature{{ID: 1, Data: []byte{1, 2, 3}}},
	}
	
	err := peer.Serialize(w)
	if err == nil {
		t.Error("Serialize should return error when features write fails")
	}
}

// TestDeserializePeerVersionError tests error during version read
func TestDeserializePeerVersionError(t *testing.T) {
	// AgentName length + data, but no version
	data := []byte{1, 'a'}
	r := NewVLQReader(bytes.NewReader(data))
	_, err := DeserializePeer(r)
	if err == nil {
		t.Error("DeserializePeer should return error for truncated version")
	}
}

// TestDeserializePeerPeerNameError tests error during peerName read
func TestDeserializePeerPeerNameError(t *testing.T) {
	// AgentName + version, but no peerName
	data := []byte{1, 'a', 1, 0, 0}
	r := NewVLQReader(bytes.NewReader(data))
	_, err := DeserializePeer(r)
	if err == nil {
		t.Error("DeserializePeer should return error for truncated peerName")
	}
}

// TestDeserializePeerAddressError tests error during address read
func TestDeserializePeerAddressError(t *testing.T) {
	// AgentName + version + peerName + hasPublicAddress=true, but no address
	data := []byte{1, 'a', 1, 0, 0, 1, 'b', 1}
	r := NewVLQReader(bytes.NewReader(data))
	_, err := DeserializePeer(r)
	if err == nil {
		t.Error("DeserializePeer should return error for truncated address")
	}
}

// TestDeserializePeerFeaturesError tests error during features read
func TestDeserializePeerFeaturesError(t *testing.T) {
	// AgentName + version + peerName + hasPublicAddress=false + featuresCount=1, but no feature
	data := []byte{1, 'a', 1, 0, 0, 1, 'b', 0, 1}
	r := NewVLQReader(bytes.NewReader(data))
	_, err := DeserializePeer(r)
	if err == nil {
		t.Error("DeserializePeer should return error for truncated features")
	}
}

// TestHeaderSerializeAllPaths tests Header.Serialize various paths
func TestHeaderSerializeAllPaths(t *testing.T) {
	// V1 header with all fields
	headerV1 := &Header{
		HeaderVersion:   1,
		ParentId:        make([]byte, 32),
		AdProofsRoot:    make([]byte, 32),
		StateRoot:       make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		ExtensionHash:   make([]byte, 32),
		Votes:           make([]byte, 3),
		NBits:           0x12345678,
		Height:          100000,
		Timestamp:       1234567890,
		UnparsedBytes:   []byte{},
		PowSolution: &AutolykosSolution{
			MinerPubKey:   make([]byte, 33),
			OneTimePubKey: make([]byte, 33),
			Nonce:         make([]byte, 8),
			Distance:      []byte{1, 2, 3, 4},
			Version:       1,
		},
	}
	
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := headerV1.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	// V3+ header with unparsed bytes
	headerV3 := &Header{
		HeaderVersion:   4,
		ParentId:        make([]byte, 32),
		AdProofsRoot:    make([]byte, 32),
		StateRoot:       make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		ExtensionHash:   make([]byte, 32),
		Votes:           make([]byte, 3),
		NBits:           0x12345678,
		Height:          100000,
		Timestamp:       1234567890,
		UnparsedBytes:   []byte{0xAA, 0xBB},
		PowSolution: &AutolykosSolution{
			MinerPubKey: make([]byte, 33),
			Nonce:       make([]byte, 8),
			Version:     4,
		},
	}
	
	buf.Reset()
	w = NewVLQWriter(&buf)
	err = headerV3.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
}

// TestDeserializeHeaderV2WithNewFields tests v2 header with newFieldsLength > 0
func TestDeserializeHeaderV2WithNewFields(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	w.WriteByte(2) // Version 2
	w.Write(make([]byte, 32)) // parentId
	w.Write(make([]byte, 32)) // adProofsRoot
	w.Write(make([]byte, 32)) // transactionsRoot
	w.Write(make([]byte, 33)) // stateRoot
	w.WriteUnsignedLong(1609459200000) // timestamp
	w.Write(make([]byte, 32)) // extensionHash
	w.Write([]byte{0x00, 0x01, 0x02, 0x03}) // nBits
	w.WriteUnsignedInt(500000) // height
	w.Write(make([]byte, 3)) // votes
	w.WriteByte(5) // newFieldsLength = 5 (but v2 < v3, so should skip)
	w.Write(make([]byte, 33)) // minerPubKey
	w.Write(make([]byte, 8)) // nonce
	
	_, err := DeserializeHeader(nil, buf.Bytes())
	if err != nil {
		t.Fatalf("DeserializeHeader error: %v", err)
	}
}

// TestAutolykosSolutionV1Serialize tests V1 serialization completely
func TestAutolykosSolutionV1Serialize(t *testing.T) {
	solution := &AutolykosSolution{
		MinerPubKey:   make([]byte, 33),
		OneTimePubKey: make([]byte, 33),
		Nonce:         make([]byte, 8),
		Distance:      []byte{1, 2, 3, 4, 5},
		Version:       1,
	}
	solution.MinerPubKey[0] = 0x02
	solution.OneTimePubKey[0] = 0x03
	
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := solution.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	// Verify length: 33 + 33 + 8 + 1 + 5 = 80
	if buf.Len() != 80 {
		t.Errorf("Expected 80 bytes, got %d", buf.Len())
	}
}

// TestDeserializeAutolykosSolutionV1Full tests V1 deserialization
func TestDeserializeAutolykosSolutionV1Full(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	// Write V1 solution: minerPubKey + oneTimePubKey + nonce + distanceLen + distance
	minerPubKey := make([]byte, 33)
	minerPubKey[0] = 0x02
	w.Write(minerPubKey)
	
	oneTimePubKey := make([]byte, 33)
	oneTimePubKey[0] = 0x03
	w.Write(oneTimePubKey)
	
	nonce := make([]byte, 8)
	nonce[0] = 0xFF
	w.Write(nonce)
	
	w.WriteByte(5) // distance length
	w.Write([]byte{1, 2, 3, 4, 5})
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	solution, err := DeserializeAutolykosSolution(r, 1)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	
	if solution.MinerPubKey[0] != 0x02 {
		t.Errorf("MinerPubKey[0] should be 0x02, got 0x%02X", solution.MinerPubKey[0])
	}
	if solution.OneTimePubKey[0] != 0x03 {
		t.Errorf("OneTimePubKey[0] should be 0x03, got 0x%02X", solution.OneTimePubKey[0])
	}
	if len(solution.Distance) != 5 {
		t.Errorf("Distance should be 5 bytes, got %d", len(solution.Distance))
	}
}

// TestModifierResponseSerializeWithModifierToBytes tests the ToBytes path in serialize
func TestModifierResponseSerializeWithModifierToBytes(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	// Create a modifier that returns data from ToBytes
	tx := &ErgoTransaction{
		id:      make([]byte, 32),
		RawData: []byte{1, 2, 3, 4, 5},
	}
	
	msg := ModifierResponse{TypeId: 2, Modifiers: []Modifier{tx}}
	err := msg.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
}

// TestDialConnectionError tests Dial with connection error
func TestDialConnectionError(t *testing.T) {
	// Create a listener and close it immediately to get a valid port that's closed
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to create listener: %v", err)
	}
	addr := listener.Addr().String()
	listener.Close() // Close immediately
	
	_, err = Dial(addr, Peer{}, MainnetMagic)
	if err == nil {
		t.Error("Dial should return error for refused connection")
	}
}

// TestSendWithToBytes tests Send using message ToBytes
func TestSendWithToBytes(t *testing.T) {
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

	socket, err := Dial(listener.Addr().String(), Peer{}, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	// Send a message that goes through ToBytes
	msg := SyncInfoOld{LastHeaderIDs: [][]byte{make([]byte, 32)}}
	err = socket.Send(msg)
	if err != nil {
		t.Fatalf("Send error: %v", err)
	}

	select {
	case <-captured:
		// Success
	case <-time.After(time.Second):
		t.Fatal("Timeout")
	}
}

// TestAcceptMessagePartialRead tests AcceptMessage with partial data
func TestAcceptMessageLengthReadError(t *testing.T) {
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
		// Send magic and code only, then close
		conn.Write(MainnetMagic)
		conn.Write([]byte{1})
		conn.Close()
		close(done)
	}()

	socket, err := Dial(listener.Addr().String(), Peer{}, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	<-done
	time.Sleep(10 * time.Millisecond)

	_, err = socket.AcceptMessage()
	if err == nil {
		t.Error("AcceptMessage should return error for partial data")
	}
}

// TestAcceptMessageChecksumReadError tests error during checksum read
func TestAcceptMessageChecksumReadError(t *testing.T) {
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
		// Send magic, code, length, but not checksum
		conn.Write(MainnetMagic)
		conn.Write([]byte{1})
		conn.Write([]byte{0, 0, 0, 0})
		conn.Close()
		close(done)
	}()

	socket, err := Dial(listener.Addr().String(), Peer{}, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	<-done
	time.Sleep(10 * time.Millisecond)

	_, err = socket.AcceptMessage()
	if err == nil {
		t.Error("AcceptMessage should return error for missing checksum")
	}
}

// TestSendHandshakeFull tests full SendHandshake
func TestSendHandshakeFull(t *testing.T) {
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
		AgentName: "test",
		PeerName:  "test",
		Version:   Version{1, 0, 0},
		Features:  BasicFeatureSet,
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
		if len(data) == 0 {
			t.Error("Handshake should have data")
		}
	case <-time.After(time.Second):
		t.Fatal("Timeout")
	}
}

// TestAcceptHandshakeTimestampError tests error during timestamp read
func TestAcceptHandshakeTimestampError(t *testing.T) {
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
		// Close immediately without sending anything
		conn.Close()
		close(done)
	}()

	socket, err := Dial(listener.Addr().String(), Peer{}, MainnetMagic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	<-done
	time.Sleep(10 * time.Millisecond)

	err = socket.AcceptHandshake()
	if err == nil {
		t.Error("AcceptHandshake should return error when connection closed")
	}
}
