package ergonnection

import (
	"encoding/hex"
	"errors"
	"fmt"

	ergo "github.com/sigmaspace-io/ergo-lib-go"
)

// ErgoTree parsing errors
var (
	ErrEmptyErgoTree     = errors.New("empty ErgoTree data")
	ErrInvalidErgoTree   = errors.New("invalid ErgoTree data")
	ErrErgoTreeTooShort  = errors.New("ErgoTree data too short")
	ErrInvalidSigmaType  = errors.New("invalid sigma type code")
	ErrUnsupportedType   = errors.New("unsupported sigma type")
)

// ErgoTree header flags (from sigma-state specification)
const (
	// ConstantSegregationFlag indicates constants are segregated in the tree
	ConstantSegregationFlag = 0x10
	// SizeFlag indicates the tree has a size prefix
	SizeFlag = 0x08
)

// ParseErgoTreeFromBytes parses an ErgoTree from the beginning of a byte slice
// and returns the tree bytes and number of bytes consumed.
// This uses ergo-lib-go for validation when possible.
func ParseErgoTreeFromBytes(data []byte) (treeBytes []byte, consumed int, err error) {
	if len(data) == 0 {
		return nil, 0, ErrEmptyErgoTree
	}

	// Read the header byte
	header := data[0]
	pos := 1

	// Check if size flag is set (tree has length prefix)
	if header&SizeFlag != 0 {
		// Read the size as VLQ
		size, bytesRead, err := readVLQUInt(data[pos:])
		if err != nil {
			return nil, 0, fmt.Errorf("reading ErgoTree size: %w", err)
		}
		pos += bytesRead
		totalLen := pos + int(size)
		if totalLen > len(data) {
			return nil, 0, ErrErgoTreeTooShort
		}
		treeBytes = data[:totalLen]
		return treeBytes, totalLen, nil
	}

	// No size prefix - need to parse the self-delimiting structure
	// Check if constants are segregated
	if header&ConstantSegregationFlag != 0 {
		// Read constant count
		constCount, bytesRead, err := readVLQUInt(data[pos:])
		if err != nil {
			return nil, 0, fmt.Errorf("reading constant count: %w", err)
		}
		pos += bytesRead

		// Skip each constant (self-delimiting sigma values)
		for i := uint32(0); i < constCount; i++ {
			constLen, err := sigmaValueLength(data[pos:])
			if err != nil {
				return nil, 0, fmt.Errorf("reading constant %d: %w", i, err)
			}
			pos += constLen
		}
	}

	// Read the root expression (self-delimiting)
	exprLen, err := sigmaExpressionLength(data[pos:])
	if err != nil {
		return nil, 0, fmt.Errorf("reading root expression: %w", err)
	}
	pos += exprLen

	treeBytes = data[:pos]

	// Validate with ergo-lib-go if possible
	hexStr := hex.EncodeToString(treeBytes)
	_, err = ergo.NewTree(hexStr)
	if err != nil {
		return nil, 0, fmt.Errorf("validating ErgoTree: %w", err)
	}

	return treeBytes, pos, nil
}

// ParseSigmaValueFromBytes parses a sigma-serialized value from bytes
// and returns the raw bytes and number of bytes consumed.
func ParseSigmaValueFromBytes(data []byte) (valueBytes []byte, consumed int, err error) {
	if len(data) == 0 {
		return nil, 0, errors.New("empty sigma value data")
	}

	consumed, err = sigmaValueLength(data)
	if err != nil {
		return nil, 0, err
	}

	return data[:consumed], consumed, nil
}

// ValidateErgoTree validates that the given bytes represent a valid ErgoTree
func ValidateErgoTree(data []byte) error {
	hexStr := hex.EncodeToString(data)
	_, err := ergo.NewTree(hexStr)
	return err
}

// ErgoTreeToAddress converts ErgoTree bytes to an Ergo address string
// networkPrefix should be ergo.MainnetPrefix or ergo.TestnetPrefix
func ErgoTreeToAddress(data []byte, mainnet bool) (string, error) {
	hexStr := hex.EncodeToString(data)
	tree, err := ergo.NewTree(hexStr)
	if err != nil {
		return "", fmt.Errorf("parsing ErgoTree: %w", err)
	}
	addr, err := tree.Address()
	if err != nil {
		return "", fmt.Errorf("converting to address: %w", err)
	}
	prefix := ergo.MainnetPrefix
	if !mainnet {
		prefix = ergo.TestnetPrefix
	}
	return addr.Base58(prefix), nil
}

// readVLQUInt reads a VLQ-encoded unsigned integer from bytes
// Returns the value, number of bytes consumed, and any error
func readVLQUInt(data []byte) (uint32, int, error) {
	if len(data) == 0 {
		return 0, 0, errors.New("empty data for VLQ")
	}

	var result uint32
	var shift uint
	pos := 0

	for {
		if pos >= len(data) {
			return 0, 0, errors.New("incomplete VLQ")
		}
		b := data[pos]
		pos++

		result |= uint32(b&0x7F) << shift
		if b&0x80 == 0 {
			break
		}
		shift += 7
		if shift >= 35 {
			return 0, 0, errors.New("VLQ overflow")
		}
	}

	return result, pos, nil
}

// sigmaValueLength calculates the length of a sigma-serialized value
// This handles the common sigma types used in Ergo
func sigmaValueLength(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, errors.New("empty sigma value")
	}

	typeCode := data[0]
	pos := 1

	switch {
	case typeCode == 0: // Unit
		return pos, nil
	case typeCode == 1: // Boolean
		if len(data) < pos+1 {
			return 0, errors.New("boolean value too short")
		}
		return pos + 1, nil
	case typeCode == 2: // Byte
		if len(data) < pos+1 {
			return 0, errors.New("byte value too short")
		}
		return pos + 1, nil
	case typeCode == 3: // Short (ZigZag + VLQ)
		length, err := vlqEncodedIntLength(data[pos:])
		if err != nil {
			return 0, err
		}
		return pos + length, nil
	case typeCode == 4: // Int (ZigZag + VLQ)
		length, err := vlqEncodedIntLength(data[pos:])
		if err != nil {
			return 0, err
		}
		return pos + length, nil
	case typeCode == 5: // Long (ZigZag + VLQ)
		length, err := vlqEncodedLongLength(data[pos:])
		if err != nil {
			return 0, err
		}
		return pos + length, nil
	case typeCode == 6: // BigInt
		// Length-prefixed big integer
		size, sizeLen, err := readVLQUInt(data[pos:])
		if err != nil {
			return 0, err
		}
		return pos + sizeLen + int(size), nil
	case typeCode == 7: // GroupElement (33 bytes compressed point)
		if len(data) < pos+33 {
			return 0, errors.New("group element too short")
		}
		return pos + 33, nil
	case typeCode == 8: // SigmaProp
		// Recursive - contains another sigma value or proposition
		innerLen, err := sigmaPropositionLength(data[pos:])
		if err != nil {
			return 0, err
		}
		return pos + innerLen, nil
	case typeCode >= 0x0C && typeCode <= 0x0F: // Collection types
		return sigmaCollectionLength(typeCode, data[pos:])
	case typeCode >= 0x60 && typeCode <= 0x6F: // Tuple types
		return sigmaTupleLength(typeCode, data[pos:])
	case typeCode == 0x63: // Coll[Byte] embedded
		// Length-prefixed byte array
		size, sizeLen, err := readVLQUInt(data[pos:])
		if err != nil {
			return 0, err
		}
		return pos + sizeLen + int(size), nil
	default:
		// For unknown types, try to read as length-prefixed
		// This is a fallback that may not work for all types
		return 0, fmt.Errorf("%w: 0x%02x", ErrUnsupportedType, typeCode)
	}
}

// vlqEncodedIntLength returns the number of bytes for a VLQ-encoded integer
func vlqEncodedIntLength(data []byte) (int, error) {
	pos := 0
	for {
		if pos >= len(data) {
			return 0, errors.New("incomplete VLQ int")
		}
		if data[pos]&0x80 == 0 {
			return pos + 1, nil
		}
		pos++
		if pos >= 5 {
			return 0, errors.New("VLQ int too long")
		}
	}
}

// vlqEncodedLongLength returns the number of bytes for a VLQ-encoded long
func vlqEncodedLongLength(data []byte) (int, error) {
	pos := 0
	for {
		if pos >= len(data) {
			return 0, errors.New("incomplete VLQ long")
		}
		if data[pos]&0x80 == 0 {
			return pos + 1, nil
		}
		pos++
		if pos >= 10 {
			return 0, errors.New("VLQ long too long")
		}
	}
}

// sigmaPropositionLength calculates length of a sigma proposition
func sigmaPropositionLength(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, errors.New("empty proposition")
	}

	opCode := data[0]
	pos := 1

	switch opCode {
	case 0xCD: // ProveDlog (public key)
		if len(data) < pos+33 {
			return 0, errors.New("ProveDlog too short")
		}
		return pos + 33, nil
	case 0xCE: // ProveDHTuple (4 group elements)
		if len(data) < pos+132 {
			return 0, errors.New("ProveDHTuple too short")
		}
		return pos + 132, nil
	case 0x98, 0x97: // AND, OR connectives
		// Number of children + children propositions
		count, countLen, err := readVLQUInt(data[pos:])
		if err != nil {
			return 0, err
		}
		pos += countLen
		for i := uint32(0); i < count; i++ {
			childLen, err := sigmaPropositionLength(data[pos:])
			if err != nil {
				return 0, err
			}
			pos += childLen
		}
		return pos, nil
	case 0x96: // THRESHOLD
		// k value + children
		_, kLen, err := readVLQUInt(data[pos:])
		if err != nil {
			return 0, err
		}
		pos += kLen
		count, countLen, err := readVLQUInt(data[pos:])
		if err != nil {
			return 0, err
		}
		pos += countLen
		for i := uint32(0); i < count; i++ {
			childLen, err := sigmaPropositionLength(data[pos:])
			if err != nil {
				return 0, err
			}
			pos += childLen
		}
		return pos, nil
	default:
		return 0, fmt.Errorf("unknown proposition opcode: 0x%02x", opCode)
	}
}

// sigmaCollectionLength calculates length of a sigma collection
func sigmaCollectionLength(typeCode byte, data []byte) (int, error) {
	// Read element count
	count, countLen, err := readVLQUInt(data)
	if err != nil {
		return 0, err
	}
	pos := countLen

	// Element type is encoded in typeCode
	elemType := typeCode & 0x0F

	// Read each element
	for i := uint32(0); i < count; i++ {
		var elemLen int
		switch elemType {
		case 0x01: // Boolean
			elemLen = 1
		case 0x02: // Byte
			elemLen = 1
		default:
			// For complex element types, recursively parse
			l, err := sigmaValueLength(data[pos:])
			if err != nil {
				return 0, err
			}
			elemLen = l
		}
		if len(data) < pos+elemLen {
			return 0, errors.New("collection element too short")
		}
		pos += elemLen
	}

	return 1 + pos, nil // +1 for type code
}

// sigmaTupleLength calculates length of a sigma tuple
func sigmaTupleLength(typeCode byte, data []byte) (int, error) {
	// Number of elements is encoded in type code
	numElems := int((typeCode & 0x0F) + 1)
	pos := 0

	for i := 0; i < numElems; i++ {
		elemLen, err := sigmaValueLength(data[pos:])
		if err != nil {
			return 0, err
		}
		pos += elemLen
	}

	return 1 + pos, nil // +1 for type code
}

// sigmaExpressionLength calculates length of a sigma expression (ErgoTree root)
func sigmaExpressionLength(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, errors.New("empty expression")
	}

	// Expression is a sigma value in most cases
	// For ErgoTree root, it's typically a SigmaProp or constant reference
	return sigmaValueLength(data)
}
