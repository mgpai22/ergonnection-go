package ergonnection

import (
	"bytes"
	"testing"
)

// TestUnknownMessageCodeThrows tests that unknown message code throws error
func TestUnknownMessageCodeThrows(t *testing.T) {
	_, err := DeserializeMessage(999, []byte{})
	if err == nil {
		t.Error("Unknown message code should throw error")
	}
}

// TestAllRegisteredCodesSupported tests all registered message codes are supported
func TestAllRegisteredCodesSupported(t *testing.T) {
	// GetPeers (code 1)
	_, err := DeserializeMessage(1, []byte{})
	if err != nil {
		t.Errorf("GetPeers should be supported: %v", err)
	}

	// Peers (code 2) - empty list (zigzag encoded 0 = 0x00)
	_, err = DeserializeMessage(2, []byte{0x00})
	if err != nil {
		t.Errorf("Peers should be supported: %v", err)
	}

	// Inv (code 55) - empty
	_, err = DeserializeMessage(55, []byte{0x01, 0x00}) // typeId=1, count=0
	if err != nil {
		t.Errorf("Inv should be supported: %v", err)
	}

	// ModifierRequest (code 22) - empty
	_, err = DeserializeMessage(22, []byte{0x01, 0x00}) // typeId=1, count=0
	if err != nil {
		t.Errorf("ModifierRequest should be supported: %v", err)
	}

	// ModifierResponse (code 33) - empty
	_, err = DeserializeMessage(33, []byte{0x01, 0x00}) // typeId=1, count=0
	if err != nil {
		t.Errorf("ModifierResponse should be supported: %v", err)
	}

	// SyncInfo (code 65) - old format with 1 element
	syncOldData := make([]byte, 1+32) // count=1 (VLQ) + 32-byte header ID
	syncOldData[0] = 0x01             // count = 1
	_, err = DeserializeMessage(65, syncOldData)
	if err != nil {
		t.Errorf("SyncInfo should be supported: %v", err)
	}
}

// TestGetPeersHasCode1 tests GetPeers has code 1
func TestGetPeersHasCode1(t *testing.T) {
	if CodeGetPeers != 1 {
		t.Errorf("GetPeers code should be 1, got %d", CodeGetPeers)
	}
	msg := GetPeers{}
	if msg.Code() != 1 {
		t.Errorf("GetPeers.Code() should be 1, got %d", msg.Code())
	}
}

// TestGetPeersSerializesToEmpty tests GetPeers serializes to empty bytes
func TestGetPeersSerializesToEmpty(t *testing.T) {
	msg := GetPeers{}
	data, err := msg.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if len(data) != 0 {
		t.Errorf("GetPeers should serialize to empty, got %d bytes", len(data))
	}
}

// TestGetPeersDeserializesFromEmpty tests GetPeers deserializes from empty bytes
func TestGetPeersDeserializesFromEmpty(t *testing.T) {
	msg, err := DeserializeMessage(1, []byte{})
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	if msg == nil {
		t.Error("Message should not be nil")
	}
	if _, ok := msg.(GetPeers); !ok {
		t.Error("Message should be GetPeers")
	}
}

// TestGetPeersRoundtrip tests GetPeers roundtrip
func TestGetPeersRoundtrip(t *testing.T) {
	original := GetPeers{}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(CodeGetPeers, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	if deserialized == nil {
		t.Error("Deserialized message should not be nil")
	}
}

// TestPeersHasCode2 tests Peers has code 2
func TestPeersHasCode2(t *testing.T) {
	if CodePeers != 2 {
		t.Errorf("Peers code should be 2, got %d", CodePeers)
	}
	msg := Peers{PeerList: []Peer{}}
	if msg.Code() != 2 {
		t.Errorf("Peers.Code() should be 2, got %d", msg.Code())
	}
}

// TestEmptyPeersRoundtrip tests empty peers list roundtrip
func TestEmptyPeersRoundtrip(t *testing.T) {
	original := Peers{PeerList: []Peer{}}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(CodePeers, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	peers := deserialized.(Peers)
	if len(peers.PeerList) != 0 {
		t.Errorf("Peers list should be empty, got %d", len(peers.PeerList))
	}
}

// TestMultiplePeersRoundtrip tests peers with multiple entries roundtrip
func TestMultiplePeersRoundtrip(t *testing.T) {
	peerList := []Peer{
		{AgentName: "ergo-mainnet-5.0", PeerName: "Node1", Version: Version{5, 0, 14}, Features: []Feature{}},
		{AgentName: "ergo-mainnet-5.0", PeerName: "Node2", Version: Version{5, 0, 13}, Features: []Feature{}},
	}
	original := Peers{PeerList: peerList}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(CodePeers, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	peers := deserialized.(Peers)
	if len(peers.PeerList) != 2 {
		t.Fatalf("Peers list should have 2 entries, got %d", len(peers.PeerList))
	}
	if peers.PeerList[0].PeerName != "Node1" {
		t.Errorf("First peer name should be Node1, got %s", peers.PeerList[0].PeerName)
	}
	if peers.PeerList[1].PeerName != "Node2" {
		t.Errorf("Second peer name should be Node2, got %s", peers.PeerList[1].PeerName)
	}
}

// TestInvHasCode55 tests Inv has code 55
func TestInvHasCode55(t *testing.T) {
	if CodeInv != 55 {
		t.Errorf("Inv code should be 55, got %d", CodeInv)
	}
	msg := Inv{TypeId: 1, Elements: [][]byte{}}
	if msg.Code() != 55 {
		t.Errorf("Inv.Code() should be 55, got %d", msg.Code())
	}
}

// TestEmptyInvRoundtrip tests empty Inv roundtrip
func TestEmptyInvRoundtrip(t *testing.T) {
	original := Inv{TypeId: 101, Elements: [][]byte{}}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(CodeInv, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	inv := deserialized.(Inv)
	if inv.TypeId != 101 {
		t.Errorf("TypeId should be 101, got %d", inv.TypeId)
	}
	if len(inv.Elements) != 0 {
		t.Errorf("Elements should be empty, got %d", len(inv.Elements))
	}
}

// TestInvWithElementsRoundtrip tests Inv with multiple 32-byte IDs roundtrip
func TestInvWithElementsRoundtrip(t *testing.T) {
	id1 := make([]byte, 32)
	id2 := make([]byte, 32)
	for i := 0; i < 32; i++ {
		id1[i] = byte(i)
		id2[i] = byte(255 - i)
	}

	original := Inv{TypeId: 2, Elements: [][]byte{id1, id2}}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(CodeInv, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	inv := deserialized.(Inv)
	if inv.TypeId != 2 {
		t.Errorf("TypeId should be 2, got %d", inv.TypeId)
	}
	if len(inv.Elements) != 2 {
		t.Fatalf("Elements should have 2 entries, got %d", len(inv.Elements))
	}
	if !bytes.Equal(id1, inv.Elements[0]) {
		t.Error("First element mismatch")
	}
	if !bytes.Equal(id2, inv.Elements[1]) {
		t.Error("Second element mismatch")
	}
}

// TestModifierRequestHasCode22 tests ModifierRequest has code 22
func TestModifierRequestHasCode22(t *testing.T) {
	if CodeModifierRequest != 22 {
		t.Errorf("ModifierRequest code should be 22, got %d", CodeModifierRequest)
	}
	msg := ModifierRequest{TypeId: 1, Elements: [][]byte{}}
	if msg.Code() != 22 {
		t.Errorf("ModifierRequest.Code() should be 22, got %d", msg.Code())
	}
}

// TestEmptyModifierRequestRoundtrip tests empty ModifierRequest roundtrip
func TestEmptyModifierRequestRoundtrip(t *testing.T) {
	original := ModifierRequest{TypeId: 101, Elements: [][]byte{}}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(CodeModifierRequest, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	req := deserialized.(ModifierRequest)
	if req.TypeId != 101 {
		t.Errorf("TypeId should be 101, got %d", req.TypeId)
	}
	if len(req.Elements) != 0 {
		t.Errorf("Elements should be empty, got %d", len(req.Elements))
	}
}

// TestModifierRequestWithElementsRoundtrip tests ModifierRequest with elements roundtrip
func TestModifierRequestWithElementsRoundtrip(t *testing.T) {
	id1 := make([]byte, 32)
	id2 := make([]byte, 32)
	for i := 0; i < 32; i++ {
		id1[i] = byte(i * 2)
		id2[i] = byte(i * 3)
	}

	original := ModifierRequest{TypeId: 101, Elements: [][]byte{id1, id2}}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(CodeModifierRequest, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	req := deserialized.(ModifierRequest)
	if req.TypeId != 101 {
		t.Errorf("TypeId should be 101, got %d", req.TypeId)
	}
	if len(req.Elements) != 2 {
		t.Fatalf("Elements should have 2 entries, got %d", len(req.Elements))
	}
	if !bytes.Equal(id1, req.Elements[0]) {
		t.Error("First element mismatch")
	}
	if !bytes.Equal(id2, req.Elements[1]) {
		t.Error("Second element mismatch")
	}
}

// TestModifierResponseHasCode33 tests ModifierResponse has code 33
func TestModifierResponseHasCode33(t *testing.T) {
	if CodeModifierResponse != 33 {
		t.Errorf("ModifierResponse code should be 33, got %d", CodeModifierResponse)
	}
	msg := ModifierResponse{TypeId: 1, Modifiers: []Modifier{}}
	if msg.Code() != 33 {
		t.Errorf("ModifierResponse.Code() should be 33, got %d", msg.Code())
	}
}

// TestEmptyModifierResponseRoundtrip tests empty ModifierResponse roundtrip
func TestEmptyModifierResponseRoundtrip(t *testing.T) {
	original := ModifierResponse{TypeId: 101, Modifiers: []Modifier{}}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(CodeModifierResponse, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	resp := deserialized.(ModifierResponse)
	if resp.TypeId != 101 {
		t.Errorf("TypeId should be 101, got %d", resp.TypeId)
	}
	if len(resp.Modifiers) != 0 {
		t.Errorf("Modifiers should be empty, got %d", len(resp.Modifiers))
	}
}

// TestUnknownModifierTypePreservesBytes tests unknown modifier type preserves bytes
func TestUnknownModifierTypePreservesBytes(t *testing.T) {
	// Create raw bytes for a modifier response with an unknown type
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)

	unknownTypeId := 50
	modifierId := make([]byte, 32)
	modifierData := []byte{1, 2, 3, 4, 5}
	for i := 0; i < 32; i++ {
		modifierId[i] = byte(i)
	}

	w.WriteByte(byte(unknownTypeId))
	w.WriteUnsignedInt(1) // 1 modifier
	w.Write(modifierId)
	w.WriteUnsignedInt(uint32(len(modifierData)))
	w.Write(modifierData)

	deserialized, err := DeserializeMessage(CodeModifierResponse, buf.Bytes())
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	resp := deserialized.(ModifierResponse)
	if resp.TypeId != 50 {
		t.Errorf("TypeId should be 50, got %d", resp.TypeId)
	}
	if len(resp.Modifiers) != 1 {
		t.Fatalf("Modifiers should have 1 entry, got %d", len(resp.Modifiers))
	}
	// The modifier should have preserved the data
	data, err := resp.Modifiers[0].ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if !bytes.Equal(modifierData, data) {
		t.Error("Modifier data should be preserved")
	}
}

// TestSyncInfoHasCode65 tests SyncInfoOld and SyncInfoNew have same code 65
func TestSyncInfoHasCode65(t *testing.T) {
	if CodeSyncInfo != 65 {
		t.Errorf("SyncInfo code should be 65, got %d", CodeSyncInfo)
	}
}

// TestSyncInfoOldSingleElementRoundtrip tests SyncInfoOld with single element roundtrip
func TestSyncInfoOldSingleElementRoundtrip(t *testing.T) {
	headerId := make([]byte, 32)
	for i := 0; i < 32; i++ {
		headerId[i] = byte(i)
	}

	original := SyncInfoOld{LastHeaderIDs: [][]byte{headerId}}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(65, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	syncInfo, ok := deserialized.(SyncInfoOld)
	if !ok {
		t.Fatal("Should be SyncInfoOld")
	}
	if len(syncInfo.LastHeaderIDs) != 1 {
		t.Errorf("LastHeaderIDs should have 1 entry, got %d", len(syncInfo.LastHeaderIDs))
	}
}

// TestSyncInfoOldWithHeadersRoundtrip tests SyncInfoOld with header IDs roundtrip
func TestSyncInfoOldWithHeadersRoundtrip(t *testing.T) {
	headerId1 := make([]byte, 32)
	headerId2 := make([]byte, 32)
	for i := 0; i < 32; i++ {
		headerId1[i] = byte(i)
		headerId2[i] = byte(31 - i)
	}

	original := SyncInfoOld{LastHeaderIDs: [][]byte{headerId1, headerId2}}
	data, err := original.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	deserialized, err := DeserializeMessage(65, data)
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	syncInfo, ok := deserialized.(SyncInfoOld)
	if !ok {
		t.Fatal("Should be SyncInfoOld")
	}
	if len(syncInfo.LastHeaderIDs) != 2 {
		t.Fatalf("LastHeaderIDs should have 2 entries, got %d", len(syncInfo.LastHeaderIDs))
	}
	if !bytes.Equal(headerId1, syncInfo.LastHeaderIDs[0]) {
		t.Error("First header ID mismatch")
	}
	if !bytes.Equal(headerId2, syncInfo.LastHeaderIDs[1]) {
		t.Error("Second header ID mismatch")
	}
}

// TestSyncInfoNewFormatDetection tests SyncInfoNew format detection
func TestSyncInfoNewFormatDetection(t *testing.T) {
	// SyncInfoNew format starts with 0 (unsigned short) followed by -1 (byte)
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	w.WriteUnsignedShort(0) // 0
	w.WriteByte(0xFF)       // -1
	w.WriteByte(0)          // 0 headers

	deserialized, err := DeserializeMessage(65, buf.Bytes())
	if err != nil {
		t.Fatalf("DeserializeMessage error: %v", err)
	}
	_, ok := deserialized.(SyncInfoNew)
	if !ok {
		t.Error("Should be SyncInfoNew")
	}
}

// TestGetPeersDeterministic tests GetPeers produces identical bytes
func TestGetPeersDeterministic(t *testing.T) {
	msg := GetPeers{}
	bytes1, _ := msg.ToBytes()
	bytes2, _ := msg.ToBytes()
	if !bytes.Equal(bytes1, bytes2) {
		t.Error("GetPeers serialization should be deterministic")
	}
}

// TestPeersDeterministic tests Peers produces identical bytes
func TestPeersDeterministic(t *testing.T) {
	msg := Peers{PeerList: []Peer{
		{AgentName: "agent", PeerName: "peer", Version: Version{1, 0, 0}, Features: []Feature{}},
	}}
	bytes1, _ := msg.ToBytes()
	bytes2, _ := msg.ToBytes()
	if !bytes.Equal(bytes1, bytes2) {
		t.Error("Peers serialization should be deterministic")
	}
}

// TestInvDeterministic tests Inv produces identical bytes
func TestInvDeterministic(t *testing.T) {
	id := make([]byte, 32)
	for i := 0; i < 32; i++ {
		id[i] = byte(i)
	}
	msg := Inv{TypeId: 1, Elements: [][]byte{id}}
	bytes1, _ := msg.ToBytes()
	bytes2, _ := msg.ToBytes()
	if !bytes.Equal(bytes1, bytes2) {
		t.Error("Inv serialization should be deterministic")
	}
}

// TestModifierRequestDeterministic tests ModifierRequest produces identical bytes
func TestModifierRequestDeterministic(t *testing.T) {
	id := make([]byte, 32)
	for i := 0; i < 32; i++ {
		id[i] = byte(i)
	}
	msg := ModifierRequest{TypeId: 1, Elements: [][]byte{id}}
	bytes1, _ := msg.ToBytes()
	bytes2, _ := msg.ToBytes()
	if !bytes.Equal(bytes1, bytes2) {
		t.Error("ModifierRequest serialization should be deterministic")
	}
}

// TestSyncInfoOldDeterministic tests SyncInfoOld produces identical bytes
func TestSyncInfoOldDeterministic(t *testing.T) {
	id := make([]byte, 32)
	for i := 0; i < 32; i++ {
		id[i] = byte(i)
	}
	msg := SyncInfoOld{LastHeaderIDs: [][]byte{id}}
	bytes1, _ := msg.ToBytes()
	bytes2, _ := msg.ToBytes()
	if !bytes.Equal(bytes1, bytes2) {
		t.Error("SyncInfoOld serialization should be deterministic")
	}
}

// TestUnknownModifierTypeThrows tests unknown modifier type throws error
func TestUnknownModifierTypeThrows(t *testing.T) {
	id := make([]byte, 32)
	_, err := DeserializeModifier(999, id, []byte{})
	if err == nil {
		t.Error("Unknown modifier type should throw error")
	}
}

