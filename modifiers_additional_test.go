package ergonnection

import (
	"bytes"
	"testing"
)

// TestHeaderTypeID tests Header.TypeID method
func TestHeaderTypeID(t *testing.T) {
	header := &Header{}
	if header.TypeID() != ModifierTypeHeader {
		t.Errorf("Header.TypeID() should be %d, got %d", ModifierTypeHeader, header.TypeID())
	}
}

// TestHeaderSerializeMethod tests Header.Serialize method directly
func TestHeaderSerializeMethod(t *testing.T) {
	// Create a header with all fields populated
	header := &Header{
		id:              make([]byte, 32),
		HeaderVersion:   2,
		ParentId:        make([]byte, 32),
		AdProofsRoot:    make([]byte, 32),
		StateRoot:       make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		Timestamp:       1609459200000,
		NBits:           0x00010203,
		Height:          500000,
		ExtensionHash:   make([]byte, 32),
		Votes:           make([]byte, 3),
		UnparsedBytes:   []byte{},
		PowSolution: &AutolykosSolution{
			MinerPubKey: make([]byte, 33),
			Nonce:       make([]byte, 8),
			Version:     2,
		},
	}

	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := header.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("Header should not serialize to empty")
	}
}

// TestHeaderSerializeV1 tests Header serialization for version 1
func TestHeaderSerializeV1(t *testing.T) {
	header := &Header{
		id:              make([]byte, 32),
		HeaderVersion:   1,
		ParentId:        make([]byte, 32),
		AdProofsRoot:    make([]byte, 32),
		StateRoot:       make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		Timestamp:       1609459200000,
		NBits:           0x00010203,
		Height:          500000,
		ExtensionHash:   make([]byte, 32),
		Votes:           make([]byte, 3),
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
	
	err := header.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("Header V1 should not serialize to empty")
	}
}

// TestHeaderSerializeWithUnparsedBytes tests Header with unparsed bytes
func TestHeaderSerializeWithUnparsedBytes(t *testing.T) {
	header := &Header{
		id:              make([]byte, 32),
		HeaderVersion:   3, // > INITIAL_VERSION
		ParentId:        make([]byte, 32),
		AdProofsRoot:    make([]byte, 32),
		StateRoot:       make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		Timestamp:       1609459200000,
		NBits:           0x00010203,
		Height:          500000,
		ExtensionHash:   make([]byte, 32),
		Votes:           make([]byte, 3),
		UnparsedBytes:   []byte{0xAA, 0xBB, 0xCC},
		PowSolution: &AutolykosSolution{
			MinerPubKey: make([]byte, 33),
			Nonce:       make([]byte, 8),
			Version:     3,
		},
	}

	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := header.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
}

// TestHeaderSerializeNilPowSolution tests Header with nil PowSolution
func TestHeaderSerializeNilPowSolution(t *testing.T) {
	header := &Header{
		id:              make([]byte, 32),
		HeaderVersion:   2,
		ParentId:        make([]byte, 32),
		AdProofsRoot:    make([]byte, 32),
		StateRoot:       make([]byte, 33),
		TransactionsRoot: make([]byte, 32),
		Timestamp:       1609459200000,
		NBits:           0x00010203,
		Height:          500000,
		ExtensionHash:   make([]byte, 32),
		Votes:           make([]byte, 3),
		UnparsedBytes:   []byte{},
		PowSolution:     nil,
	}

	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := header.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
}

// TestDeserializeHeaderV1 tests deserializing a version 1 header
func TestDeserializeHeaderV1(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	w.WriteByte(1) // Version 1
	w.Write(make([]byte, 32)) // parentId
	w.Write(make([]byte, 32)) // adProofsRoot
	w.Write(make([]byte, 32)) // transactionsRoot
	w.Write(make([]byte, 33)) // stateRoot
	w.WriteUnsignedLong(1609459200000) // timestamp
	w.Write(make([]byte, 32)) // extensionHash
	w.Write([]byte{0x00, 0x01, 0x02, 0x03}) // nBits
	w.WriteUnsignedInt(500000) // height
	w.Write(make([]byte, 3)) // votes
	// V1: no newFieldsLength
	// V1 PowSolution: minerPubKey(33) + oneTimePubKey(33) + nonce(8) + distanceLen(1) + distance
	w.Write(make([]byte, 33)) // minerPubKey
	w.Write(make([]byte, 33)) // oneTimePubKey
	w.Write(make([]byte, 8)) // nonce
	w.WriteByte(4) // distance length
	w.Write([]byte{1, 2, 3, 4}) // distance
	
	header, err := DeserializeHeader(nil, buf.Bytes())
	if err != nil {
		t.Fatalf("DeserializeHeader error: %v", err)
	}
	
	if header.HeaderVersion != 1 {
		t.Errorf("HeaderVersion should be 1, got %d", header.HeaderVersion)
	}
	if header.PowSolution == nil {
		t.Fatal("PowSolution should not be nil")
	}
	if len(header.PowSolution.OneTimePubKey) != 33 {
		t.Errorf("OneTimePubKey should be 33 bytes, got %d", len(header.PowSolution.OneTimePubKey))
	}
	if len(header.PowSolution.Distance) != 4 {
		t.Errorf("Distance should be 4 bytes, got %d", len(header.PowSolution.Distance))
	}
}

// TestDeserializeHeaderV3WithUnparsedBytes tests v3 header with unparsed bytes
func TestDeserializeHeaderV3WithUnparsedBytes(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	w.WriteByte(4) // Version 4 (> INTERPRETER_6_0_VERSION which is 3)
	w.Write(make([]byte, 32)) // parentId
	w.Write(make([]byte, 32)) // adProofsRoot
	w.Write(make([]byte, 32)) // transactionsRoot
	w.Write(make([]byte, 33)) // stateRoot
	w.WriteUnsignedLong(1609459200000) // timestamp
	w.Write(make([]byte, 32)) // extensionHash
	w.Write([]byte{0x00, 0x01, 0x02, 0x03}) // nBits
	w.WriteUnsignedInt(500000) // height
	w.Write(make([]byte, 3)) // votes
	w.WriteByte(3) // newFieldsLength = 3
	w.Write([]byte{0xAA, 0xBB, 0xCC}) // unparsed bytes
	// V2+ PowSolution
	w.Write(make([]byte, 33)) // minerPubKey
	w.Write(make([]byte, 8)) // nonce
	
	header, err := DeserializeHeader(nil, buf.Bytes())
	if err != nil {
		t.Fatalf("DeserializeHeader error: %v", err)
	}
	
	if header.HeaderVersion != 4 {
		t.Errorf("HeaderVersion should be 4, got %d", header.HeaderVersion)
	}
	if len(header.UnparsedBytes) != 3 {
		t.Errorf("UnparsedBytes should be 3 bytes, got %d", len(header.UnparsedBytes))
	}
}

// TestErgoTransactionTypeID tests ErgoTransaction.TypeID method
func TestErgoTransactionTypeID(t *testing.T) {
	tx := &ErgoTransaction{}
	if tx.TypeID() != ModifierTypeTransaction {
		t.Errorf("ErgoTransaction.TypeID() should be %d, got %d", ModifierTypeTransaction, tx.TypeID())
	}
}

// TestErgoTransactionSerializeWithRawData tests ErgoTransaction.Serialize with raw data
func TestErgoTransactionSerializeWithRawData(t *testing.T) {
	tx := &ErgoTransaction{
		id:      make([]byte, 32),
		RawData: []byte{1, 2, 3, 4, 5},
	}
	
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := tx.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if !bytes.Equal(buf.Bytes(), []byte{1, 2, 3, 4, 5}) {
		t.Error("ErgoTransaction should serialize to its RawData")
	}
}

// TestErgoTransactionSerializeWithoutRawData tests ErgoTransaction.Serialize without raw data
func TestErgoTransactionSerializeWithoutRawData(t *testing.T) {
	tx := &ErgoTransaction{
		id:               make([]byte, 32),
		RawData:          nil,
		Inputs:           []Input{},
		DataInputs:       []DataInput{},
		OutputCandidates: []ErgoBoxCandidate{},
	}

	var buf bytes.Buffer
	w := NewVLQWriter(&buf)

	err := tx.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}

	// Without RawData, should serialize the structure (minimal valid tx format)
	// Format: inputs(0) + dataInputs(0) + tokens(0) + outputs(0)
	if buf.Len() == 0 {
		t.Error("ErgoTransaction without RawData should serialize to minimal format, not empty")
	}
}

// TestErgoTransactionToBytesWithRawData tests ErgoTransaction.ToBytes with raw data
func TestErgoTransactionToBytesWithRawData(t *testing.T) {
	tx := &ErgoTransaction{
		id:      make([]byte, 32),
		RawData: []byte{1, 2, 3, 4, 5},
	}
	
	data, err := tx.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes error: %v", err)
	}
	
	if !bytes.Equal(data, []byte{1, 2, 3, 4, 5}) {
		t.Error("ErgoTransaction.ToBytes should return RawData")
	}
}

// TestErgoTransactionToBytesWithoutRawData tests ErgoTransaction.ToBytes without raw data
func TestErgoTransactionToBytesWithoutRawData(t *testing.T) {
	tx := &ErgoTransaction{
		id:               make([]byte, 32),
		RawData:          nil,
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
		t.Error("ErgoTransaction without RawData should return minimal format, not empty")
	}
}

// TestDeserializeModifierHeader tests deserializing Header modifier
func TestDeserializeModifierHeader(t *testing.T) {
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
	
	id := make([]byte, 32)
	modifier, err := DeserializeModifier(ModifierTypeHeader, id, buf.Bytes())
	if err != nil {
		t.Fatalf("DeserializeModifier error: %v", err)
	}
	
	header, ok := modifier.(*Header)
	if !ok {
		t.Fatalf("Expected *Header, got %T", modifier)
	}
	
	if header.Height != 500000 {
		t.Errorf("Height should be 500000, got %d", header.Height)
	}
}

// TestAutolykosSolutionSerializeV2 tests AutolykosSolution v2 serialization
func TestAutolykosSolutionSerializeV2(t *testing.T) {
	solution := &AutolykosSolution{
		MinerPubKey: make([]byte, 33),
		Nonce:       make([]byte, 8),
		Version:     2,
	}
	solution.MinerPubKey[0] = 0x02
	
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := solution.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	// V2: MinerPubKey (33) + Nonce (8) = 41 bytes
	if buf.Len() != 41 {
		t.Errorf("V2 solution should be 41 bytes, got %d", buf.Len())
	}
}

// TestInputStructure tests Input struct
func TestInputStructure(t *testing.T) {
	input := Input{
		ID: make([]byte, 32),
		SpendingProof: ProverResult{
			Proof: []byte{1, 2, 3},
			Extension: ContextExtension{
				Values: map[byte][]byte{
					0: {1, 2, 3},
				},
			},
		},
	}
	
	if len(input.ID) != 32 {
		t.Errorf("Input.ID should be 32 bytes, got %d", len(input.ID))
	}
	if len(input.SpendingProof.Proof) != 3 {
		t.Errorf("SpendingProof.Proof should be 3 bytes, got %d", len(input.SpendingProof.Proof))
	}
}

// TestDataInputStructure tests DataInput struct
func TestDataInputStructure(t *testing.T) {
	di := DataInput{BoxId: make([]byte, 32)}
	if len(di.BoxId) != 32 {
		t.Errorf("DataInput.BoxId should be 32 bytes, got %d", len(di.BoxId))
	}
}

// TestErgoBoxCandidateWithTokens tests ErgoBoxCandidate struct with tokens
func TestErgoBoxCandidateWithTokens(t *testing.T) {
	tokenId := NewTokenId(make([]byte, 32))
	
	candidate := ErgoBoxCandidate{
		Value:               1000000,
		ErgoTree:            []byte{0x00, 0x08, 0xcd},
		CreationHeight:      100000,
		Tokens:              map[TokenId]uint64{tokenId: 1000},
		AdditionalRegisters: map[int][]byte{4: {1, 2, 3}},
	}
	
	if candidate.Value != 1000000 {
		t.Errorf("Value should be 1000000, got %d", candidate.Value)
	}
	if candidate.Tokens[tokenId] != 1000 {
		t.Errorf("Token amount should be 1000, got %d", candidate.Tokens[tokenId])
	}
}
