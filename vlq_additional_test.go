package ergonnection

import (
	"bytes"
	"io"
	"testing"
)

// TestReadByteEOF tests ReadByte with EOF
func TestReadByteEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadByte()
	if err == nil {
		t.Error("ReadByte should return error on empty reader")
	}
}

// TestReadUnsignedByteEOF tests ReadUnsignedByte with EOF
func TestReadUnsignedByteEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadUnsignedByte()
	if err == nil {
		t.Error("ReadUnsignedByte should return error on empty reader")
	}
}

// TestReadBooleanEOF tests ReadBoolean with EOF
func TestReadBooleanEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadBoolean()
	if err == nil {
		t.Error("ReadBoolean should return error on empty reader")
	}
}

// TestReadBooleanTrue tests ReadBoolean with true value
func TestReadBooleanTrue(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{1}))
	val, err := r.ReadBoolean()
	if err != nil {
		t.Fatalf("ReadBoolean error: %v", err)
	}
	if !val {
		t.Error("ReadBoolean should return true for 1")
	}
}

// TestReadBooleanFalse tests ReadBoolean with false value
func TestReadBooleanFalse(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{0}))
	val, err := r.ReadBoolean()
	if err != nil {
		t.Fatalf("ReadBoolean error: %v", err)
	}
	if val {
		t.Error("ReadBoolean should return false for 0")
	}
}

// TestReadBooleanNonZero tests ReadBoolean with non-zero value
func TestReadBooleanNonZero(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{42}))
	val, err := r.ReadBoolean()
	if err != nil {
		t.Fatalf("ReadBoolean error: %v", err)
	}
	if !val {
		t.Error("ReadBoolean should return true for non-zero")
	}
}

// TestReadFullyError tests ReadFully with insufficient data
func TestReadFullyError(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{1, 2, 3}))
	buf := make([]byte, 10)
	err := r.ReadFully(buf)
	if err == nil {
		t.Error("ReadFully should return error when not enough data")
	}
}

// TestReadNFullyError tests ReadNFully with insufficient data
func TestReadNFullyError(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{1, 2, 3}))
	_, err := r.ReadNFully(10)
	if err == nil {
		t.Error("ReadNFully should return error when not enough data")
	}
}

// TestReadUnsignedLongEOF tests ReadUnsignedLong with EOF
func TestReadUnsignedLongEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadUnsignedLong()
	if err == nil {
		t.Error("ReadUnsignedLong should return error on empty reader")
	}
}

// TestReadUnsignedLongOverlong tests ReadUnsignedLong with overlong varint
func TestReadUnsignedLongOverlong(t *testing.T) {
	// Create a varint that's too long (more than 10 bytes with continuation bits)
	data := make([]byte, 11)
	for i := 0; i < 10; i++ {
		data[i] = 0x80 // continuation bit set
	}
	data[10] = 0x01 // final byte
	
	r := NewVLQReader(bytes.NewReader(data))
	_, err := r.ReadUnsignedLong()
	if err != ErrOverlongVarint {
		t.Errorf("Expected ErrOverlongVarint, got %v", err)
	}
}

// TestReadShortEOF tests ReadShort with EOF
func TestReadShortEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadShort()
	if err == nil {
		t.Error("ReadShort should return error on empty reader")
	}
}

// TestReadUnsignedShortOutOfRange tests ReadUnsignedShort with value > 0xFFFF
func TestReadUnsignedShortOutOfRange(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	w.WriteUnsignedLong(0x10000) // 65536, which is > 0xFFFF
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	_, err := r.ReadUnsignedShort()
	if err != ErrOutOfRange {
		t.Errorf("Expected ErrOutOfRange, got %v", err)
	}
}

// TestReadIntEOF tests ReadInt with EOF
func TestReadIntEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadInt()
	if err == nil {
		t.Error("ReadInt should return error on empty reader")
	}
}

// TestReadUnsignedIntOutOfRange tests ReadUnsignedInt with value > 0xFFFFFFFF
func TestReadUnsignedIntOutOfRange(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	w.WriteUnsignedLong(0x100000000) // 2^32, which is > 0xFFFFFFFF
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	_, err := r.ReadUnsignedInt()
	if err != ErrOutOfRange {
		t.Errorf("Expected ErrOutOfRange, got %v", err)
	}
}

// TestReadLongEOF tests ReadLong with EOF
func TestReadLongEOF(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := r.ReadLong()
	if err == nil {
		t.Error("ReadLong should return error on empty reader")
	}
}

// TestWriteBooleanTrue tests WriteBoolean with true
func TestWriteBooleanTrue(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := w.WriteBoolean(true)
	if err != nil {
		t.Fatalf("WriteBoolean error: %v", err)
	}
	
	if buf.Bytes()[0] != 1 {
		t.Errorf("WriteBoolean(true) should write 1, got %d", buf.Bytes()[0])
	}
}

// TestWriteBooleanFalse tests WriteBoolean with false
func TestWriteBooleanFalse(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := w.WriteBoolean(false)
	if err != nil {
		t.Fatalf("WriteBoolean error: %v", err)
	}
	
	if buf.Bytes()[0] != 0 {
		t.Errorf("WriteBoolean(false) should write 0, got %d", buf.Bytes()[0])
	}
}

// TestWriteUnsignedShortOutOfRange tests WriteUnsignedShort with value > 0xFFFF
func TestWriteUnsignedShortOutOfRange(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := w.WriteUnsignedShort(0x10000)
	if err != ErrOutOfRange {
		t.Errorf("Expected ErrOutOfRange, got %v", err)
	}
}

// TestWriteUnsignedShortNegative tests WriteUnsignedShort with negative value
func TestWriteUnsignedShortNegative(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	err := w.WriteUnsignedShort(-1)
	if err != ErrOutOfRange {
		t.Errorf("Expected ErrOutOfRange, got %v", err)
	}
}

// TestZigZagIntEdgeCases tests ZigZag int encoding edge cases
func TestZigZagIntEdgeCases(t *testing.T) {
	values := []int32{0, 1, -1, 127, -128, 32767, -32768, 2147483647, -2147483648}
	
	for _, val := range values {
		encoded := EncodeZigZagInt(val)
		decoded := DecodeZigZagInt(encoded)
		if decoded != val {
			t.Errorf("ZigZag roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

// TestZigZagLongEdgeCases tests ZigZag long encoding edge cases
func TestZigZagLongEdgeCases(t *testing.T) {
	values := []int64{0, 1, -1, 127, -128, 9223372036854775807, -9223372036854775808}
	
	for _, val := range values {
		encoded := EncodeZigZagLong(val)
		decoded := DecodeZigZagLong(encoded)
		if decoded != val {
			t.Errorf("ZigZag long roundtrip failed for %d: got %d", val, decoded)
		}
	}
}

// TestVLQWriterWriteError tests VLQWriter with failing writer
type failingWriter struct {
	failAfter int
	written   int
}

func (w *failingWriter) Write(p []byte) (n int, err error) {
	if w.written+len(p) > w.failAfter {
		remaining := w.failAfter - w.written
		if remaining > 0 {
			w.written += remaining
			return remaining, io.ErrShortWrite
		}
		return 0, io.ErrShortWrite
	}
	w.written += len(p)
	return len(p), nil
}

func TestVLQWriterWriteError(t *testing.T) {
	fw := &failingWriter{failAfter: 0}
	w := NewVLQWriter(fw)
	
	err := w.WriteByte(0x42)
	if err == nil {
		t.Error("WriteByte should return error when writer fails")
	}
}

// TestVLQUnsignedLongMaxValue tests writing and reading max uint64
func TestVLQUnsignedLongMaxValue(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	maxVal := uint64(0xFFFFFFFFFFFFFFFF)
	err := w.WriteUnsignedLong(maxVal)
	if err != nil {
		t.Fatalf("WriteUnsignedLong error: %v", err)
	}
	
	r := NewVLQReader(bytes.NewReader(buf.Bytes()))
	val, err := r.ReadUnsignedLong()
	if err != nil {
		t.Fatalf("ReadUnsignedLong error: %v", err)
	}
	
	if val != maxVal {
		t.Errorf("Expected %d, got %d", maxVal, val)
	}
}

// TestWriteShort tests WriteShort
func TestWriteShort(t *testing.T) {
	values := []int16{0, 1, -1, 127, -128, 32767, -32768}
	
	for _, val := range values {
		var buf bytes.Buffer
		w := NewVLQWriter(&buf)
		
		err := w.WriteShort(val)
		if err != nil {
			t.Fatalf("WriteShort error for %d: %v", val, err)
		}
		
		r := NewVLQReader(bytes.NewReader(buf.Bytes()))
		result, err := r.ReadShort()
		if err != nil {
			t.Fatalf("ReadShort error for %d: %v", val, err)
		}
		
		if result != val {
			t.Errorf("Short roundtrip failed for %d: got %d", val, result)
		}
	}
}

// TestWriteInt tests WriteInt
func TestWriteInt(t *testing.T) {
	values := []int32{0, 1, -1, 127, -128, 2147483647, -2147483648}
	
	for _, val := range values {
		var buf bytes.Buffer
		w := NewVLQWriter(&buf)
		
		err := w.WriteInt(val)
		if err != nil {
			t.Fatalf("WriteInt error for %d: %v", val, err)
		}
		
		r := NewVLQReader(bytes.NewReader(buf.Bytes()))
		result, err := r.ReadInt()
		if err != nil {
			t.Fatalf("ReadInt error for %d: %v", val, err)
		}
		
		if result != val {
			t.Errorf("Int roundtrip failed for %d: got %d", val, result)
		}
	}
}

// TestWriteUnsignedInt tests WriteUnsignedInt
func TestWriteUnsignedInt(t *testing.T) {
	values := []uint32{0, 1, 127, 128, 0xFFFF, 0xFFFFFFFF}
	
	for _, val := range values {
		var buf bytes.Buffer
		w := NewVLQWriter(&buf)
		
		err := w.WriteUnsignedInt(val)
		if err != nil {
			t.Fatalf("WriteUnsignedInt error for %d: %v", val, err)
		}
		
		r := NewVLQReader(bytes.NewReader(buf.Bytes()))
		result, err := r.ReadUnsignedInt()
		if err != nil {
			t.Fatalf("ReadUnsignedInt error for %d: %v", val, err)
		}
		
		if result != val {
			t.Errorf("UnsignedInt roundtrip failed for %d: got %d", val, result)
		}
	}
}

// TestWriteLong tests WriteLong
func TestWriteLong(t *testing.T) {
	values := []int64{0, 1, -1, 127, -128, 9223372036854775807, -9223372036854775808}
	
	for _, val := range values {
		var buf bytes.Buffer
		w := NewVLQWriter(&buf)
		
		err := w.WriteLong(val)
		if err != nil {
			t.Fatalf("WriteLong error for %d: %v", val, err)
		}
		
		r := NewVLQReader(bytes.NewReader(buf.Bytes()))
		result, err := r.ReadLong()
		if err != nil {
			t.Fatalf("ReadLong error for %d: %v", val, err)
		}
		
		if result != val {
			t.Errorf("Long roundtrip failed for %d: got %d", val, result)
		}
	}
}
