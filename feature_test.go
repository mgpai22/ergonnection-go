package ergonnection

import (
	"bytes"
	"testing"
)

func serializeFeature(f Feature) ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := f.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func deserializeFeature(data []byte) (Feature, error) {
	r := NewVLQReader(bytes.NewReader(data))
	return DeserializeFeature(r)
}

// TestFeatureRoundtripEmptyData tests roundtrip with empty data
func TestFeatureRoundtripEmptyData(t *testing.T) {
	original := Feature{ID: 1, Data: []byte{}}
	data, err := serializeFeature(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializeFeature(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if original.ID != deserialized.ID {
		t.Errorf("ID mismatch: got %d, want %d", deserialized.ID, original.ID)
	}
	if !bytes.Equal(original.Data, deserialized.Data) {
		t.Errorf("Data mismatch: got %v, want %v", deserialized.Data, original.Data)
	}
}

// TestFeatureRoundtripOneByteData tests roundtrip with 1-byte data
func TestFeatureRoundtripOneByteData(t *testing.T) {
	original := Feature{ID: 42, Data: []byte{0x7F}}
	data, err := serializeFeature(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializeFeature(data)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if original.ID != deserialized.ID {
		t.Errorf("ID mismatch: got %d, want %d", deserialized.ID, original.ID)
	}
	if !bytes.Equal(original.Data, deserialized.Data) {
		t.Errorf("Data mismatch: got %v, want %v", deserialized.Data, original.Data)
	}
}

// TestFeatureRoundtrip127ByteData tests roundtrip with 127-byte data (single-byte VLQ length)
func TestFeatureRoundtrip127ByteData(t *testing.T) {
	data := make([]byte, 127)
	for i := range data {
		data[i] = byte(i)
	}
	original := Feature{ID: 100, Data: data}
	serialized, err := serializeFeature(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializeFeature(serialized)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if original.ID != deserialized.ID {
		t.Errorf("ID mismatch: got %d, want %d", deserialized.ID, original.ID)
	}
	if !bytes.Equal(original.Data, deserialized.Data) {
		t.Errorf("Data mismatch")
	}
}

// TestFeatureRoundtrip128ByteData tests roundtrip with 128-byte data (two-byte VLQ length)
func TestFeatureRoundtrip128ByteData(t *testing.T) {
	data := make([]byte, 128)
	for i := range data {
		data[i] = byte(i * 2)
	}
	original := Feature{ID: 200, Data: data}
	serialized, err := serializeFeature(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializeFeature(serialized)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if original.ID != deserialized.ID {
		t.Errorf("ID mismatch: got %d, want %d", deserialized.ID, original.ID)
	}
	if !bytes.Equal(original.Data, deserialized.Data) {
		t.Errorf("Data mismatch")
	}
}

// TestFeatureRoundtrip255ByteData tests roundtrip with 255-byte data
func TestFeatureRoundtrip255ByteData(t *testing.T) {
	data := make([]byte, 255)
	for i := range data {
		data[i] = byte(i)
	}
	original := Feature{ID: 255, Data: data}
	serialized, err := serializeFeature(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializeFeature(serialized)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if original.ID != deserialized.ID {
		t.Errorf("ID mismatch: got %d, want %d", deserialized.ID, original.ID)
	}
	if !bytes.Equal(original.Data, deserialized.Data) {
		t.Errorf("Data mismatch")
	}
}

// TestFeatureRoundtrip256ByteData tests roundtrip with 256-byte data (boundary)
func TestFeatureRoundtrip256ByteData(t *testing.T) {
	data := make([]byte, 256)
	for i := range data {
		data[i] = byte(i)
	}
	original := Feature{ID: 1, Data: data}
	serialized, err := serializeFeature(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializeFeature(serialized)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if original.ID != deserialized.ID {
		t.Errorf("ID mismatch: got %d, want %d", deserialized.ID, original.ID)
	}
	if !bytes.Equal(original.Data, deserialized.Data) {
		t.Errorf("Data mismatch")
	}
}

// TestFeatureRoundtrip65535ByteData tests roundtrip with 65535-byte data (max unsigned short)
func TestFeatureRoundtrip65535ByteData(t *testing.T) {
	data := make([]byte, 65535)
	for i := range data {
		data[i] = byte(i % 256)
	}
	original := Feature{ID: 1, Data: data}
	serialized, err := serializeFeature(original)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	deserialized, err := deserializeFeature(serialized)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if original.ID != deserialized.ID {
		t.Errorf("ID mismatch: got %d, want %d", deserialized.ID, original.ID)
	}
	if !bytes.Equal(original.Data, deserialized.Data) {
		t.Errorf("Data mismatch")
	}
}

// TestFeatureEmptyDataFormat tests empty data produces expected bytes
func TestFeatureEmptyDataFormat(t *testing.T) {
	f := Feature{ID: 1, Data: []byte{}}
	data, err := serializeFeature(f)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	// Expected: [id=1] [length=0 (1 byte VLQ)]
	if len(data) != 2 {
		t.Errorf("Expected 2 bytes, got %d", len(data))
	}
	if data[0] != 1 {
		t.Errorf("ID byte should be 1, got %d", data[0])
	}
	if data[1] != 0 {
		t.Errorf("Length byte should be 0, got %d", data[1])
	}
}

// TestFeatureSingleByteDataFormat tests single byte data produces expected bytes
func TestFeatureSingleByteDataFormat(t *testing.T) {
	f := Feature{ID: 42, Data: []byte{0xAB}}
	data, err := serializeFeature(f)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	// Expected: [id=42] [length=1] [data=0xAB]
	if len(data) != 3 {
		t.Errorf("Expected 3 bytes, got %d", len(data))
	}
	if data[0] != 42 {
		t.Errorf("ID byte should be 42, got %d", data[0])
	}
	if data[1] != 1 {
		t.Errorf("Length byte should be 1, got %d", data[1])
	}
	if data[2] != 0xAB {
		t.Errorf("Data byte should be 0xAB, got %d", data[2])
	}
}

// TestFeatureMaxIdSerializes tests ID 255 serializes as single byte
func TestFeatureMaxIdSerializes(t *testing.T) {
	f := Feature{ID: 255, Data: []byte{1, 2, 3}}
	data, err := serializeFeature(f)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	// ID should be a single byte with value 255 (0xFF)
	if data[0] != 0xFF {
		t.Errorf("ID byte should be 0xFF, got %d", data[0])
	}
}

// TestFeatureZeroIdSerializes tests ID 0 serializes correctly
func TestFeatureZeroIdSerializes(t *testing.T) {
	f := Feature{ID: 0, Data: []byte{}}
	data, err := serializeFeature(f)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	if data[0] != 0 {
		t.Errorf("ID byte should be 0, got %d", data[0])
	}
}

// TestFeatureAllValidIdsRoundtrip tests all valid IDs (0-255) roundtrip correctly
func TestFeatureAllValidIdsRoundtrip(t *testing.T) {
	for id := 0; id <= 255; id++ {
		original := Feature{ID: id, Data: []byte{byte(id)}}
		data, err := serializeFeature(original)
		if err != nil {
			t.Errorf("Serialize error for ID %d: %v", id, err)
			continue
		}
		deserialized, err := deserializeFeature(data)
		if err != nil {
			t.Errorf("Deserialize error for ID %d: %v", id, err)
			continue
		}
		if deserialized.ID != id {
			t.Errorf("ID %d should roundtrip, got %d", id, deserialized.ID)
		}
	}
}

// TestFeatureDeterministicSerialization tests same feature produces identical bytes
func TestFeatureDeterministicSerialization(t *testing.T) {
	data := []byte{1, 2, 3, 4, 5}
	feature := Feature{ID: 42, Data: data}

	bytes1, _ := serializeFeature(feature)
	bytes2, _ := serializeFeature(feature)

	if !bytes.Equal(bytes1, bytes2) {
		t.Error("Serialization should be deterministic")
	}
}

// TestFeatureEquivalentProduceIdenticalBytes tests equivalent features produce identical bytes
func TestFeatureEquivalentProduceIdenticalBytes(t *testing.T) {
	data1 := []byte{1, 2, 3, 4, 5}
	data2 := []byte{1, 2, 3, 4, 5}

	feature1 := Feature{ID: 42, Data: data1}
	feature2 := Feature{ID: 42, Data: data2}

	bytes1, _ := serializeFeature(feature1)
	bytes2, _ := serializeFeature(feature2)

	if !bytes.Equal(bytes1, bytes2) {
		t.Error("Equivalent features should serialize identically")
	}
}

// TestFeatureDeserializeKnownBytes tests deserializing known bytes
func TestFeatureDeserializeKnownBytes(t *testing.T) {
	// Construct bytes manually: id=10, length=3, data=[1,2,3]
	raw := []byte{10, 3, 1, 2, 3}
	f, err := deserializeFeature(raw)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if f.ID != 10 {
		t.Errorf("ID should be 10, got %d", f.ID)
	}
	if !bytes.Equal(f.Data, []byte{1, 2, 3}) {
		t.Errorf("Data mismatch: got %v", f.Data)
	}
}

// TestFeatureDeserializeTwoByteLength tests deserializing with two-byte VLQ length
func TestFeatureDeserializeTwoByteLength(t *testing.T) {
	// length = 128 encodes as 0x80 0x01 in VLQ
	raw := make([]byte, 3+128)
	raw[0] = 5                  // id
	raw[1] = 0x80               // length low byte
	raw[2] = 0x01               // length high byte
	// data bytes are zero-initialized

	f, err := deserializeFeature(raw)
	if err != nil {
		t.Fatalf("Deserialize error: %v", err)
	}
	if f.ID != 5 {
		t.Errorf("ID should be 5, got %d", f.ID)
	}
	if len(f.Data) != 128 {
		t.Errorf("Data length should be 128, got %d", len(f.Data))
	}
}

