package ergonnection

import (
	"errors"
	"net"
)

// Peer represents information about a peer node in the Ergo network
type Peer struct {
	AgentName     string
	PeerName      string
	Version       Version
	Features      []Feature
	PublicAddress *net.TCPAddr
}

// ErrStringTooLong is returned when a string exceeds 255 characters
var ErrStringTooLong = errors.New("string is too long (max 255 characters)")

// NewPeer creates a new Peer with validation
func NewPeer(agentName, peerName string, version Version, features []Feature) (Peer, error) {
	if len(agentName) > 255 {
		return Peer{}, ErrStringTooLong
	}
	if len(peerName) > 255 {
		return Peer{}, ErrStringTooLong
	}
	return Peer{
		AgentName: agentName,
		PeerName:  peerName,
		Version:   version,
		Features:  features,
	}, nil
}

// HasPublicAddress returns true if the peer has a public address
func (p Peer) HasPublicAddress() bool {
	return p.PublicAddress != nil
}

// Serialize writes the peer to a VLQWriter
func (p Peer) Serialize(w *VLQWriter) error {
	// Write agentName
	if err := writeUTF8ByteLen(w, p.AgentName); err != nil {
		return err
	}
	// Write version (3 bytes)
	if err := w.WriteByte(byte(p.Version.Major)); err != nil {
		return err
	}
	if err := w.WriteByte(byte(p.Version.Minor)); err != nil {
		return err
	}
	if err := w.WriteByte(byte(p.Version.Patch)); err != nil {
		return err
	}
	// Write peerName
	if err := writeUTF8ByteLen(w, p.PeerName); err != nil {
		return err
	}
	// Write hasPublicAddress
	if err := w.WriteBoolean(p.HasPublicAddress()); err != nil {
		return err
	}
	// Write publicAddress if present
	if p.HasPublicAddress() {
		ip := p.PublicAddress.IP
		// Ensure we use the right length (4 for IPv4, 16 for IPv6)
		if ipv4 := ip.To4(); ipv4 != nil {
			ip = ipv4
		}
		// Protocol encodes length as addressLength + 4
		if err := w.WriteByte(byte(len(ip) + 4)); err != nil {
			return err
		}
		if err := w.Write(ip); err != nil {
			return err
		}
		// Port is written as unsigned int VLQ
		if err := w.WriteUnsignedInt(uint32(p.PublicAddress.Port)); err != nil {
			return err
		}
	}
	// Write features count and features
	if err := w.WriteByte(byte(len(p.Features))); err != nil {
		return err
	}
	for _, feature := range p.Features {
		if err := feature.Serialize(w); err != nil {
			return err
		}
	}
	return nil
}

// DeserializePeer reads a peer from a VLQReader
func DeserializePeer(r *VLQReader) (Peer, error) {
	// Read agentName
	agentName, err := readUTF8ByteLen(r)
	if err != nil {
		return Peer{}, err
	}
	// Read version (3 bytes)
	major, err := r.ReadByte()
	if err != nil {
		return Peer{}, err
	}
	minor, err := r.ReadByte()
	if err != nil {
		return Peer{}, err
	}
	patch, err := r.ReadByte()
	if err != nil {
		return Peer{}, err
	}
	version := Version{Major: int(major), Minor: int(minor), Patch: int(patch)}
	// Read peerName
	peerName, err := readUTF8ByteLen(r)
	if err != nil {
		return Peer{}, err
	}
	// Read hasPublicAddress
	hasPublicAddress, err := r.ReadBoolean()
	if err != nil {
		return Peer{}, err
	}
	var publicAddress *net.TCPAddr
	if hasPublicAddress {
		// Protocol encodes length as addressLength + 4
		addressLength, err := r.ReadUnsignedByte()
		if err != nil {
			return Peer{}, err
		}
		ipLength := addressLength - 4
		ip, err := r.ReadNFully(ipLength)
		if err != nil {
			return Peer{}, err
		}
		// Port is read as unsigned int VLQ
		port, err := r.ReadUnsignedInt()
		if err != nil {
			return Peer{}, err
		}
		publicAddress = &net.TCPAddr{
			IP:   ip,
			Port: int(port),
		}
	}
	// Read features count and features
	featureCount, err := r.ReadUnsignedByte()
	if err != nil {
		return Peer{}, err
	}
	features := make([]Feature, featureCount)
	for i := 0; i < featureCount; i++ {
		feature, err := DeserializeFeature(r)
		if err != nil {
			return Peer{}, err
		}
		features[i] = feature
	}
	return Peer{
		AgentName:     agentName,
		PeerName:      peerName,
		Version:       version,
		Features:      features,
		PublicAddress: publicAddress,
	}, nil
}

func writeUTF8ByteLen(w *VLQWriter, s string) error {
	data := []byte(s)
	if err := w.WriteByte(byte(len(data))); err != nil {
		return err
	}
	return w.Write(data)
}

func readUTF8ByteLen(r *VLQReader) (string, error) {
	length, err := r.ReadUnsignedByte()
	if err != nil {
		return "", err
	}
	data, err := r.ReadNFully(length)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

