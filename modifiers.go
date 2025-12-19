package ergonnection

import (
	"bytes"
	"fmt"

	"golang.org/x/crypto/blake2b"
)

// Header version constants
const (
	HeaderInitialVersion        = 1
	HeaderHardeningVersion      = 2
	HeaderInterpreter50Version  = 3
	HeaderInterpreter60Version  = 3
)

// Header represents a block header modifier
type Header struct {
	id              []byte
	HeaderVersion   byte
	ParentId        []byte
	AdProofsRoot    []byte
	StateRoot       []byte
	TransactionsRoot []byte
	Timestamp       uint64
	NBits           uint32
	Height          int
	ExtensionHash   []byte
	Votes           []byte
	UnparsedBytes   []byte
	PowSolution     *AutolykosSolution
	RawData         []byte // Original bytes for re-serialization
}

func (h *Header) TypeID() int { return ModifierTypeHeader }
func (h *Header) ID() []byte  { return h.id }

func (h *Header) Serialize(w *VLQWriter) error {
	if err := w.WriteByte(h.HeaderVersion); err != nil {
		return err
	}
	if err := w.Write(h.ParentId); err != nil {
		return err
	}
	if err := w.Write(h.AdProofsRoot); err != nil {
		return err
	}
	if err := w.Write(h.TransactionsRoot); err != nil {
		return err
	}
	if err := w.Write(h.StateRoot); err != nil {
		return err
	}
	if err := w.WriteUnsignedLong(h.Timestamp); err != nil {
		return err
	}
	if err := w.Write(h.ExtensionHash); err != nil {
		return err
	}
	// nBits as 4 bytes big-endian
	nBitsBytes := []byte{
		byte((h.NBits >> 24) & 0xFF),
		byte((h.NBits >> 16) & 0xFF),
		byte((h.NBits >> 8) & 0xFF),
		byte(h.NBits & 0xFF),
	}
	if err := w.Write(nBitsBytes); err != nil {
		return err
	}
	if err := w.WriteUnsignedInt(uint32(h.Height)); err != nil {
		return err
	}
	if err := w.Write(h.Votes); err != nil {
		return err
	}
	if h.HeaderVersion > HeaderInitialVersion {
		if err := w.WriteByte(byte(len(h.UnparsedBytes))); err != nil {
			return err
		}
		if err := w.Write(h.UnparsedBytes); err != nil {
			return err
		}
	}
	if h.PowSolution != nil {
		if err := h.PowSolution.Serialize(w); err != nil {
			return err
		}
	}
	return nil
}

func (h *Header) ToBytes() ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := h.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DeserializeHeader deserializes a header from id and data bytes
func DeserializeHeader(id []byte, data []byte) (*Header, error) {
	if id == nil {
		hash := blake2b.Sum256(data)
		id = hash[:]
	}

	r := NewVLQReader(bytes.NewReader(data))

	version, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	parentId, err := r.ReadNFully(32)
	if err != nil {
		return nil, err
	}
	adProofsRoot, err := r.ReadNFully(32)
	if err != nil {
		return nil, err
	}
	transactionsRoot, err := r.ReadNFully(32)
	if err != nil {
		return nil, err
	}
	stateRoot, err := r.ReadNFully(33)
	if err != nil {
		return nil, err
	}
	timestamp, err := r.ReadUnsignedLong()
	if err != nil {
		return nil, err
	}
	extensionHash, err := r.ReadNFully(32)
	if err != nil {
		return nil, err
	}
	nBitsBytes, err := r.ReadNFully(4)
	if err != nil {
		return nil, err
	}
	nBits := (uint32(nBitsBytes[0]) << 24) | (uint32(nBitsBytes[1]) << 16) |
		(uint32(nBitsBytes[2]) << 8) | uint32(nBitsBytes[3])

	heightVal, err := r.ReadUnsignedInt()
	if err != nil {
		return nil, err
	}
	height := int(heightVal)

	votes, err := r.ReadNFully(3)
	if err != nil {
		return nil, err
	}

	var unparsedBytes []byte
	if int8(version) > HeaderInitialVersion {
		newFieldsLength, err := r.ReadUnsignedByte()
		if err != nil {
			return nil, err
		}
		if newFieldsLength > 0 && int8(version) > HeaderInterpreter60Version {
			unparsedBytes, err = r.ReadNFully(newFieldsLength)
			if err != nil {
				return nil, err
			}
		} else {
			unparsedBytes = []byte{}
		}
	} else {
		unparsedBytes = []byte{}
	}

	powSolution, err := DeserializeAutolykosSolution(r, int8(version))
	if err != nil {
		return nil, err
	}

	return &Header{
		id:              id,
		HeaderVersion:   byte(version),
		ParentId:        parentId,
		AdProofsRoot:    adProofsRoot,
		StateRoot:       stateRoot,
		TransactionsRoot: transactionsRoot,
		Timestamp:       timestamp,
		NBits:           nBits,
		Height:          height,
		ExtensionHash:   extensionHash,
		Votes:           votes,
		UnparsedBytes:   unparsedBytes,
		PowSolution:     powSolution,
		RawData:         data,
	}, nil
}

// AutolykosSolution represents the proof-of-work solution
type AutolykosSolution struct {
	MinerPubKey   []byte // 33 bytes compressed public key
	OneTimePubKey []byte // 33 bytes compressed public key (v1 only)
	Nonce         []byte // 8 bytes
	Distance      []byte // Variable length big integer (v1 only)
	Version       int8   // Header version for serialization
}

func (a *AutolykosSolution) Serialize(w *VLQWriter) error {
	if err := w.Write(a.MinerPubKey); err != nil {
		return err
	}
	if a.Version == 1 {
		// V1: includes oneTimePubKey and distance
		if err := w.Write(a.OneTimePubKey); err != nil {
			return err
		}
		if err := w.Write(a.Nonce); err != nil {
			return err
		}
		if err := w.WriteByte(byte(len(a.Distance))); err != nil {
			return err
		}
		return w.Write(a.Distance)
	}
	// V2+: only minerPubKey and nonce
	return w.Write(a.Nonce)
}

// DeserializeAutolykosSolution deserializes an Autolykos solution
func DeserializeAutolykosSolution(r *VLQReader, version int8) (*AutolykosSolution, error) {
	minerPubKey, err := r.ReadNFully(33)
	if err != nil {
		return nil, err
	}

	if version == 1 {
		oneTimePubKey, err := r.ReadNFully(33)
		if err != nil {
			return nil, err
		}
		nonce, err := r.ReadNFully(8)
		if err != nil {
			return nil, err
		}
		distanceLen, err := r.ReadUnsignedByte()
		if err != nil {
			return nil, err
		}
		distance, err := r.ReadNFully(distanceLen)
		if err != nil {
			return nil, err
		}
		return &AutolykosSolution{
			MinerPubKey:   minerPubKey,
			OneTimePubKey: oneTimePubKey,
			Nonce:         nonce,
			Distance:      distance,
			Version:       version,
		}, nil
	}

	// Version 2+: only minerPubKey and nonce
	nonce, err := r.ReadNFully(8)
	if err != nil {
		return nil, err
	}

	// For v2+, oneTimePubKey and distance are not serialized
	return &AutolykosSolution{
		MinerPubKey:   minerPubKey,
		OneTimePubKey: nil,
		Nonce:         nonce,
		Distance:      nil,
		Version:       version,
	}, nil
}

// ErgoTransaction represents an Ergo transaction modifier
type ErgoTransaction struct {
	id               []byte
	Inputs           []Input
	DataInputs       []DataInput
	OutputCandidates []ErgoBoxCandidate
	Size             *int
	RawData          []byte
}

func (t *ErgoTransaction) TypeID() int { return ModifierTypeTransaction }
func (t *ErgoTransaction) ID() []byte  { return t.id }

func (t *ErgoTransaction) Serialize(w *VLQWriter) error {
	// If we have raw data and no parsed content, use raw data
	if t.RawData != nil && len(t.Inputs) == 0 && len(t.OutputCandidates) == 0 {
		return w.Write(t.RawData)
	}

	// Serialize inputs
	if err := w.WriteUnsignedShort(len(t.Inputs)); err != nil {
		return fmt.Errorf("writing input count: %w", err)
	}
	for i, input := range t.Inputs {
		if err := input.Serialize(w); err != nil {
			return fmt.Errorf("serializing input %d: %w", i, err)
		}
	}

	// Serialize data inputs
	if err := w.WriteUnsignedShort(len(t.DataInputs)); err != nil {
		return fmt.Errorf("writing data input count: %w", err)
	}
	for i, dataInput := range t.DataInputs {
		if err := dataInput.Serialize(w); err != nil {
			return fmt.Errorf("serializing data input %d: %w", i, err)
		}
	}

	// Build distinct token ID list from all outputs
	distinctTokens := t.buildDistinctTokenIDs()
	tokenIndex := make(map[TokenId]int)
	for i, token := range distinctTokens {
		tokenIndex[token] = i
	}

	// Serialize distinct token IDs
	if err := w.WriteUnsignedInt(uint32(len(distinctTokens))); err != nil {
		return fmt.Errorf("writing token count: %w", err)
	}
	for _, token := range distinctTokens {
		if err := w.Write(token.Bytes()); err != nil {
			return fmt.Errorf("writing token ID: %w", err)
		}
	}

	// Serialize output candidates
	if err := w.WriteUnsignedShort(len(t.OutputCandidates)); err != nil {
		return fmt.Errorf("writing output count: %w", err)
	}
	for i, output := range t.OutputCandidates {
		if err := output.Serialize(w, tokenIndex); err != nil {
			return fmt.Errorf("serializing output %d: %w", i, err)
		}
	}

	return nil
}

// buildDistinctTokenIDs collects all unique token IDs from outputs
func (t *ErgoTransaction) buildDistinctTokenIDs() []TokenId {
	seen := make(map[TokenId]bool)
	var tokens []TokenId
	for _, output := range t.OutputCandidates {
		for tokenId := range output.Tokens {
			if !seen[tokenId] {
				seen[tokenId] = true
				tokens = append(tokens, tokenId)
			}
		}
	}
	return tokens
}

func (t *ErgoTransaction) ToBytes() ([]byte, error) {
	if t.RawData != nil {
		return t.RawData, nil
	}
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := t.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DeserializeErgoTransaction deserializes a transaction from id and data bytes
func DeserializeErgoTransaction(id []byte, data []byte) (*ErgoTransaction, error) {
	r := NewVLQReader(bytes.NewReader(data))

	// Parse inputs
	inputs, err := parseInputs(r)
	if err != nil {
		return nil, fmt.Errorf("parsing inputs: %w", err)
	}

	// Parse data inputs
	dataInputs, err := parseDataInputs(r)
	if err != nil {
		return nil, fmt.Errorf("parsing data inputs: %w", err)
	}

	// Parse distinct token IDs
	tokenIDs, err := parseDistinctTokenIDs(r)
	if err != nil {
		return nil, fmt.Errorf("parsing token IDs: %w", err)
	}

	// Parse output candidates
	outputs, err := parseOutputCandidates(r, tokenIDs)
	if err != nil {
		return nil, fmt.Errorf("parsing outputs: %w", err)
	}

	return &ErgoTransaction{
		id:               id,
		Inputs:           inputs,
		DataInputs:       dataInputs,
		OutputCandidates: outputs,
		RawData:          data,
	}, nil
}

// Input represents a transaction input
type Input struct {
	ID            []byte // 32 bytes box ID
	SpendingProof ProverResult
}

// Serialize writes the input to the writer
func (i *Input) Serialize(w *VLQWriter) error {
	// Write box ID (32 bytes)
	if err := w.Write(i.ID); err != nil {
		return fmt.Errorf("writing box ID: %w", err)
	}

	// Write spending proof
	if err := i.SpendingProof.Serialize(w); err != nil {
		return fmt.Errorf("writing spending proof: %w", err)
	}

	return nil
}

// ProverResult represents a spending proof
type ProverResult struct {
	Proof     []byte
	Extension ContextExtension
}

// Serialize writes the prover result to the writer
func (p *ProverResult) Serialize(w *VLQWriter) error {
	// Write proof length and bytes
	if err := w.WriteUnsignedShort(len(p.Proof)); err != nil {
		return fmt.Errorf("writing proof length: %w", err)
	}
	if err := w.Write(p.Proof); err != nil {
		return fmt.Errorf("writing proof bytes: %w", err)
	}

	// Write context extension
	if err := p.Extension.Serialize(w); err != nil {
		return fmt.Errorf("writing context extension: %w", err)
	}

	return nil
}

// ContextExtension represents context extension for prover results
type ContextExtension struct {
	Values map[byte][]byte // Key-sorted map for deterministic serialization
}

// Serialize writes the context extension to the writer
func (c *ContextExtension) Serialize(w *VLQWriter) error {
	// Write size
	if err := w.WriteByte(byte(len(c.Values))); err != nil {
		return fmt.Errorf("writing extension size: %w", err)
	}

	// Sort keys for deterministic output
	keys := make([]byte, 0, len(c.Values))
	for k := range c.Values {
		keys = append(keys, k)
	}
	sortBytes(keys)

	// Write key-value pairs
	for _, key := range keys {
		if err := w.WriteByte(key); err != nil {
			return fmt.Errorf("writing extension key: %w", err)
		}
		if err := w.Write(c.Values[key]); err != nil {
			return fmt.Errorf("writing extension value: %w", err)
		}
	}

	return nil
}

// sortBytes sorts a byte slice in ascending order
func sortBytes(b []byte) {
	for i := 0; i < len(b)-1; i++ {
		for j := i + 1; j < len(b); j++ {
			if b[i] > b[j] {
				b[i], b[j] = b[j], b[i]
			}
		}
	}
}

// DataInput represents a data input (non-spent box reference)
type DataInput struct {
	BoxId []byte // 32 bytes
}

// Serialize writes the data input to the writer
func (d *DataInput) Serialize(w *VLQWriter) error {
	return w.Write(d.BoxId)
}

// TokenId represents a token ID (32 bytes) as a fixed-size array for map key use
type TokenId [32]byte

// NewTokenId creates a TokenId from a byte slice
func NewTokenId(data []byte) TokenId {
	var id TokenId
	copy(id[:], data)
	return id
}

// Bytes returns the token ID as a byte slice
func (t TokenId) Bytes() []byte {
	return t[:]
}

// ErgoBoxCandidate represents a transaction output candidate
type ErgoBoxCandidate struct {
	Value               uint64
	ErgoTree            []byte
	CreationHeight      int
	Tokens              map[TokenId]uint64
	AdditionalRegisters map[int][]byte
}

// Serialize writes the ErgoBoxCandidate to the writer
// tokenIndex maps token IDs to their index in the distinct tokens list
func (b *ErgoBoxCandidate) Serialize(w *VLQWriter, tokenIndex map[TokenId]int) error {
	// Write value (nanoErgs)
	if err := w.WriteUnsignedLong(b.Value); err != nil {
		return fmt.Errorf("writing value: %w", err)
	}

	// Write ErgoTree bytes directly (already serialized)
	if err := w.Write(b.ErgoTree); err != nil {
		return fmt.Errorf("writing ErgoTree: %w", err)
	}

	// Write creation height
	if err := w.WriteUnsignedInt(uint32(b.CreationHeight)); err != nil {
		return fmt.Errorf("writing creation height: %w", err)
	}

	// Write tokens
	if err := w.WriteByte(byte(len(b.Tokens))); err != nil {
		return fmt.Errorf("writing token count: %w", err)
	}
	for tokenId, amount := range b.Tokens {
		index, ok := tokenIndex[tokenId]
		if !ok {
			return fmt.Errorf("token ID not found in index")
		}
		if err := w.WriteUnsignedInt(uint32(index)); err != nil {
			return fmt.Errorf("writing token index: %w", err)
		}
		if err := w.WriteUnsignedLong(amount); err != nil {
			return fmt.Errorf("writing token amount: %w", err)
		}
	}

	// Write additional registers (R4-R9)
	if err := w.WriteByte(byte(len(b.AdditionalRegisters))); err != nil {
		return fmt.Errorf("writing register count: %w", err)
	}
	// Sort register keys for deterministic output
	regKeys := make([]int, 0, len(b.AdditionalRegisters))
	for k := range b.AdditionalRegisters {
		regKeys = append(regKeys, k)
	}
	sortInts(regKeys)
	for _, key := range regKeys {
		// Write register value bytes directly (already sigma-serialized)
		if err := w.Write(b.AdditionalRegisters[key]); err != nil {
			return fmt.Errorf("writing register %d: %w", key, err)
		}
	}

	return nil
}

// sortInts sorts an int slice in ascending order
func sortInts(a []int) {
	for i := 0; i < len(a)-1; i++ {
		for j := i + 1; j < len(a); j++ {
			if a[i] > a[j] {
				a[i], a[j] = a[j], a[i]
			}
		}
	}
}

// parseInputs parses transaction inputs from the reader
func parseInputs(r *VLQReader) ([]Input, error) {
	count, err := r.ReadUnsignedShort()
	if err != nil {
		return nil, fmt.Errorf("reading input count: %w", err)
	}

	inputs := make([]Input, 0, count)
	for i := 0; i < count; i++ {
		input, err := parseInput(r)
		if err != nil {
			return nil, fmt.Errorf("parsing input %d: %w", i, err)
		}
		inputs = append(inputs, input)
	}

	return inputs, nil
}

// parseInput parses a single transaction input
func parseInput(r *VLQReader) (Input, error) {
	// Read box ID (32 bytes)
	boxId, err := r.ReadNFully(32)
	if err != nil {
		return Input{}, fmt.Errorf("reading box ID: %w", err)
	}

	// Read spending proof
	proof, err := parseProverResult(r)
	if err != nil {
		return Input{}, fmt.Errorf("parsing spending proof: %w", err)
	}

	return Input{
		ID:            boxId,
		SpendingProof: proof,
	}, nil
}

// parseProverResult parses a spending proof
func parseProverResult(r *VLQReader) (ProverResult, error) {
	// Read proof length
	proofLen, err := r.ReadUnsignedShort()
	if err != nil {
		return ProverResult{}, fmt.Errorf("reading proof length: %w", err)
	}

	// Read proof bytes
	proof, err := r.ReadNFully(proofLen)
	if err != nil {
		return ProverResult{}, fmt.Errorf("reading proof bytes: %w", err)
	}

	// Parse context extension
	ext, err := parseContextExtension(r)
	if err != nil {
		return ProverResult{}, fmt.Errorf("parsing context extension: %w", err)
	}

	return ProverResult{
		Proof:     proof,
		Extension: ext,
	}, nil
}

// parseContextExtension parses a context extension
func parseContextExtension(r *VLQReader) (ContextExtension, error) {
	// Read size (number of entries)
	size, err := r.ReadByte()
	if err != nil {
		return ContextExtension{}, fmt.Errorf("reading extension size: %w", err)
	}
	if size < 0 {
		return ContextExtension{}, fmt.Errorf("invalid extension size: %d", size)
	}

	values := make(map[byte][]byte)
	for i := int8(0); i < size; i++ {
		// Read key
		key, err := r.ReadByte()
		if err != nil {
			return ContextExtension{}, fmt.Errorf("reading extension key: %w", err)
		}

		// Read sigma value (self-delimiting)
		valueBytes, _, err := parseSigmaValueFromReader(r)
		if err != nil {
			return ContextExtension{}, fmt.Errorf("reading extension value: %w", err)
		}

		values[byte(key)] = valueBytes
	}

	return ContextExtension{Values: values}, nil
}

// parseDataInputs parses data inputs from the reader
func parseDataInputs(r *VLQReader) ([]DataInput, error) {
	count, err := r.ReadUnsignedShort()
	if err != nil {
		return nil, fmt.Errorf("reading data input count: %w", err)
	}

	dataInputs := make([]DataInput, 0, count)
	for i := 0; i < count; i++ {
		boxId, err := r.ReadNFully(32)
		if err != nil {
			return nil, fmt.Errorf("reading data input %d box ID: %w", i, err)
		}
		dataInputs = append(dataInputs, DataInput{BoxId: boxId})
	}

	return dataInputs, nil
}

// parseDistinctTokenIDs parses the list of distinct token IDs
func parseDistinctTokenIDs(r *VLQReader) ([]TokenId, error) {
	count, err := r.ReadUnsignedInt()
	if err != nil {
		return nil, fmt.Errorf("reading token count: %w", err)
	}

	tokens := make([]TokenId, 0, count)
	for i := uint32(0); i < count; i++ {
		tokenBytes, err := r.ReadNFully(32)
		if err != nil {
			return nil, fmt.Errorf("reading token ID %d: %w", i, err)
		}
		tokens = append(tokens, NewTokenId(tokenBytes))
	}

	return tokens, nil
}

// parseOutputCandidates parses transaction outputs
func parseOutputCandidates(r *VLQReader, distinctTokens []TokenId) ([]ErgoBoxCandidate, error) {
	count, err := r.ReadUnsignedShort()
	if err != nil {
		return nil, fmt.Errorf("reading output count: %w", err)
	}

	outputs := make([]ErgoBoxCandidate, 0, count)
	for i := 0; i < count; i++ {
		output, err := parseErgoBoxCandidate(r, distinctTokens)
		if err != nil {
			return nil, fmt.Errorf("parsing output %d: %w", i, err)
		}
		outputs = append(outputs, output)
	}

	return outputs, nil
}

// parseErgoBoxCandidate parses a single output candidate
func parseErgoBoxCandidate(r *VLQReader, distinctTokens []TokenId) (ErgoBoxCandidate, error) {
	// Read value (nanoErgs)
	value, err := r.ReadUnsignedLong()
	if err != nil {
		return ErgoBoxCandidate{}, fmt.Errorf("reading value: %w", err)
	}

	// Read ErgoTree (self-delimiting)
	ergoTree, _, err := parseErgoTreeFromReader(r)
	if err != nil {
		return ErgoBoxCandidate{}, fmt.Errorf("reading ErgoTree: %w", err)
	}

	// Read creation height
	creationHeight, err := r.ReadUnsignedInt()
	if err != nil {
		return ErgoBoxCandidate{}, fmt.Errorf("reading creation height: %w", err)
	}

	// Read tokens
	tokenCount, err := r.ReadUnsignedByte()
	if err != nil {
		return ErgoBoxCandidate{}, fmt.Errorf("reading token count: %w", err)
	}

	tokens := make(map[TokenId]uint64)
	for i := 0; i < tokenCount; i++ {
		// Token index into distinctTokens
		tokenIndex, err := r.ReadUnsignedInt()
		if err != nil {
			return ErgoBoxCandidate{}, fmt.Errorf("reading token index: %w", err)
		}
		if int(tokenIndex) >= len(distinctTokens) {
			return ErgoBoxCandidate{}, fmt.Errorf("token index %d out of range (max %d)", tokenIndex, len(distinctTokens)-1)
		}

		// Token amount
		amount, err := r.ReadUnsignedLong()
		if err != nil {
			return ErgoBoxCandidate{}, fmt.Errorf("reading token amount: %w", err)
		}

		tokens[distinctTokens[tokenIndex]] = amount
	}

	// Read additional registers (R4-R9)
	registerCount, err := r.ReadUnsignedByte()
	if err != nil {
		return ErgoBoxCandidate{}, fmt.Errorf("reading register count: %w", err)
	}

	registers := make(map[int][]byte)
	for i := 0; i < registerCount; i++ {
		// Register value (sigma serialized)
		valueBytes, _, err := parseSigmaValueFromReader(r)
		if err != nil {
			return ErgoBoxCandidate{}, fmt.Errorf("reading register %d: %w", i, err)
		}
		// Registers are R4-R9, so index + 4
		registers[i+4] = valueBytes
	}

	return ErgoBoxCandidate{
		Value:               value,
		ErgoTree:            ergoTree,
		CreationHeight:      int(creationHeight),
		Tokens:              tokens,
		AdditionalRegisters: registers,
	}, nil
}

// parseErgoTreeFromReader reads an ErgoTree from the VLQReader
// Returns the raw bytes and the number of bytes consumed
func parseErgoTreeFromReader(r *VLQReader) ([]byte, int, error) {
	// Get remaining bytes from reader to parse ErgoTree
	// This is a workaround since VLQReader doesn't expose its buffer
	// We'll read the entire remaining data and parse from it

	// First, check if there's any data
	headerByte, err := r.ReadByte()
	if err != nil {
		return nil, 0, fmt.Errorf("reading ErgoTree header: %w", err)
	}

	// Reconstruct the data starting with the header
	var buf bytes.Buffer
	buf.WriteByte(byte(headerByte))

	header := byte(headerByte)
	consumed := 1

	// Check if size flag is set
	if header&SizeFlag != 0 {
		// Read size as VLQ
		size, err := r.ReadUnsignedInt()
		if err != nil {
			return nil, 0, fmt.Errorf("reading ErgoTree size: %w", err)
		}

		// Write size as VLQ to buffer
		sizeBytes := encodeVLQUInt(size)
		buf.Write(sizeBytes)
		consumed += len(sizeBytes)

		// Read the tree body
		body, err := r.ReadNFully(int(size))
		if err != nil {
			return nil, 0, fmt.Errorf("reading ErgoTree body: %w", err)
		}
		buf.Write(body)
		consumed += int(size)

		return buf.Bytes(), consumed, nil
	}

	// No size prefix - need to parse self-delimiting structure
	// Check if constants are segregated
	if header&ConstantSegregationFlag != 0 {
		// Read constant count
		constCount, err := r.ReadUnsignedInt()
		if err != nil {
			return nil, 0, fmt.Errorf("reading constant count: %w", err)
		}
		countBytes := encodeVLQUInt(constCount)
		buf.Write(countBytes)
		consumed += len(countBytes)

		// Read each constant (self-delimiting sigma values)
		for i := uint32(0); i < constCount; i++ {
			constBytes, constLen, err := parseSigmaValueFromReader(r)
			if err != nil {
				return nil, 0, fmt.Errorf("reading constant %d: %w", i, err)
			}
			buf.Write(constBytes)
			consumed += constLen
		}
	}

	// Read the root expression (self-delimiting)
	exprBytes, exprLen, err := parseSigmaValueFromReader(r)
	if err != nil {
		return nil, 0, fmt.Errorf("reading root expression: %w", err)
	}
	buf.Write(exprBytes)
	consumed += exprLen

	return buf.Bytes(), consumed, nil
}

// parseSigmaValueFromReader reads a sigma-serialized value from the VLQReader
// Returns the raw bytes and the number of bytes consumed
func parseSigmaValueFromReader(r *VLQReader) ([]byte, int, error) {
	// Read type code
	typeCode, err := r.ReadUnsignedByte()
	if err != nil {
		return nil, 0, fmt.Errorf("reading sigma type code: %w", err)
	}

	var buf bytes.Buffer
	buf.WriteByte(byte(typeCode))
	consumed := 1

	// Parse based on type code
	switch {
	case typeCode == 0: // Unit
		// No value bytes
		return buf.Bytes(), consumed, nil

	case typeCode == 1: // Boolean
		b, err := r.ReadUnsignedByte()
		if err != nil {
			return nil, 0, err
		}
		buf.WriteByte(byte(b))
		return buf.Bytes(), consumed + 1, nil

	case typeCode == 2: // Byte
		b, err := r.ReadByte()
		if err != nil {
			return nil, 0, err
		}
		buf.WriteByte(byte(b))
		return buf.Bytes(), consumed + 1, nil

	case typeCode == 3, typeCode == 4: // Short, Int (ZigZag + VLQ)
		valueBytes, valueLen, err := readVLQIntBytesFromReader(r)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(valueBytes)
		return buf.Bytes(), consumed + valueLen, nil

	case typeCode == 5: // Long (ZigZag + VLQ)
		valueBytes, valueLen, err := readVLQLongBytesFromReader(r)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(valueBytes)
		return buf.Bytes(), consumed + valueLen, nil

	case typeCode == 6: // BigInt (length-prefixed)
		size, err := r.ReadUnsignedInt()
		if err != nil {
			return nil, 0, err
		}
		sizeBytes := encodeVLQUInt(size)
		buf.Write(sizeBytes)
		consumed += len(sizeBytes)

		data, err := r.ReadNFully(int(size))
		if err != nil {
			return nil, 0, err
		}
		buf.Write(data)
		return buf.Bytes(), consumed + int(size), nil

	case typeCode == 7: // GroupElement (33 bytes compressed)
		data, err := r.ReadNFully(33)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(data)
		return buf.Bytes(), consumed + 33, nil

	case typeCode == 8: // SigmaProp
		propBytes, propLen, err := parseSigmaPropositionFromReader(r)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(propBytes)
		return buf.Bytes(), consumed + propLen, nil

	case typeCode == 0x63: // Coll[Byte] embedded type
		// Length-prefixed byte array
		size, err := r.ReadUnsignedInt()
		if err != nil {
			return nil, 0, err
		}
		sizeBytes := encodeVLQUInt(size)
		buf.Write(sizeBytes)
		consumed += len(sizeBytes)

		data, err := r.ReadNFully(int(size))
		if err != nil {
			return nil, 0, err
		}
		buf.Write(data)
		return buf.Bytes(), consumed + int(size), nil

	case typeCode >= 0x0C && typeCode <= 0x0F: // Collection types
		collBytes, collLen, err := parseSigmaCollectionFromReader(r, byte(typeCode))
		if err != nil {
			return nil, 0, err
		}
		buf.Write(collBytes)
		return buf.Bytes(), consumed + collLen, nil

	case typeCode >= 0x60 && typeCode <= 0x6F: // Tuple types
		tupleBytes, tupleLen, err := parseSigmaTupleFromReader(r, byte(typeCode))
		if err != nil {
			return nil, 0, err
		}
		buf.Write(tupleBytes)
		return buf.Bytes(), consumed + tupleLen, nil

	// Embedded collection types: 0x1X for Coll[primitiveType]
	case typeCode >= 0x10 && typeCode <= 0x1F:
		collBytes, collLen, err := parseSigmaEmbeddedCollectionFromReader(r, byte(typeCode))
		if err != nil {
			return nil, 0, err
		}
		buf.Write(collBytes)
		return buf.Bytes(), consumed + collLen, nil

	// Embedded collection types: 0x2X, 0x3X for nested collections and other types
	case typeCode >= 0x20 && typeCode <= 0x3F:
		collBytes, collLen, err := parseSigmaNestedCollectionFromReader(r, byte(typeCode))
		if err != nil {
			return nil, 0, err
		}
		buf.Write(collBytes)
		return buf.Bytes(), consumed + collLen, nil

	default:
		return nil, 0, fmt.Errorf("unsupported sigma type: 0x%02x", typeCode)
	}
}

// readVLQIntBytesFromReader reads VLQ-encoded int bytes
func readVLQIntBytesFromReader(r *VLQReader) ([]byte, int, error) {
	var buf bytes.Buffer
	for {
		b, err := r.ReadUnsignedByte()
		if err != nil {
			return nil, 0, err
		}
		buf.WriteByte(byte(b))
		if b&0x80 == 0 {
			break
		}
		if buf.Len() >= 5 {
			return nil, 0, fmt.Errorf("VLQ int too long")
		}
	}
	return buf.Bytes(), buf.Len(), nil
}

// readVLQLongBytesFromReader reads VLQ-encoded long bytes
func readVLQLongBytesFromReader(r *VLQReader) ([]byte, int, error) {
	var buf bytes.Buffer
	for {
		b, err := r.ReadUnsignedByte()
		if err != nil {
			return nil, 0, err
		}
		buf.WriteByte(byte(b))
		if b&0x80 == 0 {
			break
		}
		if buf.Len() >= 10 {
			return nil, 0, fmt.Errorf("VLQ long too long")
		}
	}
	return buf.Bytes(), buf.Len(), nil
}

// parseSigmaPropositionFromReader reads a sigma proposition
func parseSigmaPropositionFromReader(r *VLQReader) ([]byte, int, error) {
	opCode, err := r.ReadUnsignedByte()
	if err != nil {
		return nil, 0, err
	}

	var buf bytes.Buffer
	buf.WriteByte(byte(opCode))
	consumed := 1

	switch opCode {
	case 0xCD: // ProveDlog (public key - 33 bytes)
		data, err := r.ReadNFully(33)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(data)
		return buf.Bytes(), consumed + 33, nil

	case 0xCE: // ProveDHTuple (4 group elements - 132 bytes)
		data, err := r.ReadNFully(132)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(data)
		return buf.Bytes(), consumed + 132, nil

	case 0x98, 0x97: // AND, OR connectives
		countBytes, countLen, err := readVLQIntBytesFromReader(r)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(countBytes)
		consumed += countLen

		// Decode count to know how many children
		count := decodeVLQUInt(countBytes)
		for i := uint32(0); i < count; i++ {
			childBytes, childLen, err := parseSigmaPropositionFromReader(r)
			if err != nil {
				return nil, 0, err
			}
			buf.Write(childBytes)
			consumed += childLen
		}
		return buf.Bytes(), consumed, nil

	case 0x96: // THRESHOLD
		// k value
		kBytes, kLen, err := readVLQIntBytesFromReader(r)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(kBytes)
		consumed += kLen

		// children count
		countBytes, countLen, err := readVLQIntBytesFromReader(r)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(countBytes)
		consumed += countLen

		count := decodeVLQUInt(countBytes)
		for i := uint32(0); i < count; i++ {
			childBytes, childLen, err := parseSigmaPropositionFromReader(r)
			if err != nil {
				return nil, 0, err
			}
			buf.Write(childBytes)
			consumed += childLen
		}
		return buf.Bytes(), consumed, nil

	default:
		return nil, 0, fmt.Errorf("unknown proposition opcode: 0x%02x", opCode)
	}
}

// parseSigmaCollectionFromReader reads a sigma collection
func parseSigmaCollectionFromReader(r *VLQReader, typeCode byte) ([]byte, int, error) {
	var buf bytes.Buffer
	consumed := 0

	// Read element count
	countBytes, countLen, err := readVLQIntBytesFromReader(r)
	if err != nil {
		return nil, 0, err
	}
	buf.Write(countBytes)
	consumed += countLen

	count := decodeVLQUInt(countBytes)
	elemType := typeCode & 0x0F

	for i := uint32(0); i < count; i++ {
		var elemLen int
		var elemBytes []byte

		switch elemType {
		case 0x01: // Boolean
			b, err := r.ReadUnsignedByte()
			if err != nil {
				return nil, 0, err
			}
			elemBytes = []byte{byte(b)}
			elemLen = 1
		case 0x02: // Byte
			b, err := r.ReadByte()
			if err != nil {
				return nil, 0, err
			}
			elemBytes = []byte{byte(b)}
			elemLen = 1
		default:
			// Complex element type - recursively parse
			elemBytes, elemLen, err = parseSigmaValueFromReader(r)
			if err != nil {
				return nil, 0, err
			}
		}
		buf.Write(elemBytes)
		consumed += elemLen
	}

	return buf.Bytes(), consumed, nil
}

// parseSigmaTupleFromReader reads a sigma tuple
func parseSigmaTupleFromReader(r *VLQReader, typeCode byte) ([]byte, int, error) {
	var buf bytes.Buffer
	consumed := 0

	numElems := int((typeCode & 0x0F) + 1)

	for i := 0; i < numElems; i++ {
		elemBytes, elemLen, err := parseSigmaValueFromReader(r)
		if err != nil {
			return nil, 0, err
		}
		buf.Write(elemBytes)
		consumed += elemLen
	}

	return buf.Bytes(), consumed, nil
}

// parseSigmaEmbeddedCollectionFromReader reads an embedded collection type (0x1X)
// These are Coll[primitiveType] where the element type is encoded in lower nibble
func parseSigmaEmbeddedCollectionFromReader(r *VLQReader, typeCode byte) ([]byte, int, error) {
	var buf bytes.Buffer
	consumed := 0

	// Read element count
	countBytes, countLen, err := readVLQIntBytesFromReader(r)
	if err != nil {
		return nil, 0, err
	}
	buf.Write(countBytes)
	consumed += countLen

	count := decodeVLQUInt(countBytes)
	elemType := typeCode & 0x0F

	// Parse elements based on element type
	for i := uint32(0); i < count; i++ {
		var elemLen int
		var elemBytes []byte

		switch elemType {
		case 1: // Boolean
			b, err := r.ReadUnsignedByte()
			if err != nil {
				return nil, 0, err
			}
			elemBytes = []byte{byte(b)}
			elemLen = 1
		case 2: // Byte
			b, err := r.ReadByte()
			if err != nil {
				return nil, 0, err
			}
			elemBytes = []byte{byte(b)}
			elemLen = 1
		case 3, 4: // Short, Int
			elemBytes, elemLen, err = readVLQIntBytesFromReader(r)
			if err != nil {
				return nil, 0, err
			}
		case 5: // Long
			elemBytes, elemLen, err = readVLQLongBytesFromReader(r)
			if err != nil {
				return nil, 0, err
			}
		case 7: // GroupElement (33 bytes)
			data, err := r.ReadNFully(33)
			if err != nil {
				return nil, 0, err
			}
			elemBytes = data
			elemLen = 33
		default:
			// For unknown element types, try recursive parsing
			elemBytes, elemLen, err = parseSigmaValueFromReader(r)
			if err != nil {
				return nil, 0, fmt.Errorf("parsing embedded collection element type 0x%x: %w", elemType, err)
			}
		}
		buf.Write(elemBytes)
		consumed += elemLen
	}

	return buf.Bytes(), consumed, nil
}

// parseSigmaNestedCollectionFromReader handles nested collection types (0x2X, 0x3X range)
// These include Coll[Coll[T]], Option[T], and other nested types
func parseSigmaNestedCollectionFromReader(r *VLQReader, typeCode byte) ([]byte, int, error) {
	var buf bytes.Buffer
	consumed := 0

	// For these complex types, read as collection with nested element parsing
	// The exact encoding depends on the specific type:
	// - 0x2X: Coll[Coll[primitiveType]]
	// - 0x3X: Coll[Option[T]] or similar

	// Read element count
	countBytes, countLen, err := readVLQIntBytesFromReader(r)
	if err != nil {
		return nil, 0, err
	}
	buf.Write(countBytes)
	consumed += countLen

	count := decodeVLQUInt(countBytes)

	// Parse each element - for nested types, elements are sigma values
	for i := uint32(0); i < count; i++ {
		elemBytes, elemLen, err := parseSigmaValueFromReader(r)
		if err != nil {
			return nil, 0, fmt.Errorf("parsing nested collection element %d: %w", i, err)
		}
		buf.Write(elemBytes)
		consumed += elemLen
	}

	return buf.Bytes(), consumed, nil
}

// encodeVLQUInt encodes a uint32 as VLQ bytes
func encodeVLQUInt(value uint32) []byte {
	var buf bytes.Buffer
	for {
		b := byte(value & 0x7F)
		value >>= 7
		if value != 0 {
			b |= 0x80
		}
		buf.WriteByte(b)
		if value == 0 {
			break
		}
	}
	return buf.Bytes()
}

// decodeVLQUInt decodes VLQ bytes to uint32
func decodeVLQUInt(data []byte) uint32 {
	var result uint32
	var shift uint
	for _, b := range data {
		result |= uint32(b&0x7F) << shift
		if b&0x80 == 0 {
			break
		}
		shift += 7
	}
	return result
}

