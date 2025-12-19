package ergonnection

import (
	"bytes"
	"errors"
)

// Message codes
const (
	CodeGetPeers         = 1
	CodePeers            = 2
	CodeModifierRequest  = 22
	CodeModifierResponse = 33
	CodeInv              = 55
	CodeSyncInfo         = 65
)

// ErrUnsupportedMessage is returned when a message code is not supported
var ErrUnsupportedMessage = errors.New("unsupported message code")

// ErrUnsupportedModifier is returned when a modifier type ID is not supported
var ErrUnsupportedModifier = errors.New("unsupported modifier type ID")

// Message is the interface for all protocol messages
type Message interface {
	Code() int
	Serialize(w *VLQWriter) error
	ToBytes() ([]byte, error)
}

// Modifier is the interface for all protocol modifiers
type Modifier interface {
	TypeID() int
	ID() []byte
	Serialize(w *VLQWriter) error
	ToBytes() ([]byte, error)
}

// GetPeers is a request for peer information
type GetPeers struct{}

func (m GetPeers) Code() int { return CodeGetPeers }

func (m GetPeers) Serialize(w *VLQWriter) error {
	return nil
}

func (m GetPeers) ToBytes() ([]byte, error) {
	return []byte{}, nil
}

// DeserializeGetPeers deserializes a GetPeers message
func DeserializeGetPeers(r *VLQReader) (GetPeers, error) {
	return GetPeers{}, nil
}

// Peers is a response containing peer information
type Peers struct {
	PeerList []Peer
}

func (m Peers) Code() int { return CodePeers }

func (m Peers) Serialize(w *VLQWriter) error {
	if err := w.WriteInt(int32(len(m.PeerList))); err != nil {
		return err
	}
	for _, peer := range m.PeerList {
		if err := peer.Serialize(w); err != nil {
			return err
		}
	}
	return nil
}

func (m Peers) ToBytes() ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := m.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DeserializePeers deserializes a Peers message
func DeserializePeers(r *VLQReader) (Peers, error) {
	count, err := r.ReadInt()
	if err != nil {
		return Peers{}, err
	}
	peers := make([]Peer, count)
	for i := 0; i < int(count); i++ {
		peer, err := DeserializePeer(r)
		if err != nil {
			return Peers{}, err
		}
		peers[i] = peer
	}
	return Peers{PeerList: peers}, nil
}

// Inv is an inventory announcement message
type Inv struct {
	TypeId   int
	Elements [][]byte // Each element is 32 bytes
}

func (m Inv) Code() int { return CodeInv }

func (m Inv) Serialize(w *VLQWriter) error {
	if err := w.WriteByte(byte(m.TypeId)); err != nil {
		return err
	}
	if err := w.WriteUnsignedInt(uint32(len(m.Elements))); err != nil {
		return err
	}
	for _, element := range m.Elements {
		if err := w.Write(element); err != nil {
			return err
		}
	}
	return nil
}

func (m Inv) ToBytes() ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := m.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DeserializeInv deserializes an Inv message
func DeserializeInv(r *VLQReader) (Inv, error) {
	typeId, err := r.ReadUnsignedByte()
	if err != nil {
		return Inv{}, err
	}
	count, err := r.ReadUnsignedInt()
	if err != nil {
		return Inv{}, err
	}
	elements := make([][]byte, count)
	for i := uint32(0); i < count; i++ {
		element, err := r.ReadNFully(32)
		if err != nil {
			return Inv{}, err
		}
		elements[i] = element
	}
	return Inv{TypeId: typeId, Elements: elements}, nil
}

// ModifierRequest is a request for modifiers
type ModifierRequest struct {
	TypeId   int
	Elements [][]byte // Each element is 32 bytes
}

func (m ModifierRequest) Code() int { return CodeModifierRequest }

func (m ModifierRequest) Serialize(w *VLQWriter) error {
	if err := w.WriteByte(byte(m.TypeId)); err != nil {
		return err
	}
	if err := w.WriteUnsignedInt(uint32(len(m.Elements))); err != nil {
		return err
	}
	for _, element := range m.Elements {
		if err := w.Write(element); err != nil {
			return err
		}
	}
	return nil
}

func (m ModifierRequest) ToBytes() ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := m.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DeserializeModifierRequest deserializes a ModifierRequest message
func DeserializeModifierRequest(r *VLQReader) (ModifierRequest, error) {
	typeId, err := r.ReadUnsignedByte()
	if err != nil {
		return ModifierRequest{}, err
	}
	count, err := r.ReadUnsignedInt()
	if err != nil {
		return ModifierRequest{}, err
	}
	elements := make([][]byte, count)
	for i := uint32(0); i < count; i++ {
		element, err := r.ReadNFully(32)
		if err != nil {
			return ModifierRequest{}, err
		}
		elements[i] = element
	}
	return ModifierRequest{TypeId: typeId, Elements: elements}, nil
}

// UnknownModifier represents an unknown modifier type
type UnknownModifier struct {
	typeId int
	id     []byte
	data   []byte
}

func (m UnknownModifier) TypeID() int { return m.typeId }
func (m UnknownModifier) ID() []byte  { return m.id }

func (m UnknownModifier) Serialize(w *VLQWriter) error {
	return w.Write(m.data)
}

func (m UnknownModifier) ToBytes() ([]byte, error) {
	return m.data, nil
}

// ModifierResponse is a response containing modifiers
type ModifierResponse struct {
	TypeId    int
	Modifiers []Modifier
}

func (m ModifierResponse) Code() int { return CodeModifierResponse }

func (m ModifierResponse) Serialize(w *VLQWriter) error {
	if err := w.WriteByte(byte(m.TypeId)); err != nil {
		return err
	}
	if err := w.WriteUnsignedInt(uint32(len(m.Modifiers))); err != nil {
		return err
	}
	for _, modifier := range m.Modifiers {
		if err := w.Write(modifier.ID()); err != nil {
			return err
		}
		data, err := modifier.ToBytes()
		if err != nil {
			return err
		}
		if err := w.WriteUnsignedInt(uint32(len(data))); err != nil {
			return err
		}
		if err := w.Write(data); err != nil {
			return err
		}
	}
	return nil
}

func (m ModifierResponse) ToBytes() ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := m.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DeserializeModifierResponse deserializes a ModifierResponse message
func DeserializeModifierResponse(r *VLQReader) (ModifierResponse, error) {
	// Note: typeId is read as signed byte in Java
	typeIdByte, err := r.ReadByte()
	if err != nil {
		return ModifierResponse{}, err
	}
	typeId := int(typeIdByte)
	count, err := r.ReadUnsignedInt()
	if err != nil {
		return ModifierResponse{}, err
	}
	modifiers := make([]Modifier, count)
	for i := uint32(0); i < count; i++ {
		id, err := r.ReadNFully(32)
		if err != nil {
			return ModifierResponse{}, err
		}
		dataLength, err := r.ReadUnsignedInt()
		if err != nil {
			return ModifierResponse{}, err
		}
		data, err := r.ReadNFully(int(dataLength))
		if err != nil {
			return ModifierResponse{}, err
		}
		// Try to deserialize known modifier types
		modifier, err := DeserializeModifier(typeId, id, data)
		if err != nil {
			// Use unknown modifier for unsupported types
			modifier = UnknownModifier{typeId: typeId, id: id, data: data}
		}
		modifiers[i] = modifier
	}
	return ModifierResponse{TypeId: typeId, Modifiers: modifiers}, nil
}

// SyncInfoOld is the old format sync info message
type SyncInfoOld struct {
	LastHeaderIDs [][]byte // Each element is 32 bytes
}

func (m SyncInfoOld) Code() int { return CodeSyncInfo }

func (m SyncInfoOld) Serialize(w *VLQWriter) error {
	if err := w.WriteUnsignedShort(len(m.LastHeaderIDs)); err != nil {
		return err
	}
	for _, id := range m.LastHeaderIDs {
		if err := w.Write(id); err != nil {
			return err
		}
	}
	return nil
}

func (m SyncInfoOld) ToBytes() ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := m.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DeserializeSyncInfoOld deserializes a SyncInfoOld message
func DeserializeSyncInfoOld(r *VLQReader) (SyncInfoOld, error) {
	count, err := r.ReadUnsignedShort()
	if err != nil {
		return SyncInfoOld{}, err
	}
	ids := make([][]byte, count)
	for i := 0; i < count; i++ {
		id, err := r.ReadNFully(32)
		if err != nil {
			return SyncInfoOld{}, err
		}
		ids[i] = id
	}
	return SyncInfoOld{LastHeaderIDs: ids}, nil
}

// SyncInfoNew is the new format sync info message containing full headers
type SyncInfoNew struct {
	Headers []*Header
}

func (m SyncInfoNew) Code() int { return CodeSyncInfo }

func (m SyncInfoNew) Serialize(w *VLQWriter) error {
	// SyncInfoNew format starts with 0 (unsigned short) followed by -1 (byte)
	if err := w.WriteUnsignedShort(0); err != nil {
		return err
	}
	if err := w.WriteByte(0xFF); err != nil { // -1 as byte
		return err
	}
	if err := w.WriteByte(byte(len(m.Headers))); err != nil {
		return err
	}
	for _, header := range m.Headers {
		if err := header.Serialize(w); err != nil {
			return err
		}
	}
	return nil
}

func (m SyncInfoNew) ToBytes() ([]byte, error) {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)
	if err := m.Serialize(w); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DeserializeSyncInfoNew deserializes a SyncInfoNew message
func DeserializeSyncInfoNew(r *VLQReader) (SyncInfoNew, error) {
	// Skip the marker bytes (already read during format detection)
	// Read header count
	count, err := r.ReadUnsignedByte()
	if err != nil {
		return SyncInfoNew{}, err
	}
	headers := make([]*Header, count)
	for i := 0; i < count; i++ {
		length, err := r.ReadUnsignedShort()
		if err != nil {
			return SyncInfoNew{}, err
		}
		data, err := r.ReadNFully(length)
		if err != nil {
			return SyncInfoNew{}, err
		}
		header, err := DeserializeHeader(nil, data)
		if err != nil {
			return SyncInfoNew{}, err
		}
		headers[i] = header
	}
	return SyncInfoNew{Headers: headers}, nil
}

