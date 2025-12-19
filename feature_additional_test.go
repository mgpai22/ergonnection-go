package ergonnection

import (
	"bytes"
	"testing"
)

// TestFeatureSerializeMethod tests Feature.Serialize method directly
func TestFeatureSerializeMethod(t *testing.T) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	
	f := Feature{ID: 42, Data: []byte{1, 2, 3}}
	err := f.Serialize(w)
	if err != nil {
		t.Fatalf("Serialize error: %v", err)
	}
	
	if buf.Len() == 0 {
		t.Error("Feature should not serialize to empty")
	}
}

// TestDeserializeFeatureError tests DeserializeFeature with truncated data
func TestDeserializeFeatureError(t *testing.T) {
	// Only ID byte, no length
	r := NewVLQReader(bytes.NewReader([]byte{42}))
	_, err := DeserializeFeature(r)
	if err == nil {
		t.Error("DeserializeFeature should return error for truncated data")
	}
}

// TestDeserializeFeatureTruncatedData tests with length but no data
func TestDeserializeFeatureTruncatedData(t *testing.T) {
	// ID=42, length=5, but no data
	r := NewVLQReader(bytes.NewReader([]byte{42, 5}))
	_, err := DeserializeFeature(r)
	if err == nil {
		t.Error("DeserializeFeature should return error when data is truncated")
	}
}

// TestDeserializeFeatureEmpty tests with empty reader
func TestDeserializeFeatureEmpty(t *testing.T) {
	r := NewVLQReader(bytes.NewReader([]byte{}))
	_, err := DeserializeFeature(r)
	if err == nil {
		t.Error("DeserializeFeature should return error for empty reader")
	}
}
