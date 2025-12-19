package ergonnection

// Feature represents a peer capability flag with variable-length data
type Feature struct {
	ID   int
	Data []byte
}

// Serialize writes the feature to a VLQWriter
func (f Feature) Serialize(w *VLQWriter) error {
	if err := w.WriteByte(byte(f.ID)); err != nil {
		return err
	}
	if err := w.WriteUnsignedShort(len(f.Data)); err != nil {
		return err
	}
	return w.Write(f.Data)
}

// DeserializeFeature reads a feature from a VLQReader
func DeserializeFeature(r *VLQReader) (Feature, error) {
	id, err := r.ReadUnsignedByte()
	if err != nil {
		return Feature{}, err
	}
	length, err := r.ReadUnsignedShort()
	if err != nil {
		return Feature{}, err
	}
	data, err := r.ReadNFully(length)
	if err != nil {
		return Feature{}, err
	}
	return Feature{ID: id, Data: data}, nil
}

