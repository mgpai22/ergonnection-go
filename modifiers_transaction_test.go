package ergonnection

import (
	"bytes"
	"testing"
)

// TestSimpleTransactionRoundtrip tests a simple transaction serialization roundtrip
func TestSimpleTransactionRoundtrip(t *testing.T) {
	// Build a minimal transaction with 1 input, 0 data inputs, 1 output
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)

	// 1 input
	w.WriteUnsignedShort(1)

	// Input: box ID (32 bytes)
	boxId := make([]byte, 32)
	for i := range boxId {
		boxId[i] = byte(i)
	}
	w.Write(boxId)

	// Spending proof: proof length (0 = empty proof)
	w.WriteUnsignedShort(0)
	// Context extension: size 0
	w.WriteByte(0)

	// 0 data inputs
	w.WriteUnsignedShort(0)

	// 0 distinct token IDs
	w.WriteUnsignedInt(0)

	// 1 output
	w.WriteUnsignedShort(1)

	// Output:
	// Value (nanoErgs)
	w.WriteUnsignedLong(1000000000)

	// Simple P2PK: header 0x00 (no size, no segregation) + SigmaProp type + ProveDlog + 33-byte pubkey
	// Total: 1 (header) + 1 (type) + 1 (opcode) + 33 (pubkey) = 36 bytes
	simpleTree := make([]byte, 36)
	simpleTree[0] = 0x00      // header: no size flag, no constant segregation
	simpleTree[1] = 0x08      // SigmaProp type
	simpleTree[2] = 0xCD      // ProveDlog opcode
	simpleTree[3] = 0x02      // Compressed point prefix
	for i := 4; i < 36; i++ { // Fill rest of 33-byte pubkey
		simpleTree[i] = byte(i - 3)
	}
	w.Write(simpleTree)

	// Creation height
	w.WriteUnsignedInt(100000)

	// 0 tokens
	w.WriteByte(0)

	// 0 additional registers
	w.WriteByte(0)

	txData := buf.Bytes()

	// Deserialize
	tx, err := DeserializeErgoTransaction(nil, txData)
	if err != nil {
		t.Fatalf("DeserializeErgoTransaction error: %v", err)
	}

	// Verify parsed structure
	if len(tx.Inputs) != 1 {
		t.Errorf("Expected 1 input, got %d", len(tx.Inputs))
	}
	if len(tx.DataInputs) != 0 {
		t.Errorf("Expected 0 data inputs, got %d", len(tx.DataInputs))
	}
	if len(tx.OutputCandidates) != 1 {
		t.Errorf("Expected 1 output, got %d", len(tx.OutputCandidates))
	}

	// Verify input box ID
	if !bytes.Equal(tx.Inputs[0].ID, boxId) {
		t.Error("Input box ID mismatch")
	}

	// Verify output
	output := tx.OutputCandidates[0]
	if output.Value != 1000000000 {
		t.Errorf("Expected value 1000000000, got %d", output.Value)
	}
	if output.CreationHeight != 100000 {
		t.Errorf("Expected creation height 100000, got %d", output.CreationHeight)
	}
	if len(output.Tokens) != 0 {
		t.Errorf("Expected 0 tokens, got %d", len(output.Tokens))
	}
}

// TestTransactionWithTokens tests transaction with tokens
func TestTransactionWithTokens(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)

	// 1 input
	w.WriteUnsignedShort(1)
	boxId := make([]byte, 32)
	w.Write(boxId)
	w.WriteUnsignedShort(0) // empty proof
	w.WriteByte(0)          // empty context extension

	// 0 data inputs
	w.WriteUnsignedShort(0)

	// 2 distinct token IDs
	w.WriteUnsignedInt(2)
	token1 := make([]byte, 32)
	token1[0] = 0x01
	w.Write(token1)
	token2 := make([]byte, 32)
	token2[0] = 0x02
	w.Write(token2)

	// 1 output
	w.WriteUnsignedShort(1)

	// Output with tokens
	w.WriteUnsignedLong(1000000)

	// Simple ErgoTree (36 bytes)
	simpleTree := make([]byte, 36)
	simpleTree[0] = 0x00 // header
	simpleTree[1] = 0x08 // SigmaProp
	simpleTree[2] = 0xCD // ProveDlog
	simpleTree[3] = 0x02 // pubkey prefix
	w.Write(simpleTree)

	w.WriteUnsignedInt(100000) // creation height

	// 2 tokens
	w.WriteByte(2)
	w.WriteUnsignedInt(0)       // token index 0
	w.WriteUnsignedLong(100)    // amount
	w.WriteUnsignedInt(1)       // token index 1
	w.WriteUnsignedLong(200)    // amount

	w.WriteByte(0) // 0 registers

	txData := buf.Bytes()

	tx, err := DeserializeErgoTransaction(nil, txData)
	if err != nil {
		t.Fatalf("DeserializeErgoTransaction error: %v", err)
	}

	output := tx.OutputCandidates[0]
	if len(output.Tokens) != 2 {
		t.Errorf("Expected 2 tokens, got %d", len(output.Tokens))
	}

	// Verify token amounts
	tid1 := NewTokenId(token1)
	tid2 := NewTokenId(token2)
	if output.Tokens[tid1] != 100 {
		t.Errorf("Expected token1 amount 100, got %d", output.Tokens[tid1])
	}
	if output.Tokens[tid2] != 200 {
		t.Errorf("Expected token2 amount 200, got %d", output.Tokens[tid2])
	}
}

// TestInputSerialization tests Input serialization roundtrip
func TestInputSerialization(t *testing.T) {
	input := Input{
		ID: make([]byte, 32),
		SpendingProof: ProverResult{
			Proof: []byte{0x01, 0x02, 0x03},
			Extension: ContextExtension{
				Values: make(map[byte][]byte),
			},
		},
	}
	for i := range input.ID {
		input.ID[i] = byte(i)
	}

	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := input.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	// Verify serialized bytes
	data := buf.Bytes()
	// Expected: 32 bytes box ID + 2 bytes proof length (3) + 3 bytes proof + 1 byte ext size (0)
	expectedLen := 32 + 1 + 3 + 1 // proof length is VLQ (1 byte for small values)
	if len(data) < expectedLen {
		t.Errorf("Expected at least %d bytes, got %d", expectedLen, len(data))
	}
}

// TestContextExtensionSerialization tests ContextExtension serialization
func TestContextExtensionSerialization(t *testing.T) {
	ext := ContextExtension{
		Values: map[byte][]byte{
			0x02: {0x04, 0x05}, // key 2
			0x01: {0x01, 0x02, 0x03}, // key 1
		},
	}

	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := ext.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	data := buf.Bytes()
	// Should be: size (1) + sorted key-value pairs
	if data[0] != 2 {
		t.Errorf("Expected size 2, got %d", data[0])
	}
	// Keys should be sorted: 0x01 comes before 0x02
	if data[1] != 0x01 {
		t.Errorf("Expected first key 0x01, got 0x%02x", data[1])
	}
}

// TestErgoBoxCandidateSerialization tests ErgoBoxCandidate serialization
func TestErgoBoxCandidateSerialization(t *testing.T) {
	tokenId := NewTokenId(make([]byte, 32))
	tokenId[0] = 0xAB

	// Valid ErgoTree (36 bytes)
	ergoTree := make([]byte, 36)
	ergoTree[0] = 0x00
	ergoTree[1] = 0x08
	ergoTree[2] = 0xCD
	ergoTree[3] = 0x02

	box := ErgoBoxCandidate{
		Value:          1000000000,
		ErgoTree:       ergoTree,
		CreationHeight: 500000,
		Tokens: map[TokenId]uint64{
			tokenId: 100,
		},
		AdditionalRegisters: map[int][]byte{
			4: {0x04, 0x01}, // R4 = Int(1)
		},
	}

	tokenIndex := map[TokenId]int{
		tokenId: 0,
	}

	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := box.Serialize(w, tokenIndex)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	// Just verify it doesn't error
	if len(buf.Bytes()) == 0 {
		t.Error("Serialized output should not be empty")
	}
}

// TestDataInputSerialization tests DataInput serialization
func TestDataInputSerialization(t *testing.T) {
	di := DataInput{
		BoxId: make([]byte, 32),
	}
	for i := range di.BoxId {
		di.BoxId[i] = byte(i)
	}

	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := di.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	if len(buf.Bytes()) != 32 {
		t.Errorf("Expected 32 bytes, got %d", len(buf.Bytes()))
	}
	if !bytes.Equal(buf.Bytes(), di.BoxId) {
		t.Error("Serialized bytes don't match original")
	}
}

// TestTransactionSerializationRoundtrip tests full transaction roundtrip
func TestTransactionSerializationRoundtrip(t *testing.T) {
	tokenId := NewTokenId(make([]byte, 32))
	tokenId[0] = 0xAB

	// Build a valid ErgoTree (36 bytes for P2PK)
	ergoTree := make([]byte, 36)
	ergoTree[0] = 0x00 // header
	ergoTree[1] = 0x08 // SigmaProp
	ergoTree[2] = 0xCD // ProveDlog
	ergoTree[3] = 0x02 // pubkey prefix

	tx := &ErgoTransaction{
		id: make([]byte, 32),
		Inputs: []Input{
			{
				ID: make([]byte, 32),
				SpendingProof: ProverResult{
					Proof:     []byte{0x01, 0x02},
					Extension: ContextExtension{Values: make(map[byte][]byte)},
				},
			},
		},
		DataInputs: []DataInput{
			{BoxId: make([]byte, 32)},
		},
		OutputCandidates: []ErgoBoxCandidate{
			{
				Value:               1000000,
				ErgoTree:            ergoTree,
				CreationHeight:      100000,
				Tokens:              map[TokenId]uint64{tokenId: 50},
				AdditionalRegisters: make(map[int][]byte),
			},
		},
	}

	// Serialize
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := tx.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	serialized := buf.Bytes()

	// Deserialize
	tx2, err := DeserializeErgoTransaction(tx.id, serialized)
	if err != nil {
		t.Fatalf("DeserializeErgoTransaction error: %v", err)
	}

	// Compare
	if len(tx2.Inputs) != len(tx.Inputs) {
		t.Errorf("Input count mismatch: %d vs %d", len(tx.Inputs), len(tx2.Inputs))
	}
	if len(tx2.DataInputs) != len(tx.DataInputs) {
		t.Errorf("DataInput count mismatch: %d vs %d", len(tx.DataInputs), len(tx2.DataInputs))
	}
	if len(tx2.OutputCandidates) != len(tx.OutputCandidates) {
		t.Errorf("Output count mismatch: %d vs %d", len(tx.OutputCandidates), len(tx2.OutputCandidates))
	}
}

// TestEmptyTransaction tests transaction with no inputs/outputs
func TestEmptyTransaction(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)

	// 0 inputs
	w.WriteUnsignedShort(0)
	// 0 data inputs
	w.WriteUnsignedShort(0)
	// 0 tokens
	w.WriteUnsignedInt(0)
	// 0 outputs
	w.WriteUnsignedShort(0)

	txData := buf.Bytes()

	tx, err := DeserializeErgoTransaction(nil, txData)
	if err != nil {
		t.Fatalf("DeserializeErgoTransaction error: %v", err)
	}

	if len(tx.Inputs) != 0 {
		t.Errorf("Expected 0 inputs, got %d", len(tx.Inputs))
	}
	if len(tx.OutputCandidates) != 0 {
		t.Errorf("Expected 0 outputs, got %d", len(tx.OutputCandidates))
	}
}

// TestTransactionWithMultipleInputs tests transaction with multiple inputs
func TestTransactionWithMultipleInputs(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)

	// 3 inputs
	w.WriteUnsignedShort(3)
	for i := 0; i < 3; i++ {
		boxId := make([]byte, 32)
		boxId[0] = byte(i)
		w.Write(boxId)
		w.WriteUnsignedShort(0) // empty proof
		w.WriteByte(0)          // empty context extension
	}

	// 0 data inputs
	w.WriteUnsignedShort(0)
	// 0 tokens
	w.WriteUnsignedInt(0)
	// 0 outputs
	w.WriteUnsignedShort(0)

	txData := buf.Bytes()

	tx, err := DeserializeErgoTransaction(nil, txData)
	if err != nil {
		t.Fatalf("DeserializeErgoTransaction error: %v", err)
	}

	if len(tx.Inputs) != 3 {
		t.Errorf("Expected 3 inputs, got %d", len(tx.Inputs))
	}

	// Verify each input's box ID
	for i, input := range tx.Inputs {
		if input.ID[0] != byte(i) {
			t.Errorf("Input %d box ID mismatch: expected first byte %d, got %d", i, i, input.ID[0])
		}
	}
}

// TestBuildDistinctTokenIDs tests building distinct token ID list
func TestBuildDistinctTokenIDs(t *testing.T) {
	token1 := NewTokenId(make([]byte, 32))
	token1[0] = 0x01
	token2 := NewTokenId(make([]byte, 32))
	token2[0] = 0x02

	tx := &ErgoTransaction{
		OutputCandidates: []ErgoBoxCandidate{
			{
				Tokens: map[TokenId]uint64{
					token1: 100,
					token2: 200,
				},
			},
			{
				Tokens: map[TokenId]uint64{
					token1: 50, // Same token as first output
				},
			},
		},
	}

	tokens := tx.buildDistinctTokenIDs()
	if len(tokens) != 2 {
		t.Errorf("Expected 2 distinct tokens, got %d", len(tokens))
	}
}

// TestSortBytes tests byte slice sorting
func TestSortBytes(t *testing.T) {
	b := []byte{3, 1, 2, 5, 4}
	sortBytes(b)

	expected := []byte{1, 2, 3, 4, 5}
	if !bytes.Equal(b, expected) {
		t.Errorf("Expected %v, got %v", expected, b)
	}
}

// TestSortInts tests int slice sorting
func TestSortInts(t *testing.T) {
	a := []int{3, 1, 2, 5, 4}
	sortInts(a)

	expected := []int{1, 2, 3, 4, 5}
	for i, v := range expected {
		if a[i] != v {
			t.Errorf("Expected %v, got %v", expected, a)
			break
		}
	}
}
