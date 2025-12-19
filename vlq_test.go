// Package ergonnection provides an Ergo P2P protocol implementation in Go.
package ergonnection

import (
	"bytes"
	"io"
	"testing"
)

// TestZigZagIntEncoding tests ZigZag int encoding vectors
func TestZigZagIntEncoding(t *testing.T) {
	// ZigZag maps: 0->0, -1->1, 1->2, -2->3, 2->4, ...
	tests := []struct {
		input    int32
		expected uint32
	}{
		{0, 0},
		{-1, 1},
		{1, 2},
		{-2, 3},
		{2, 4},
	}
	for _, tt := range tests {
		got := EncodeZigZagInt(tt.input)
		if got != tt.expected {
			t.Errorf("EncodeZigZagInt(%d) = %d, want %d", tt.input, got, tt.expected)
		}
	}

	// Special cases for max/min int
	if EncodeZigZagInt(2147483647) != 4294967294 {
		t.Errorf("EncodeZigZagInt(MaxInt32) failed")
	}
	if EncodeZigZagInt(-2147483648) != 4294967295 {
		t.Errorf("EncodeZigZagInt(MinInt32) failed")
	}
}

// TestZigZagIntDecoding tests ZigZag int decoding vectors
func TestZigZagIntDecoding(t *testing.T) {
	tests := []struct {
		input    uint32
		expected int32
	}{
		{0, 0},
		{1, -1},
		{2, 1},
		{3, -2},
		{4, 2},
		{0xFFFFFFFE, 2147483647},  // MaxInt32
		{0xFFFFFFFF, -2147483648}, // MinInt32
	}
	for _, tt := range tests {
		got := DecodeZigZagInt(tt.input)
		if got != tt.expected {
			t.Errorf("DecodeZigZagInt(%d) = %d, want %d", tt.input, got, tt.expected)
		}
	}
}

// TestZigZagLongEncoding tests ZigZag long encoding vectors
func TestZigZagLongEncoding(t *testing.T) {
	tests := []struct {
		input    int64
		expected uint64
	}{
		{0, 0},
		{-1, 1},
		{1, 2},
		{-2, 3},
		{2, 4},
	}
	for _, tt := range tests {
		got := EncodeZigZagLong(tt.input)
		if got != tt.expected {
			t.Errorf("EncodeZigZagLong(%d) = %d, want %d", tt.input, got, tt.expected)
		}
	}
}

// TestZigZagLongDecoding tests ZigZag long decoding vectors
func TestZigZagLongDecoding(t *testing.T) {
	tests := []struct {
		input    uint64
		expected int64
	}{
		{0, 0},
		{1, -1},
		{2, 1},
		{3, -2},
		{4, 2},
	}
	for _, tt := range tests {
		got := DecodeZigZagLong(tt.input)
		if got != tt.expected {
			t.Errorf("DecodeZigZagLong(%d) = %d, want %d", tt.input, got, tt.expected)
		}
	}
}

// TestZigZagIntRoundtrip tests ZigZag int encoding/decoding roundtrip
func TestZigZagIntRoundtrip(t *testing.T) {
	testValues := []int32{0, 1, -1, 2, -2, 127, -128, 255, 256, -256,
		16383, -16384, 65535, -65536,
		2147483647, -2147483648}
	for _, val := range testValues {
		encoded := EncodeZigZagInt(val)
		decoded := DecodeZigZagInt(encoded)
		if decoded != val {
			t.Errorf("ZigZag int roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

// TestZigZagLongRoundtrip tests ZigZag long encoding/decoding roundtrip
func TestZigZagLongRoundtrip(t *testing.T) {
	testValues := []int64{0, 1, -1, 2, -2, 127, -128, 255, 256, -256,
		16383, -16384, 65535, -65536,
		2147483647, -2147483648,
		9223372036854775807, -9223372036854775808}
	for _, val := range testValues {
		encoded := EncodeZigZagLong(val)
		decoded := DecodeZigZagLong(encoded)
		if decoded != val {
			t.Errorf("ZigZag long roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

func writeUnsignedLong(value uint64) ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := w.WriteUnsignedLong(value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readUnsignedLong(data []byte) (uint64, error) {
	r := NewVLQReader(bytes.NewReader(data))
	return r.ReadUnsignedLong()
}

// TestUnsignedLongSingleByteValues tests values 0-127 encode as single byte
func TestUnsignedLongSingleByteValues(t *testing.T) {
	tests := []struct {
		value    uint64
		expected []byte
	}{
		{0, []byte{0x00}},
		{1, []byte{0x01}},
		{127, []byte{0x7F}},
	}
	for _, tt := range tests {
		got, err := writeUnsignedLong(tt.value)
		if err != nil {
			t.Errorf("writeUnsignedLong(%d) error: %v", tt.value, err)
			continue
		}
		if !bytes.Equal(got, tt.expected) {
			t.Errorf("writeUnsignedLong(%d) = %v, want %v", tt.value, got, tt.expected)
		}
	}
}

// TestUnsignedLongTwoByteValues tests values 128-16383
func TestUnsignedLongTwoByteValues(t *testing.T) {
	tests := []struct {
		value    uint64
		expected []byte
	}{
		{128, []byte{0x80, 0x01}},
		{255, []byte{0xFF, 0x01}},
		{256, []byte{0x80, 0x02}},
		{16383, []byte{0xFF, 0x7F}},
	}
	for _, tt := range tests {
		got, err := writeUnsignedLong(tt.value)
		if err != nil {
			t.Errorf("writeUnsignedLong(%d) error: %v", tt.value, err)
			continue
		}
		if !bytes.Equal(got, tt.expected) {
			t.Errorf("writeUnsignedLong(%d) = %v, want %v", tt.value, got, tt.expected)
		}
	}
}

// TestUnsignedLongThreeByteValues tests values 16384+
func TestUnsignedLongThreeByteValues(t *testing.T) {
	tests := []struct {
		value    uint64
		expected []byte
	}{
		{16384, []byte{0x80, 0x80, 0x01}},
		{65535, []byte{0xFF, 0xFF, 0x03}},
	}
	for _, tt := range tests {
		got, err := writeUnsignedLong(tt.value)
		if err != nil {
			t.Errorf("writeUnsignedLong(%d) error: %v", tt.value, err)
			continue
		}
		if !bytes.Equal(got, tt.expected) {
			t.Errorf("writeUnsignedLong(%d) = %v, want %v", tt.value, got, tt.expected)
		}
	}
}

// TestUnsignedLongBoundaryRoundtrips tests boundary value roundtrips
func TestUnsignedLongBoundaryRoundtrips(t *testing.T) {
	testValues := []uint64{
		0, 1, 2,
		127, 128, // 1-byte / 2-byte boundary
		255, 256,
		16383, 16384, // 2-byte / 3-byte boundary
		65535, 65536,
		(1 << 21) - 1, 1 << 21, // 3-byte / 4-byte boundary
		(1 << 28) - 1, 1 << 28, // 4-byte / 5-byte boundary
		2147483647,       // MaxInt32
		0xFFFFFFFF,       // Max unsigned int
		9223372036854775807, // MaxInt64
	}
	for _, val := range testValues {
		encoded, err := writeUnsignedLong(val)
		if err != nil {
			t.Errorf("writeUnsignedLong(%d) error: %v", val, err)
			continue
		}
		decoded, err := readUnsignedLong(encoded)
		if err != nil {
			t.Errorf("readUnsignedLong for %d error: %v", val, err)
			continue
		}
		if decoded != val {
			t.Errorf("Unsigned long roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

func writeInt(value int32) ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := w.WriteInt(value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readInt(data []byte) (int32, error) {
	r := NewVLQReader(bytes.NewReader(data))
	return r.ReadInt()
}

// TestSignedIntBoundaryRoundtrips tests signed int boundary values
func TestSignedIntBoundaryRoundtrips(t *testing.T) {
	testValues := []int32{
		0, 1, -1, 2, -2,
		127, -128,
		255, 256, -256,
		16383, 16384, -16384,
		65535, 65536, -65536,
		2147483647, -2147483648,
	}
	for _, val := range testValues {
		encoded, err := writeInt(val)
		if err != nil {
			t.Errorf("writeInt(%d) error: %v", val, err)
			continue
		}
		decoded, err := readInt(encoded)
		if err != nil {
			t.Errorf("readInt for %d error: %v", val, err)
			continue
		}
		if decoded != val {
			t.Errorf("Signed int roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

func writeLong(value int64) ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := w.WriteLong(value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readLong(data []byte) (int64, error) {
	r := NewVLQReader(bytes.NewReader(data))
	return r.ReadLong()
}

// TestSignedLongBoundaryRoundtrips tests signed long boundary values
func TestSignedLongBoundaryRoundtrips(t *testing.T) {
	testValues := []int64{
		0, 1, -1, 2, -2,
		127, -128,
		255, 256, -256,
		16383, 16384, -16384,
		65535, 65536, -65536,
		2147483647, -2147483648,
		9223372036854775807, -9223372036854775808,
	}
	for _, val := range testValues {
		encoded, err := writeLong(val)
		if err != nil {
			t.Errorf("writeLong(%d) error: %v", val, err)
			continue
		}
		decoded, err := readLong(encoded)
		if err != nil {
			t.Errorf("readLong for %d error: %v", val, err)
			continue
		}
		if decoded != val {
			t.Errorf("Signed long roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

func writeUnsignedShort(value int) ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := w.WriteUnsignedShort(value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readUnsignedShort(data []byte) (int, error) {
	r := NewVLQReader(bytes.NewReader(data))
	return r.ReadUnsignedShort()
}

// TestUnsignedShortValidRangeRoundtrips tests valid unsigned short range
func TestUnsignedShortValidRangeRoundtrips(t *testing.T) {
	testValues := []int{0, 1, 127, 128, 255, 256, 16383, 16384, 65535}
	for _, val := range testValues {
		encoded, err := writeUnsignedShort(val)
		if err != nil {
			t.Errorf("writeUnsignedShort(%d) error: %v", val, err)
			continue
		}
		decoded, err := readUnsignedShort(encoded)
		if err != nil {
			t.Errorf("readUnsignedShort for %d error: %v", val, err)
			continue
		}
		if decoded != val {
			t.Errorf("Unsigned short roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

// TestUnsignedShortWriteRejectsNegative tests that negative values are rejected
func TestUnsignedShortWriteRejectsNegative(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := w.WriteUnsignedShort(-1)
	if err == nil {
		t.Error("WriteUnsignedShort(-1) should return error")
	}
}

// TestUnsignedShortWriteRejectsOverflow tests that values > 65535 are rejected
func TestUnsignedShortWriteRejectsOverflow(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	err := w.WriteUnsignedShort(65536)
	if err == nil {
		t.Error("WriteUnsignedShort(65536) should return error")
	}
}

// TestUnsignedShortReadRejectsOutOfRange tests reading out-of-range values
func TestUnsignedShortReadRejectsOutOfRange(t *testing.T) {
	// Write a value larger than 65535 using writeUnsignedLong
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	_ = w.WriteUnsignedLong(65536)
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	_, err := r.ReadUnsignedShort()
	if err == nil {
		t.Error("ReadUnsignedShort should reject value > 65535")
	}
}

func writeUnsignedInt(value uint32) ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := w.WriteUnsignedInt(value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readUnsignedInt(data []byte) (uint32, error) {
	r := NewVLQReader(bytes.NewReader(data))
	return r.ReadUnsignedInt()
}

// TestUnsignedIntValidRangeRoundtrips tests valid unsigned int range
func TestUnsignedIntValidRangeRoundtrips(t *testing.T) {
	testValues := []uint32{0, 1, 127, 128, 255, 256,
		16383, 16384, 65535, 65536,
		2147483647, 0xFFFFFFFF}
	for _, val := range testValues {
		encoded, err := writeUnsignedInt(val)
		if err != nil {
			t.Errorf("writeUnsignedInt(%d) error: %v", val, err)
			continue
		}
		decoded, err := readUnsignedInt(encoded)
		if err != nil {
			t.Errorf("readUnsignedInt for %d error: %v", val, err)
			continue
		}
		if decoded != val {
			t.Errorf("Unsigned int roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

// TestUnsignedIntReadRejectsOutOfRange tests reading out-of-range values
func TestUnsignedIntReadRejectsOutOfRange(t *testing.T) {
	// Write a value larger than 0xFFFFFFFF using writeUnsignedLong
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	_ = w.WriteUnsignedLong(0x100000000)
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	_, err := r.ReadUnsignedInt()
	if err == nil {
		t.Error("ReadUnsignedInt should reject value > 0xFFFFFFFF")
	}
}

func writeShort(value int16) ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := w.WriteShort(value); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func readShort(data []byte) (int16, error) {
	r := NewVLQReader(bytes.NewReader(data))
	return r.ReadShort()
}

// TestSignedShortBoundaryRoundtrips tests signed short boundary values
func TestSignedShortBoundaryRoundtrips(t *testing.T) {
	testValues := []int16{0, 1, -1, 127, -128, 255, 256, -256,
		32767, -32768}
	for _, val := range testValues {
		encoded, err := writeShort(val)
		if err != nil {
			t.Errorf("writeShort(%d) error: %v", val, err)
			continue
		}
		decoded, err := readShort(encoded)
		if err != nil {
			t.Errorf("readShort for %d error: %v", val, err)
			continue
		}
		if decoded != val {
			t.Errorf("Signed short roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

// TestReadUnsignedLongEmptyStreamThrowsEOF tests EOF on empty stream
func TestReadUnsignedLongEmptyStreamThrowsEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadUnsignedLong()
	if err == nil {
		t.Error("ReadUnsignedLong on empty stream should throw error")
	}
	if err != io.EOF {
		t.Errorf("Expected io.EOF, got %v", err)
	}
}

// TestReadUnsignedLongTruncatedThrowsException tests truncated multi-byte value
func TestReadUnsignedLongTruncatedThrowsException(t *testing.T) {
	// First byte has continuation bit set (0x80) but no second byte
	r := NewVLQReader(bytes.NewReader([]byte{0x80}))
	_, err := r.ReadUnsignedLong()
	if err == nil {
		t.Error("ReadUnsignedLong on truncated stream should throw error")
	}
}

// TestReadByteEmptyStreamThrowsEOF tests EOF on empty stream
func TestReadByteEmptyStreamThrowsEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadByte()
	if err == nil {
		t.Error("ReadByte on empty stream should throw error")
	}
}

// TestReadUnsignedByteEmptyStreamThrowsEOF tests EOF on empty stream
func TestReadUnsignedByteEmptyStreamThrowsEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadUnsignedByte()
	if err == nil {
		t.Error("ReadUnsignedByte on empty stream should throw error")
	}
}

// TestReadBooleanEmptyStreamThrowsEOF tests EOF on empty stream
func TestReadBooleanEmptyStreamThrowsEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadBoolean()
	if err == nil {
		t.Error("ReadBoolean on empty stream should throw error")
	}
}

// TestReadFullyTruncatedThrowsEOF tests reading from truncated stream
func TestReadFullyTruncatedThrowsEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{1, 2}))
	buffer := make([]byte, 5)
	err := r.ReadFully(buffer)
	if err == nil {
		t.Error("ReadFully on truncated stream should throw error")
	}
}

// TestReadNFullyTruncatedThrowsEOF tests reading N bytes from truncated stream
func TestReadNFullyTruncatedThrowsEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{1, 2}))
	_, err := r.ReadNFully(5)
	if err == nil {
		t.Error("ReadNFully on truncated stream should throw error")
	}
}

// TestOverlongVarintThrows tests that more than 10 bytes throws exception
func TestOverlongVarintThrows(t *testing.T) {
	// A varint that never terminates (all continuation bits set)
	tooManyBytes := []byte{
		0x80, 0x80, 0x80, 0x80, 0x80,
		0x80, 0x80, 0x80, 0x80, 0x80,
		0x01, // This would be the 11th byte
	}
	r := NewVLQReader(bytes.NewReader(tooManyBytes))
	_, err := r.ReadUnsignedLong()
	if err == nil {
		t.Error("Reading overlong varint should throw error")
	}
}

// TestExactlyTenBytesValid tests that exactly 10 bytes is valid for max long
func TestExactlyTenBytesValid(t *testing.T) {
	// Write Long.MAX_VALUE which should require up to 9-10 bytes
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	_ = w.WriteUnsignedLong(uint64(9223372036854775807))
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	val, err := r.ReadUnsignedLong()
	if err != nil {
		t.Errorf("Reading MaxInt64 should succeed: %v", err)
	}
	if val != 9223372036854775807 {
		t.Errorf("Expected MaxInt64, got %d", val)
	}
}

// TestReadFullyExact tests reading exact bytes
func TestReadFullyExact(t *testing.T) {
	data := []byte{1, 2, 3, 4, 5}
	r := NewVLQReader(bytes.NewReader(data))
	buffer := make([]byte, 5)
	err := r.ReadFully(buffer)
	if err != nil {
		t.Errorf("ReadFully error: %v", err)
	}
	if !bytes.Equal(buffer, data) {
		t.Errorf("ReadFully got %v, want %v", buffer, data)
	}
}

// TestReadNFullyReturnsCorrect tests ReadNFully returns correct bytes
func TestReadNFullyReturnsCorrect(t *testing.T) {
	data := []byte{1, 2, 3, 4, 5}
	r := NewVLQReader(bytes.NewReader(data))
	result, err := r.ReadNFully(3)
	if err != nil {
		t.Errorf("ReadNFully error: %v", err)
	}
	expected := []byte{1, 2, 3}
	if !bytes.Equal(result, expected) {
		t.Errorf("ReadNFully got %v, want %v", result, expected)
	}
}

// TestBooleanRoundtrip tests boolean read/write roundtrip
func TestBooleanRoundtrip(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	_ = w.WriteBoolean(true)
	_ = w.WriteBoolean(false)
	_ = w.WriteBoolean(true)
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	
	b1, err := r.ReadBoolean()
	if err != nil || !b1 {
		t.Error("First boolean should be true")
	}
	b2, err := r.ReadBoolean()
	if err != nil || b2 {
		t.Error("Second boolean should be false")
	}
	b3, err := r.ReadBoolean()
	if err != nil || !b3 {
		t.Error("Third boolean should be true")
	}
}

// TestBooleanEncoding tests that true encodes as 1, false as 0
func TestBooleanEncoding(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	_ = w.WriteBoolean(true)
	_ = w.WriteBoolean(false)
	
	data := buf.Bytes()
	if len(data) != 2 {
		t.Errorf("Expected 2 bytes, got %d", len(data))
	}
	if data[0] != 1 {
		t.Errorf("true should encode as 1, got %d", data[0])
	}
	if data[1] != 0 {
		t.Errorf("false should encode as 0, got %d", data[1])
	}
}

// TestDeterministicEncoding tests that same value produces identical bytes
func TestDeterministicEncoding(t *testing.T) {
	testValues := []uint64{0, 127, 128, 255, 16383, 16384, 65535, 2147483647, 9223372036854775807}
	for _, val := range testValues {
		bytes1, _ := writeUnsignedLong(val)
		bytes2, _ := writeUnsignedLong(val)
		if !bytes.Equal(bytes1, bytes2) {
			t.Errorf("Encoding should be deterministic for %d", val)
		}
	}
}

// TestCanonicalEncoding verifies canonical VLQ encoding (no leading zeros)
func TestCanonicalEncoding(t *testing.T) {
	testCases := []struct {
		value         uint64
		expectedBytes int
	}{
		{0, 1},
		{1, 1},
		{127, 1},
		{128, 2},
		{255, 2},
		{256, 2},
		{16383, 2},
		{16384, 3},
		{65535, 3},
		{65536, 3},
		{2147483647, 5},
	}
	for _, tc := range testCases {
		encoded, _ := writeUnsignedLong(tc.value)
		if len(encoded) != tc.expectedBytes {
			t.Errorf("Value %d should encode in %d bytes, got %d", tc.value, tc.expectedBytes, len(encoded))
		}
	}
}

