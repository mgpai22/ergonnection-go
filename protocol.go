package ergonnection

import (
	"bytes"
)

// DeserializeMessage deserializes a message from its code and data
func DeserializeMessage(code int, data []byte) (Message, error) {
	r := NewVLQReader(bytes.NewReader(data))
	switch code {
	case CodeGetPeers:
		return DeserializeGetPeers(r)
	case CodePeers:
		return DeserializePeers(r)
	case CodeInv:
		return DeserializeInv(r)
	case CodeModifierRequest:
		return DeserializeModifierRequest(r)
	case CodeModifierResponse:
		return DeserializeModifierResponse(r)
	case CodeSyncInfo:
		return deserializeSyncInfo(data)
	default:
		return nil, ErrUnsupportedMessage
	}
}

// deserializeSyncInfo handles the format detection for SyncInfo messages
func deserializeSyncInfo(data []byte) (Message, error) {
	if len(data) < 3 {
		// Not enough data for format detection, try old format
		r := NewVLQReader(bytes.NewReader(data))
		return DeserializeSyncInfoOld(r)
	}

	r := NewVLQReader(bytes.NewReader(data))
	
	// Read unsigned short (VLQ)
	val, err := r.ReadUnsignedShort()
	if err != nil {
		return nil, err
	}
	
	// Read byte
	b, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	
	// Check for SyncInfoNew marker: unsigned short == 0 && byte == -1
	if val == 0 && b == -1 {
		// SyncInfoNew format
		return DeserializeSyncInfoNew(r)
	}
	
	// SyncInfoOld format - re-parse from beginning
	r = NewVLQReader(bytes.NewReader(data))
	return DeserializeSyncInfoOld(r)
}

// Modifier type IDs
const (
	ModifierTypeTransaction = 2
	ModifierTypeHeader      = 101
)

// modifierDeserializers maps type IDs to deserializer functions
var modifierDeserializers = map[int]func(id []byte, data []byte) (Modifier, error){
	ModifierTypeTransaction: func(id []byte, data []byte) (Modifier, error) {
		return DeserializeErgoTransaction(id, data)
	},
	ModifierTypeHeader: func(id []byte, data []byte) (Modifier, error) {
		return DeserializeHeader(id, data)
	},
}

// DeserializeModifier deserializes a modifier from its type ID, ID, and data
func DeserializeModifier(typeId int, id []byte, data []byte) (Modifier, error) {
	deserializer, ok := modifierDeserializers[typeId]
	if !ok {
		return nil, ErrUnsupportedModifier
	}
	return deserializer(id, data)
}

