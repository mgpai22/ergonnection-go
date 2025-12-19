// Package ergonnection provides an Ergo P2P protocol implementation in Go.
package ergonnection

import (
	"errors"
	"io"
)

// ErrOverlongVarint is returned when a varint exceeds the maximum allowed bytes
var ErrOverlongVarint = errors.New("more bytes than needed found in varint")

// ErrOutOfRange is returned when a value is outside the valid range
var ErrOutOfRange = errors.New("value is out of range")

// EncodeZigZagInt encodes a signed 32-bit integer using ZigZag encoding
func EncodeZigZagInt(n int32) uint32 {
	return uint32((n << 1) ^ (n >> 31))
}

// DecodeZigZagInt decodes a ZigZag-encoded 32-bit integer
func DecodeZigZagInt(n uint32) int32 {
	return int32((n >> 1) ^ -(n & 1))
}

// EncodeZigZagLong encodes a signed 64-bit integer using ZigZag encoding
func EncodeZigZagLong(n int64) uint64 {
	return uint64((n << 1) ^ (n >> 63))
}

// DecodeZigZagLong decodes a ZigZag-encoded 64-bit integer
func DecodeZigZagLong(n uint64) int64 {
	return int64((n >> 1) ^ -(n & 1))
}

// VLQReader wraps an io.Reader for reading VLQ-encoded values
type VLQReader struct {
	r io.Reader
}

// NewVLQReader creates a new VLQReader
func NewVLQReader(r io.Reader) *VLQReader {
	return &VLQReader{r: r}
}

// ReadByte reads a single byte
func (v *VLQReader) ReadByte() (int8, error) {
	buf := make([]byte, 1)
	if _, err := io.ReadFull(v.r, buf); err != nil {
		return 0, err
	}
	return int8(buf[0]), nil
}

// ReadUnsignedByte reads a single unsigned byte
func (v *VLQReader) ReadUnsignedByte() (int, error) {
	buf := make([]byte, 1)
	if _, err := io.ReadFull(v.r, buf); err != nil {
		return 0, err
	}
	return int(buf[0]), nil
}

// ReadBoolean reads a boolean value
func (v *VLQReader) ReadBoolean() (bool, error) {
	b, err := v.ReadUnsignedByte()
	if err != nil {
		return false, err
	}
	return b != 0, nil
}

// ReadFully reads exactly len(buf) bytes into buf
func (v *VLQReader) ReadFully(buf []byte) error {
	_, err := io.ReadFull(v.r, buf)
	return err
}

// ReadNFully reads exactly n bytes and returns them
func (v *VLQReader) ReadNFully(n int) ([]byte, error) {
	buf := make([]byte, n)
	if err := v.ReadFully(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// ReadUnsignedLong reads up to 64 bits of VLQ-encoded value
func (v *VLQReader) ReadUnsignedLong() (uint64, error) {
	var result uint64
	buf := make([]byte, 1)
	for shift := 0; shift < 64; shift += 7 {
		n, err := v.r.Read(buf)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, io.EOF
		}
		b := buf[0]
		result |= uint64(b&0x7F) << shift
		if (b & 0x80) == 0 {
			return result, nil
		}
	}
	return 0, ErrOverlongVarint
}

// ReadShort reads a signed short using ZigZag + VLQ
func (v *VLQReader) ReadShort() (int16, error) {
	val, err := v.ReadUnsignedLong()
	if err != nil {
		return 0, err
	}
	return int16(DecodeZigZagInt(uint32(val))), nil
}

// ReadUnsignedShort reads an unsigned short using VLQ
func (v *VLQReader) ReadUnsignedShort() (int, error) {
	val, err := v.ReadUnsignedLong()
	if err != nil {
		return 0, err
	}
	if val > 0xFFFF {
		return 0, ErrOutOfRange
	}
	return int(val), nil
}

// ReadInt reads a signed int using ZigZag + VLQ
func (v *VLQReader) ReadInt() (int32, error) {
	val, err := v.ReadUnsignedLong()
	if err != nil {
		return 0, err
	}
	return DecodeZigZagInt(uint32(val)), nil
}

// ReadUnsignedInt reads an unsigned int using VLQ
func (v *VLQReader) ReadUnsignedInt() (uint32, error) {
	val, err := v.ReadUnsignedLong()
	if err != nil {
		return 0, err
	}
	if val > 0xFFFFFFFF {
		return 0, ErrOutOfRange
	}
	return uint32(val), nil
}

// ReadLong reads a signed long using ZigZag + VLQ
func (v *VLQReader) ReadLong() (int64, error) {
	val, err := v.ReadUnsignedLong()
	if err != nil {
		return 0, err
	}
	return DecodeZigZagLong(val), nil
}

// VLQWriter wraps an io.Writer for writing VLQ-encoded values
type VLQWriter struct {
	w io.Writer
}

// NewVLQWriter creates a new VLQWriter
func NewVLQWriter(w io.Writer) *VLQWriter {
	return &VLQWriter{w: w}
}

// Write writes raw bytes
func (v *VLQWriter) Write(data []byte) error {
	_, err := v.w.Write(data)
	return err
}

// WriteByte writes a single byte
func (v *VLQWriter) WriteByte(b byte) error {
	return v.Write([]byte{b})
}

// WriteBoolean writes a boolean value
func (v *VLQWriter) WriteBoolean(b bool) error {
	if b {
		return v.WriteByte(1)
	}
	return v.WriteByte(0)
}

// WriteUnsignedLong writes an unsigned long using VLQ encoding
func (v *VLQWriter) WriteUnsignedLong(val uint64) error {
	buffer := make([]byte, 10)
	position := 0
	value := val
	for {
		if (value & ^uint64(0x7F)) == 0 {
			buffer[position] = byte(value)
			position++
			return v.Write(buffer[:position])
		}
		buffer[position] = byte((value & 0x7F) | 0x80)
		position++
		value >>= 7
	}
}

// WriteShort writes a signed short using ZigZag + VLQ
func (v *VLQWriter) WriteShort(val int16) error {
	return v.WriteUnsignedLong(uint64(EncodeZigZagInt(int32(val))))
}

// WriteUnsignedShort writes an unsigned short using VLQ
func (v *VLQWriter) WriteUnsignedShort(val int) error {
	if val < 0 || val > 0xFFFF {
		return ErrOutOfRange
	}
	return v.WriteUnsignedLong(uint64(val))
}

// WriteInt writes a signed int using ZigZag + VLQ
func (v *VLQWriter) WriteInt(val int32) error {
	return v.WriteUnsignedLong(uint64(EncodeZigZagInt(val)))
}

// WriteUnsignedInt writes an unsigned int using VLQ
func (v *VLQWriter) WriteUnsignedInt(val uint32) error {
	return v.WriteUnsignedLong(uint64(val))
}

// WriteLong writes a signed long using ZigZag + VLQ
func (v *VLQWriter) WriteLong(val int64) error {
	return v.WriteUnsignedLong(EncodeZigZagLong(val))
}

