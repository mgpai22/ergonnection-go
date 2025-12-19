package ergonnection

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"time"

	"golang.org/x/crypto/blake2b"
)

// Network magic bytes
var (
	MainnetMagic = []byte{1, 0, 2, 4}
	TestnetMagic = []byte{2, 0, 2, 3}
)

// BasicFeatureSet is a basic feature set specifying that the state is "utxo",
// the client is verifying transactions, has no PoPoW suffix, and 1 block is stored.
var BasicFeatureSet = []Feature{
	{ID: 16, Data: []byte{0, 1, 0, 1}},
}

// ErrInvalidMagic is returned when the received magic bytes don't match
var ErrInvalidMagic = errors.New("incorrect network magic")

// ErrMagicLength is returned when the magic bytes are not 4 bytes
var ErrMagicLength = errors.New("network magic must be 4 bytes")

// Socket represents a connection to an Ergo node
type Socket struct {
	conn         net.Conn
	self         Peer
	peer         *Peer
	networkMagic []byte
	listener     *MessageListener
}

// Dial connects to an Ergo node
func Dial(address string, self Peer, networkMagic []byte) (*Socket, error) {
	if len(networkMagic) != 4 {
		return nil, ErrMagicLength
	}

	conn, err := net.Dial("tcp", address)
	if err != nil {
		return nil, err
	}

	return &Socket{
		conn:         conn,
		self:         self,
		networkMagic: networkMagic,
	}, nil
}

// Close closes the socket connection
func (s *Socket) Close() error {
	return s.conn.Close()
}

// SetReadDeadline sets the read deadline on the underlying connection
func (s *Socket) SetReadDeadline(t time.Time) error {
	return s.conn.SetReadDeadline(t)
}

// Send sends a protocol message
func (s *Socket) Send(msg Message) error {
	// Get message payload
	payload, err := msg.ToBytes()
	if err != nil {
		return err
	}

	// Build frame: magic(4) + code(1) + length(4) + checksum(4) + payload
	var frame bytes.Buffer

	// Magic (4 bytes)
	frame.Write(s.networkMagic)

	// Code (1 byte)
	frame.WriteByte(byte(msg.Code()))

	// Length (4 bytes big-endian)
	lengthBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(lengthBytes, uint32(len(payload)))
	frame.Write(lengthBytes)

	// Checksum (first 4 bytes of Blake2b256)
	hash := blake2b.Sum256(payload)
	frame.Write(hash[:4])

	// Payload
	frame.Write(payload)

	_, err = s.conn.Write(frame.Bytes())
	return err
}

// AcceptMessage blocks until a message is received, deserializes it, and returns it
func (s *Socket) AcceptMessage() (Message, error) {
	// Read magic (4 bytes)
	magic := make([]byte, 4)
	if _, err := io.ReadFull(s.conn, magic); err != nil {
		return nil, err
	}
	if !bytes.Equal(s.networkMagic, magic) {
		s.Close()
		return nil, ErrInvalidMagic
	}

	// Read code (1 byte)
	codeBuf := make([]byte, 1)
	if _, err := io.ReadFull(s.conn, codeBuf); err != nil {
		return nil, err
	}
	code := int(codeBuf[0])

	// Read length (4 bytes big-endian)
	lengthBuf := make([]byte, 4)
	if _, err := io.ReadFull(s.conn, lengthBuf); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(lengthBuf)

	// Skip checksum (4 bytes)
	checksumBuf := make([]byte, 4)
	if _, err := io.ReadFull(s.conn, checksumBuf); err != nil {
		return nil, err
	}

	// Read payload
	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(s.conn, payload); err != nil {
			return nil, err
		}
	}

	return DeserializeMessage(code, payload)
}

// SendHandshake sends the handshake to the peer
func (s *Socket) SendHandshake() error {
	var buf bytes.Buffer
	w := NewVLQWriter(&buf)

	// Write timestamp
	if err := w.WriteUnsignedLong(uint64(time.Now().UnixMilli())); err != nil {
		return err
	}

	// Write self peer info
	if err := s.self.Serialize(w); err != nil {
		return err
	}

	_, err := s.conn.Write(buf.Bytes())
	return err
}

// AcceptHandshake receives and parses the handshake from the peer
func (s *Socket) AcceptHandshake() error {
	r := NewVLQReader(s.conn)

	// Read timestamp (we don't use it, but need to consume it)
	_, err := r.ReadUnsignedLong()
	if err != nil {
		return err
	}

	// Read peer info
	peer, err := DeserializePeer(r)
	if err != nil {
		return err
	}
	s.peer = &peer

	return nil
}

// IsHandshakeReceived returns true if the handshake has been received
func (s *Socket) IsHandshakeReceived() bool {
	return s.peer != nil
}

// GetPeerInfo returns information about the connected peer
func (s *Socket) GetPeerInfo() *Peer {
	return s.peer
}

// IsBlockingMode returns true if the socket is in blocking mode (no listener started)
func (s *Socket) IsBlockingMode() bool {
	return s.listener == nil
}

// Listen starts a listener thread for non-blocking message reception
func (s *Socket) Listen() *MessageListener {
	if s.listener == nil {
		s.listener = NewMessageListener(s)
	}
	return s.listener
}

// MessageListener handles non-blocking message reception
type MessageListener struct {
	socket    *Socket
	consumers []func(Message)
	running   bool
}

// NewMessageListener creates a new message listener
func NewMessageListener(socket *Socket) *MessageListener {
	ml := &MessageListener{
		socket:    socket,
		consumers: []func(Message){},
		running:   true,
	}
	go ml.start()
	return ml
}

// All registers a consumer for all messages
func (ml *MessageListener) All(consumer func(Message)) {
	ml.consumers = append(ml.consumers, consumer)
}

func (ml *MessageListener) start() {
	for ml.running {
		msg, err := ml.socket.AcceptMessage()
		if err != nil {
			ml.running = false
			return
		}
		for _, consumer := range ml.consumers {
			consumer(msg)
		}
	}
}

// Stop stops the message listener
func (ml *MessageListener) Stop() {
	ml.running = false
}

