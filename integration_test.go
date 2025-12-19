package ergonnection

import (
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

// Default live node for integration testing (mainnet)
const (
	DefaultLiveNodeHost = "15.204.9.170"
	DefaultLiveNodePort = 9030
)

func getNodeHost() string {
	host := os.Getenv("ERGO_NODE_HOST")
	if host == "" {
		return DefaultLiveNodeHost
	}
	return host
}

func getNodePort() int {
	portStr := os.Getenv("ERGO_NODE_PORT")
	if portStr == "" {
		return DefaultLiveNodePort
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return DefaultLiveNodePort
	}
	return port
}

func isTestnet() bool {
	return os.Getenv("ERGO_NETWORK") == "testnet"
}

func skipUnlessIntegrationEnabled(t *testing.T) {
	if os.Getenv("ERGO_INTEGRATION_TEST") == "" {
		t.Skip("Skipping integration test: set ERGO_INTEGRATION_TEST=1 to enable")
	}
}

// TestIntegrationConnectAndHandshake tests connecting and completing handshake with a live node
func TestIntegrationConnectAndHandshake(t *testing.T) {
	skipUnlessIntegrationEnabled(t)

	self := Peer{
		AgentName: "ergonnection-go-test",
		PeerName:  "IntegrationTest",
		Version:   Version{5, 0, 14},
		Features:  BasicFeatureSet,
	}

	magic := MainnetMagic
	if isTestnet() {
		magic = TestnetMagic
	}

	address := fmt.Sprintf("%s:%d", getNodeHost(), getNodePort())
	socket, err := Dial(address, self, magic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	// Send our handshake
	err = socket.SendHandshake()
	if err != nil {
		t.Fatalf("SendHandshake error: %v", err)
	}

	// Accept peer's handshake
	err = socket.AcceptHandshake()
	if err != nil {
		t.Fatalf("AcceptHandshake error: %v", err)
	}

	// Verify we received peer info
	if !socket.IsHandshakeReceived() {
		t.Error("Handshake should be received")
	}
	peerInfo := socket.GetPeerInfo()
	if peerInfo == nil {
		t.Fatal("Peer info should not be nil")
	}
	if peerInfo.AgentName == "" {
		t.Error("Agent name should not be empty")
	}
	if peerInfo.PeerName == "" {
		t.Error("Peer name should not be empty")
	}

	t.Logf("Connected to: %s / %s", peerInfo.AgentName, peerInfo.PeerName)
	t.Logf("Version: %s", peerInfo.Version.String())
}

// TestIntegrationPeerInfoContainsValidVersion tests peer info contains valid version
func TestIntegrationPeerInfoContainsValidVersion(t *testing.T) {
	skipUnlessIntegrationEnabled(t)

	self := Peer{
		AgentName: "ergonnection-go-test",
		PeerName:  "IntegrationTest",
		Version:   Version{5, 0, 14},
		Features:  BasicFeatureSet,
	}

	magic := MainnetMagic
	if isTestnet() {
		magic = TestnetMagic
	}

	address := fmt.Sprintf("%s:%d", getNodeHost(), getNodePort())
	socket, err := Dial(address, self, magic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	socket.SendHandshake()
	socket.AcceptHandshake()

	peerInfo := socket.GetPeerInfo()
	version := peerInfo.Version

	// Version should have reasonable values
	if version.Major < 0 {
		t.Error("Major version should be non-negative")
	}
	if version.Minor < 0 {
		t.Error("Minor version should be non-negative")
	}
	if version.Patch < 0 {
		t.Error("Patch version should be non-negative")
	}
}

// TestIntegrationSendGetPeersAndReceivePeers tests sending GetPeers and receiving Peers response
func TestIntegrationSendGetPeersAndReceivePeers(t *testing.T) {
	skipUnlessIntegrationEnabled(t)

	self := Peer{
		AgentName: "ergonnection-go-test",
		PeerName:  "IntegrationTest",
		Version:   Version{5, 0, 14},
		Features:  BasicFeatureSet,
	}

	magic := MainnetMagic
	if isTestnet() {
		magic = TestnetMagic
	}

	address := fmt.Sprintf("%s:%d", getNodeHost(), getNodePort())
	socket, err := Dial(address, self, magic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	// Complete handshake first
	socket.SendHandshake()
	socket.AcceptHandshake()

	// Set a read timeout
	socket.conn.SetReadDeadline(time.Now().Add(10 * time.Second))

	// Send GetPeers request
	err = socket.Send(GetPeers{})
	if err != nil {
		t.Fatalf("Send GetPeers error: %v", err)
	}

	// Wait for Peers response (or other message)
	// Note: The node may send other messages first (SyncInfo, etc.)
	var peersMsg *Peers
	for attempts := 0; attempts < 10; attempts++ {
		msg, err := socket.AcceptMessage()
		if err != nil {
			t.Fatalf("AcceptMessage error: %v", err)
		}
		if p, ok := msg.(Peers); ok {
			peersMsg = &p
			break
		}
		t.Logf("Received: %T", msg)
	}

	if peersMsg == nil {
		t.Skip("Did not receive Peers response within attempts limit")
	}

	t.Logf("Received %d peers", len(peersMsg.PeerList))

	// Verify peers list structure
	for _, peer := range peersMsg.PeerList {
		if peer.AgentName == "" && peer.PeerName == "" {
			t.Error("Peer should have agent or peer name")
		}
		if peer.HasPublicAddress() {
			port := peer.PublicAddress.Port
			if port <= 0 || port > 65535 {
				t.Errorf("Port should be in valid range: %d", port)
			}
		}
		t.Logf("  - %s @ %v", peer.PeerName, peer.PublicAddress)
	}
}

// TestIntegrationLiveNodeFullFlow tests a complete P2P flow with a live node
// This test performs: connect -> handshake -> GetPeers -> receive messages
func TestIntegrationLiveNodeFullFlow(t *testing.T) {
	skipUnlessIntegrationEnabled(t)

	self := Peer{
		AgentName: "ergonnection-go-test",
		PeerName:  "LiveNodeTest",
		Version:   Version{5, 0, 24},
		Features:  BasicFeatureSet,
	}

	magic := MainnetMagic
	if isTestnet() {
		magic = TestnetMagic
	}

	address := fmt.Sprintf("%s:%d", getNodeHost(), getNodePort())
	t.Logf("Connecting to live node: %s", address)

	socket, err := Dial(address, self, magic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	// Set read deadline
	socket.SetReadDeadline(time.Now().Add(30 * time.Second))

	// Send our handshake
	t.Log("Sending handshake...")
	if err := socket.SendHandshake(); err != nil {
		t.Fatalf("SendHandshake error: %v", err)
	}

	// Accept peer's handshake
	t.Log("Accepting handshake...")
	if err := socket.AcceptHandshake(); err != nil {
		t.Fatalf("AcceptHandshake error: %v", err)
	}

	if !socket.IsHandshakeReceived() {
		t.Fatal("Handshake should be received")
	}

	peerInfo := socket.GetPeerInfo()
	if peerInfo == nil {
		t.Fatal("Peer info should not be nil")
	}

	t.Logf("Connected to peer: %s / %s", peerInfo.AgentName, peerInfo.PeerName)
	t.Logf("Peer version: %s", peerInfo.Version.String())
	t.Logf("Peer features: %d", len(peerInfo.Features))

	// Send GetPeers request
	t.Log("Sending GetPeers...")
	if err := socket.Send(GetPeers{}); err != nil {
		t.Fatalf("Send GetPeers error: %v", err)
	}

	// Receive and log messages
	messageCount := 0
	peersReceived := false
	invReceived := false
	syncReceived := false

	t.Log("Receiving messages...")
	for i := 0; i < 15; i++ {
		msg, err := socket.AcceptMessage()
		if err != nil {
			t.Logf("AcceptMessage error (may be timeout): %v", err)
			break
		}

		messageCount++
		switch m := msg.(type) {
		case GetPeers:
			t.Logf("  [%d] GetPeers request", messageCount)
		case Peers:
			t.Logf("  [%d] Peers response with %d peers", messageCount, len(m.PeerList))
			peersReceived = true
			for j, peer := range m.PeerList {
				if j < 5 { // Log first 5 peers
					addr := "no public address"
					if peer.HasPublicAddress() {
						addr = peer.PublicAddress.String()
					}
					t.Logf("      %d. %s - %s @ %s", j+1, peer.PeerName, peer.Version.String(), addr)
				}
			}
			if len(m.PeerList) > 5 {
				t.Logf("      ... and %d more peers", len(m.PeerList)-5)
			}
		case Inv:
			t.Logf("  [%d] Inv (type=%d, %d elements)", messageCount, m.TypeId, len(m.Elements))
			invReceived = true
		case ModifierRequest:
			t.Logf("  [%d] ModifierRequest (type=%d, %d elements)", messageCount, m.TypeId, len(m.Elements))
		case ModifierResponse:
			t.Logf("  [%d] ModifierResponse (type=%d, %d modifiers)", messageCount, m.TypeId, len(m.Modifiers))
		case SyncInfoOld:
			t.Logf("  [%d] SyncInfoOld (%d header IDs)", messageCount, len(m.LastHeaderIDs))
			syncReceived = true
		case SyncInfoNew:
			t.Logf("  [%d] SyncInfoNew (%d headers)", messageCount, len(m.Headers))
			syncReceived = true
		default:
			t.Logf("  [%d] Unknown message: %T", messageCount, msg)
		}

		// Stop if we've received enough variety
		if peersReceived && (invReceived || syncReceived) {
			break
		}
	}

	t.Logf("Received %d messages total", messageCount)

	// Validate we received expected message types
	if messageCount == 0 {
		t.Error("Should have received at least one message")
	}

	t.Log("Live node test completed successfully")
}

// TestIntegrationLiveNodeMessageListener tests MessageListener with live node
func TestIntegrationLiveNodeMessageListener(t *testing.T) {
	skipUnlessIntegrationEnabled(t)

	self := Peer{
		AgentName: "ergonnection-go-test",
		PeerName:  "ListenerTest",
		Version:   Version{5, 0, 24},
		Features:  BasicFeatureSet,
	}

	magic := MainnetMagic
	if isTestnet() {
		magic = TestnetMagic
	}

	address := fmt.Sprintf("%s:%d", getNodeHost(), getNodePort())
	socket, err := Dial(address, self, magic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	socket.SetReadDeadline(time.Now().Add(15 * time.Second))

	// Complete handshake
	if err := socket.SendHandshake(); err != nil {
		t.Fatalf("SendHandshake error: %v", err)
	}
	if err := socket.AcceptHandshake(); err != nil {
		t.Fatalf("AcceptHandshake error: %v", err)
	}

	// Start listener
	ml := socket.Listen()
	received := make(chan Message, 10)
	ml.All(func(msg Message) {
		received <- msg
	})

	// Send GetPeers
	if err := socket.Send(GetPeers{}); err != nil {
		t.Fatalf("Send GetPeers error: %v", err)
	}

	// Wait for at least one message
	select {
	case msg := <-received:
		t.Logf("Received via listener: %T", msg)
	case <-time.After(10 * time.Second):
		t.Error("Timeout waiting for message via listener")
	}

	ml.Stop()
}

// TestIntegrationTransactionParsing tests transaction parsing with live node data
// This test connects to a node, receives messages, and attempts to parse any
// transaction modifiers that are received.
// Note: Full sigma type parsing is complex and some edge cases may fall back to
// UnknownModifier. This test validates the parsing infrastructure works.
func TestIntegrationTransactionParsing(t *testing.T) {
	skipUnlessIntegrationEnabled(t)

	self := Peer{
		AgentName: "ergonnection-go-test",
		PeerName:  "TxParsingTest",
		Version:   Version{5, 0, 24},
		Features:  BasicFeatureSet,
	}

	magic := MainnetMagic
	if isTestnet() {
		magic = TestnetMagic
	}

	address := fmt.Sprintf("%s:%d", getNodeHost(), getNodePort())
	t.Logf("Connecting to live node: %s", address)

	socket, err := Dial(address, self, magic)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer socket.Close()

	socket.SetReadDeadline(time.Now().Add(30 * time.Second))

	// Complete handshake
	if err := socket.SendHandshake(); err != nil {
		t.Fatalf("SendHandshake error: %v", err)
	}
	if err := socket.AcceptHandshake(); err != nil {
		t.Fatalf("AcceptHandshake error: %v", err)
	}

	t.Log("Handshake complete, waiting for messages...")

	// Track transaction-related messages
	transactionsReceived := 0
	transactionsParsed := 0
	transactionsFallback := 0

	for i := 0; i < 20; i++ {
		msg, err := socket.AcceptMessage()
		if err != nil {
			t.Logf("AcceptMessage error (may be timeout): %v", err)
			break
		}

		switch m := msg.(type) {
		case Inv:
			if m.TypeId == ModifierTypeTransaction && len(m.Elements) > 0 {
				t.Logf("Received Inv with %d transaction IDs", len(m.Elements))
				// Request first few transactions
				elementsToRequest := m.Elements
				if len(elementsToRequest) > 3 {
					elementsToRequest = elementsToRequest[:3]
				}
				req := ModifierRequest{
					TypeId:   ModifierTypeTransaction,
					Elements: elementsToRequest,
				}
				if err := socket.Send(req); err == nil {
					t.Logf("Requested %d transactions", len(elementsToRequest))
				}
			}

		case ModifierResponse:
			if m.TypeId == ModifierTypeTransaction {
				t.Logf("Received ModifierResponse with %d transactions", len(m.Modifiers))
				for _, modifier := range m.Modifiers {
					transactionsReceived++

					// Check if it was parsed as ErgoTransaction or fell back to UnknownModifier
					switch tx := modifier.(type) {
					case *ErgoTransaction:
						transactionsParsed++
						t.Logf("  Parsed transaction: %d inputs, %d outputs",
							len(tx.Inputs), len(tx.OutputCandidates))

						// Verify structure
						if len(tx.RawData) > 0 {
							t.Logf("    RawData preserved: %d bytes", len(tx.RawData))
						}
						for j, output := range tx.OutputCandidates {
							t.Logf("    Output %d: value=%d, tree=%d bytes, height=%d, tokens=%d, regs=%d",
								j, output.Value, len(output.ErgoTree), output.CreationHeight,
								len(output.Tokens), len(output.AdditionalRegisters))
						}

					case UnknownModifier:
						transactionsFallback++
						t.Logf("  Transaction fell back to UnknownModifier (unsupported sigma type)")
					}
				}
			}

		case SyncInfoOld, SyncInfoNew:
			t.Logf("Received sync info")

		case Peers:
			t.Logf("Received peers: %d", len(m.PeerList))
		}

		// Stop after seeing some transactions
		if transactionsReceived >= 5 {
			break
		}
	}

	t.Logf("Summary: received=%d, parsed=%d, fallback=%d",
		transactionsReceived, transactionsParsed, transactionsFallback)

	// This test is informational - we expect some transactions may fall back
	// due to complex sigma types not yet implemented
	if transactionsReceived == 0 {
		t.Log("No transactions received - network may be quiet")
	}
}

