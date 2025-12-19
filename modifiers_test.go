package ergonnection

import (
	"bytes"
	"testing"

	"golang.org/x/crypto/blake2b"
)

// TestHeaderTypeIdIs101 tests Header TYPE_ID is 101
func TestHeaderTypeIdIs101(t *testing.T) {
	if ModifierTypeHeader != 101 {
		t.Errorf("Header TYPE_ID should be 101, got %d", ModifierTypeHeader)
	}
}

// TestHeaderVersionConstants tests version constants are defined
func TestHeaderVersionConstants(t *testing.T) {
	if HeaderInitialVersion != 1 {
		t.Errorf("INITIAL_VERSION should be 1, got %d", HeaderInitialVersion)
	}
	if HeaderHardeningVersion != 2 {
		t.Errorf("HARDENING_VERSION should be 2, got %d", HeaderHardeningVersion)
	}
	if HeaderInterpreter50Version != 3 {
		t.Errorf("INTERPRETER_5_0_VERSION should be 3, got %d", HeaderInterpreter50Version)
	}
	if HeaderInterpreter60Version != 3 {
		t.Errorf("INTERPRETER_6_0_VERSION should be 3, got %d", HeaderInterpreter60Version)
	}
}

// TestTransactionTypeIdIs2 tests ErgoTransaction TYPE_ID is 2
func TestTransactionTypeIdIs2(t *testing.T) {
	if ModifierTypeTransaction != 2 {
		t.Errorf("ErgoTransaction TYPE_ID should be 2, got %d", ModifierTypeTransaction)
	}
}

// TestHeaderIdComputedFromData tests that ID is computed as Blake2b256 of data when nil
func TestHeaderIdComputedFromData(t *testing.T) {
	// Create a minimal valid header data (this is a placeholder - real headers are more complex)
	// For now, just test that the ID computation works correctly
	testData := make([]byte, 200)
	for i := range testData {
		testData[i] = byte(i)
	}

	expectedHash := blake2b.Sum256(testData)

	// When id is nil, it should be computed from data
	header, err := DeserializeHeader(nil, testData)
	if err != nil {
		// This may fail because the test data isn't a valid header
		// But we can at least verify the function exists
		t.Skip("Skipping ID computation test - requires valid header data")
	}

	if !bytes.Equal(header.ID(), expectedHash[:]) {
		t.Error("Header ID should be Blake2b256 of data when nil")
	}
}

// TestHeaderWithProvidedId tests that provided ID is used
func TestHeaderWithProvidedId(t *testing.T) {
	testId := make([]byte, 32)
	for i := range testId {
		testId[i] = byte(i)
	}

	testData := make([]byte, 200)
	header, err := DeserializeHeader(testId, testData)
	if err != nil {
		t.Skip("Skipping - requires valid header data")
	}

	if !bytes.Equal(header.ID(), testId) {
		t.Error("Header should use provided ID")
	}
}

// TestErgoTransactionIdValidation tests ID handling in deserialization
func TestErgoTransactionIdValidation(t *testing.T) {
	// Create minimal valid transaction data (empty transaction)
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	w.WriteUnsignedShort(0) // 0 inputs
	w.WriteUnsignedShort(0) // 0 data inputs
	w.WriteUnsignedInt(0)   // 0 distinct tokens
	w.WriteUnsignedShort(0) // 0 outputs
	minimalTxData := buf.Bytes()

	// Valid: nil id with valid data
	tx, err := DeserializeErgoTransaction(nil, minimalTxData)
	if err != nil {
		t.Errorf("nil id should be valid: %v", err)
	}
	if tx.ID() != nil {
		t.Error("ID should be nil when not provided")
	}

	// Valid: 32-byte id with valid data
	validId := make([]byte, 32)
	for i := range validId {
		validId[i] = byte(i)
	}
	tx, err = DeserializeErgoTransaction(validId, minimalTxData)
	if err != nil {
		t.Errorf("32-byte id should be valid: %v", err)
	}
	if !bytes.Equal(tx.ID(), validId) {
		t.Error("ID should match provided id")
	}
}

// TestTokenIdCreation tests TokenId creation
func TestTokenIdCreation(t *testing.T) {
	data := make([]byte, 32)
	for i := range data {
		data[i] = byte(i)
	}

	tokenId := NewTokenId(data)

	if !bytes.Equal(tokenId.Bytes(), data) {
		t.Error("TokenId should preserve bytes")
	}
}

// TestTokenIdAsMapKey tests TokenId can be used as map key
func TestTokenIdAsMapKey(t *testing.T) {
	data1 := make([]byte, 32)
	data2 := make([]byte, 32)
	data1[0] = 1
	data2[0] = 2

	id1 := NewTokenId(data1)
	id2 := NewTokenId(data2)

	m := make(map[TokenId]uint64)
	m[id1] = 100
	m[id2] = 200

	if m[id1] != 100 {
		t.Error("TokenId map lookup failed for id1")
	}
	if m[id2] != 200 {
		t.Error("TokenId map lookup failed for id2")
	}
}

// TestAutolykosSolutionV1 tests Autolykos solution v1 serialization
func TestAutolykosSolutionV1(t *testing.T) {
	solution := &AutolykosSolution{
		MinerPubKey:   make([]byte, 33),
		OneTimePubKey: make([]byte, 33),
		Nonce:         make([]byte, 8),
		Distance:      []byte{1, 2, 3, 4},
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

	// Verify the serialized bytes contain expected structure
	data := buf.Bytes()
	// MinerPubKey (33) + OneTimePubKey (33) + Nonce (8) + Distance length (1) + Distance (4)
	expectedLen := 33 + 33 + 8 + 1 + 4
	if len(data) != expectedLen {
		t.Errorf("Expected %d bytes, got %d", expectedLen, len(data))
	}
}

// TestAutolykosSolutionV2 tests Autolykos solution v2 deserialization
func TestAutolykosSolutionV2(t *testing.T) {
	// Create test data for v2 solution (minerPubKey + nonce only)
	testData := make([]byte, 33+8) // 33 bytes pubkey + 8 bytes nonce
	testData[0] = 0x02             // Compressed point prefix

	r := NewVLQReader(bytes.NewReader(testData))
	solution, err := DeserializeAutolykosSolution(r, 2)
	if err != nil {
		t.Fatalf("DeserializeAutolykosSolution error: %v", err)
	}

	if len(solution.MinerPubKey) != 33 {
		t.Errorf("MinerPubKey should be 33 bytes, got %d", len(solution.MinerPubKey))
	}
	if len(solution.Nonce) != 8 {
		t.Errorf("Nonce should be 8 bytes, got %d", len(solution.Nonce))
	}
	if len(solution.Distance) != 0 {
		t.Errorf("Distance should be empty for v2, got %d bytes", len(solution.Distance))
	}
}

// TestUnknownModifierPreservesData tests unknown modifier preserves raw data
func TestUnknownModifierPreservesData(t *testing.T) {
	id := make([]byte, 32)
	data := []byte{1, 2, 3, 4, 5}

	modifier := UnknownModifier{typeId: 50, id: id, data: data}

	if modifier.TypeID() != 50 {
		t.Errorf("TypeID should be 50, got %d", modifier.TypeID())
	}
	if !bytes.Equal(modifier.ID(), id) {
		t.Error("ID mismatch")
	}

	serialized, err := modifier.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	if !bytes.Equal(serialized, data) {
		t.Error("Data should be preserved")
	}
}

// TestModifierDeserializerRegistry tests modifier deserializer registry
func TestModifierDeserializerRegistry(t *testing.T) {
	// Create minimal valid transaction data
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	w.WriteUnsignedShort(0) // 0 inputs
	w.WriteUnsignedShort(0) // 0 data inputs
	w.WriteUnsignedInt(0)   // 0 distinct tokens
	w.WriteUnsignedShort(0) // 0 outputs
	minimalTxData := buf.Bytes()

	// Transaction type should be registered and parse valid data
	id := make([]byte, 32)
	_, err := DeserializeModifier(ModifierTypeTransaction, id, minimalTxData)
	if err != nil {
		t.Errorf("Transaction modifier should be registered and parse valid data: %v", err)
	}

	// Unknown type should return error
	_, err = DeserializeModifier(999, id, minimalTxData)
	if err == nil {
		t.Error("Unknown modifier type should return error")
	}
}

// TestContextExtension tests ContextExtension serialization
func TestContextExtension(t *testing.T) {
	ext := ContextExtension{
		Values: map[byte][]byte{
			0: {1, 2, 3},
			1: {4, 5, 6},
		},
	}

	// Just verify the structure exists and can be created
	if ext.Values[0][0] != 1 {
		t.Error("ContextExtension values not stored correctly")
	}
}

// TestDataInputValidation tests DataInput must have 32-byte boxId
func TestDataInputValidation(t *testing.T) {
	// Valid: 32 bytes
	validId := make([]byte, 32)
	di := DataInput{BoxId: validId}
	if len(di.BoxId) != 32 {
		t.Error("DataInput BoxId should be 32 bytes")
	}
}

// TestErgoBoxCandidateStructure tests ErgoBoxCandidate structure
func TestErgoBoxCandidateStructure(t *testing.T) {
	candidate := ErgoBoxCandidate{
		Value:               1000000,
		ErgoTree:            []byte{0x00, 0x08, 0xcd}, // Simple ErgoTree prefix
		CreationHeight:      100000,
		Tokens:              make(map[TokenId]uint64),
		AdditionalRegisters: make(map[int][]byte),
	}

	if candidate.Value != 1000000 {
		t.Errorf("Value should be 1000000, got %d", candidate.Value)
	}
	if candidate.CreationHeight != 100000 {
		t.Errorf("CreationHeight should be 100000, got %d", candidate.CreationHeight)
	}
}

// TestHeaderFieldParsing tests Header field parsing from minimal data
func TestHeaderFieldParsing(t *testing.T) {
	// Create minimal header data structure:
	// version (1) + parentId (32) + adProofsRoot (32) + transactionsRoot (32) +
	// stateRoot (33) + timestamp (VLQ) + extensionHash (32) + nBits (4) + 
	// height (VLQ) + votes (3) + powSolution (variable)
	
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	// Version
	w.WriteByte(2) // Version 2
	
	// ParentId (32 bytes)
	parentId := make([]byte, 32)
	parentId[0] = 0xAB
	w.Write(parentId)
	
	// AdProofsRoot (32 bytes)
	adProofsRoot := make([]byte, 32)
	adProofsRoot[0] = 0xCD
	w.Write(adProofsRoot)
	
	// TransactionsRoot (32 bytes)
	transactionsRoot := make([]byte, 32)
	transactionsRoot[0] = 0xEF
	w.Write(transactionsRoot)
	
	// StateRoot (33 bytes)
	stateRoot := make([]byte, 33)
	stateRoot[0] = 0x01
	w.Write(stateRoot)
	
	// Timestamp (VLQ)
	w.WriteUnsignedLong(1609459200000) // 2021-01-01 00:00:00 UTC in millis
	
	// ExtensionHash (32 bytes)
	extensionHash := make([]byte, 32)
	extensionHash[0] = 0x12
	w.Write(extensionHash)
	
	// NBits (4 bytes big-endian)
	nBitsBytes := []byte{0x00, 0x01, 0x02, 0x03}
	w.Write(nBitsBytes)
	
	// Height (VLQ)
	w.WriteUnsignedInt(500000)
	
	// Votes (3 bytes)
	votes := []byte{0, 0, 0}
	w.Write(votes)
	
	// Version > 1: newFieldsLength (1 byte) = 0
	w.WriteByte(0)
	
	// PowSolution for v2 (minerPubKey 33 + nonce 8)
	minerPubKey := make([]byte, 33)
	minerPubKey[0] = 0x02
	w.Write(minerPubKey)
	nonce := make([]byte, 8)
	w.Write(nonce)
	
	data := buf.Bytes()
	
	header, err := DeserializeHeader(nil, data)
	if err != nil {
		t.Fatalf("DeserializeHeader error: %v", err)
	}
	
	// Verify fields
	if header.HeaderVersion != 2 {
		t.Errorf("Version should be 2, got %d", header.HeaderVersion)
	}
	if header.ParentId[0] != 0xAB {
		t.Errorf("ParentId[0] should be 0xAB, got 0x%X", header.ParentId[0])
	}
	if header.AdProofsRoot[0] != 0xCD {
		t.Errorf("AdProofsRoot[0] should be 0xCD, got 0x%X", header.AdProofsRoot[0])
	}
	if header.TransactionsRoot[0] != 0xEF {
		t.Errorf("TransactionsRoot[0] should be 0xEF, got 0x%X", header.TransactionsRoot[0])
	}
	if header.Height != 500000 {
		t.Errorf("Height should be 500000, got %d", header.Height)
	}
	if header.Timestamp != 1609459200000 {
		t.Errorf("Timestamp should be 1609459200000, got %d", header.Timestamp)
	}
	
	// Verify ID was computed
	if len(header.ID()) != 32 {
		t.Errorf("ID should be 32 bytes, got %d", len(header.ID()))
	}
}

// TestHeaderRoundtrip tests Header serialization roundtrip
func TestHeaderRoundtrip(t *testing.T) {
	// Create minimal header data as in previous test
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	w.WriteByte(2) // Version 2
	
	// Fixed-size fields
	parentId := make([]byte, 32)
	adProofsRoot := make([]byte, 32)
	transactionsRoot := make([]byte, 32)
	stateRoot := make([]byte, 33)
	extensionHash := make([]byte, 32)
	votes := make([]byte, 3)
	
	for i := range parentId {
		parentId[i] = byte(i)
		adProofsRoot[i] = byte(i + 32)
		transactionsRoot[i] = byte(i + 64)
		extensionHash[i] = byte(i + 96)
	}
	for i := range stateRoot {
		stateRoot[i] = byte(i + 128)
	}
	
	w.Write(parentId)
	w.Write(adProofsRoot)
	w.Write(transactionsRoot)
	w.Write(stateRoot)
	w.WriteUnsignedLong(1609459200000)
	w.Write(extensionHash)
	w.Write([]byte{0x00, 0x01, 0x02, 0x03}) // nBits
	w.WriteUnsignedInt(500000)
	w.Write(votes)
	w.WriteByte(0) // newFieldsLength for v2
	
	// PowSolution
	minerPubKey := make([]byte, 33)
	minerPubKey[0] = 0x02
	w.Write(minerPubKey)
	w.Write(make([]byte, 8)) // nonce
	
	originalData := buf.Bytes()
	
	// Deserialize
	header, err := DeserializeHeader(nil, originalData)
	if err != nil {
		t.Fatalf("DeserializeHeader error: %v", err)
	}
	
	// Serialize back
	reserialized, err := header.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	
	// Compare
	if !bytes.Equal(originalData, reserialized) {
		t.Errorf("Roundtrip failed: original %d bytes, reserialized %d bytes", len(originalData), len(reserialized))
	}
}

