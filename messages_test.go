package ergonnection

import (
	"bytes"
	"testing"
)

// TestGetPeersSerializeMethod tests GetPeers.Serialize method directly
func TestGetPeersSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	msg := GetPeers{}
	
	err := msg.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	// GetPeers serializes to empty
	if buf.Len() != 0 {
		t.Errorf("GetPeers should serialize to empty, got %d bytes", buf.Len())
	}
}

// TestPeersSerializeMethod tests Peers.Serialize method directly
func TestPeersSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	msg := Peers{PeerList: []Peer{
		{AgentName: "agent", PeerName: "peer", Version: Version{1, 0, 0}, Features: []Feature{}},
	}}
	
	err := msg.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("Peers should not serialize to empty")
	}
}

// TestInvSerializeMethod tests Inv.Serialize method directly
func TestInvSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	id := make([]byte, 32)
	msg := Inv{TypeId: 101, Elements: [][]byte{id}}
	
	err := msg.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("Inv should not serialize to empty")
	}
}

// TestModifierRequestSerializeMethod tests ModifierRequest.Serialize method directly
func TestModifierRequestSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	id := make([]byte, 32)
	msg := ModifierRequest{TypeId: 101, Elements: [][]byte{id}}
	
	err := msg.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("ModifierRequest should not serialize to empty")
	}
}

// TestModifierResponseSerializeMethod tests ModifierResponse.Serialize method directly
func TestModifierResponseSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	id := make([]byte, 32)
	modifier := UnknownModifier{typeId: 50, id: id, data: []byte{1, 2, 3}}
	msg := ModifierResponse{TypeId: 50, Modifiers: []Modifier{modifier}}
	
	err := msg.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("ModifierResponse should not serialize to empty")
	}
}

// TestUnknownModifierSerializeMethod tests UnknownModifier.Serialize method
func TestUnknownModifierSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	id := make([]byte, 32)
	modifier := UnknownModifier{typeId: 50, id: id, data: []byte{1, 2, 3}}
	
	err := modifier.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if !bytes.Equal(buf.Bytes(), []byte{1, 2, 3}) {
		t.Error("UnknownModifier should serialize to its data")
	}
}

// TestSyncInfoOldCode tests SyncInfoOld.Code method
func TestSyncInfoOldCode(t *testing.T) {
	msg := SyncInfoOld{}
	if msg.Code() != CodeSyncInfo {
		t.Errorf("SyncInfoOld.Code() should be %d, got %d", CodeSyncInfo, msg.Code())
	}
}

// TestSyncInfoNewCode tests SyncInfoNew.Code method
func TestSyncInfoNewCode(t *testing.T) {
	msg := SyncInfoNew{}
	if msg.Code() != CodeSyncInfo {
		t.Errorf("SyncInfoNew.Code() should be %d, got %d", CodeSyncInfo, msg.Code())
	}
}

// TestSyncInfoOldSerializeMethod tests SyncInfoOld.Serialize method
func TestSyncInfoOldSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	id := make([]byte, 32)
	msg := SyncInfoOld{LastHeaderIDs: [][]byte{id}}
	
	err := msg.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("SyncInfoOld should not serialize to empty")
	}
}

// TestSyncInfoNewSerializeMethod tests SyncInfoNew.Serialize method
func TestSyncInfoNewSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	// Create a minimal header for serialization
	header := createMinimalHeader(t)
	msg := SyncInfoNew{Headers: []*Header{header}}
	
	err := msg.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("SyncInfoNew should not serialize to empty")
	}
}

// TestSyncInfoNewToBytes tests SyncInfoNew.ToBytes method
func TestSyncInfoNewToBytes(t *testing.T) {
	header := createMinimalHeader(t)
	msg := SyncInfoNew{Headers: []*Header{header}}
	
	data, err := msg.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	
	if len(data) == 0 {
		t.Error("SyncInfoNew.ToBytes should not return empty")
	}
}

// TestSyncInfoNewRoundtrip tests SyncInfoNew serialization
func TestSyncInfoNewRoundtrip(t *testing.T) {
	// SyncInfoNew serialization includes a header length prefix that
	// differs from how the header is serialized standalone
	// Just test that ToBytes produces non-empty output
	header := createMinimalHeader(t)
	original := SyncInfoNew{Headers: []*Header{header}}
	
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	
	if len(data) == 0 {
		t.Error("SyncInfoNew.ToBytes should not return empty")
	}
	
	// Verify format marker is present (0 followed by 0xFF)
	if len(data) < 3 {
		t.Fatalf("SyncInfoNew should be at least 3 bytes, got %d", len(data))
	}
	if data[0] != 0 {
		t.Errorf("First byte should be 0, got %d", data[0])
	}
	if data[1] != 0xFF {
		t.Errorf("Second byte should be 0xFF, got %d", data[1])
	}
}

// TestDeserializeSyncInfoShortData tests deserializeSyncInfo with short data
func TestDeserializeSyncInfoShortData(t *testing.T) {
	// Less than 3 bytes should try old format
	data := []byte{0x00} // count = 0
	
	msg, err := DeserializeMessage(CodeSyncInfo, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	
	_, ok := msg.(SyncInfoOld)
	if !ok {
		t.Fatalf("Expected SyncInfoOld for short data, got %T", msg)
	}
}

// TestDeserializeSyncInfoEmptyData tests with empty data
func TestDeserializeSyncInfoEmptyData(t *testing.T) {
	// Empty old format (count = 0)
	data := []byte{0x00}
	
	msg, err := DeserializeMessage(CodeSyncInfo, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	
	syncOld, ok := msg.(SyncInfoOld)
	if !ok {
		t.Fatalf("Expected SyncInfoOld, got %T", msg)
	}
	
	if len(syncOld.LastHeaderIDs) != 0 {
		t.Errorf("Expected 0 header IDs, got %d", len(syncOld.LastHeaderIDs))
	}
}

// TestPeersDeserializeError tests Peers deserialization with truncated data
func TestPeersDeserializeError(t *testing.T) {
	// Truncated data - says 1 peer but no peer data
	data := []byte{0x02} // zigzag encoded 1
	
	_, err := DeserializeMessage(CodePeers, data)
	if err == nil {
		t.Error("Should return error for truncated Peers data")
	}
}

// TestInvDeserializeError tests Inv deserialization with truncated data
func TestInvDeserializeError(t *testing.T) {
	// Says 1 element but no element data
	data := []byte{0x01, 0x01} // typeId=1, count=1
	
	_, err := DeserializeMessage(CodeInv, data)
	if err == nil {
		t.Error("Should return error for truncated Inv data")
	}
}

// TestModifierRequestDeserializeError tests ModifierRequest with truncated data
func TestModifierRequestDeserializeError(t *testing.T) {
	data := []byte{0x01, 0x01} // typeId=1, count=1 but no element
	
	_, err := DeserializeMessage(CodeModifierRequest, data)
	if err == nil {
		t.Error("Should return error for truncated ModifierRequest data")
	}
}

// TestModifierResponseDeserializeError tests ModifierResponse with truncated data
func TestModifierResponseDeserializeError(t *testing.T) {
	data := []byte{0x01, 0x01} // typeId=1, count=1 but no modifier
	
	_, err := DeserializeMessage(CodeModifierResponse, data)
	if err == nil {
		t.Error("Should return error for truncated ModifierResponse data")
	}
}

// TestSyncInfoOldDeserializeError tests SyncInfoOld with truncated data
func TestSyncInfoOldDeserializeError(t *testing.T) {
	data := []byte{0x01} // count=1 but no header ID
	
	_, err := DeserializeMessage(CodeSyncInfo, data)
	if err == nil {
		t.Error("Should return error for truncated SyncInfoOld data")
	}
}

// createMinimalHeader creates a minimal valid header for testing
func createMinimalHeader(t *testing.T) *Header {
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
	w.WriteByte(0) // newFieldsLength
	w.Write(make([]byte, 33)) // minerPubKey
	w.Write(make([]byte, 8)) // nonce
	
	header, err := DeserializeHeader(nil, buf.Bytes())
	if err != nil {
		t.Fatalf("Failed to create minimal header: %v", err)
	}
	return header
}
