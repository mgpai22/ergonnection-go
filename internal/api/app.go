// Package api provides the main application runner.
package api

import (
	"fmt"
	"time"

	ergonnection "github.com/mgpai22/ergonnection-go"
	"github.com/mgpai22/ergonnection-go/internal/config"
	"go.uber.org/zap"
)

// App represents the main application instance.
type App struct {
	config *config.Config
	logger *zap.Logger
}

// NewApp creates a new App instance with the provided configuration and logger.
func NewApp(cfg *config.Config, logger *zap.Logger) *App {
	return &App{
		config: cfg,
		logger: logger,
	}
}

// Run starts the application.
func (a *App) Run() error {
	a.logger.Info("Starting ergonnection",
		zap.String("node_host", a.config.Node.Host),
		zap.Int("node_port", a.config.Node.Port),
		zap.String("network", a.config.Node.Network),
		zap.String("agent_name", a.config.Peer.AgentName),
		zap.String("peer_name", a.config.Peer.PeerName),
		zap.String("version", a.config.Peer.Version),
	)

	// Parse version
	version, err := ergonnection.ParseVersion(a.config.Peer.Version)
	if err != nil {
		return fmt.Errorf("invalid version: %w", err)
	}

	// Create self peer
	self := ergonnection.Peer{
		AgentName: a.config.Peer.AgentName,
		PeerName:  a.config.Peer.PeerName,
		Version:   version,
		Features:  ergonnection.BasicFeatureSet,
	}

	// Select network magic
	magic := ergonnection.MainnetMagic
	if a.config.IsTestnet() {
		magic = ergonnection.TestnetMagic
	}

	// Connect to node
	address := fmt.Sprintf("%s:%d", a.config.Node.Host, a.config.Node.Port)
	a.logger.Info("Connecting to node", zap.String("address", address))

	socket, err := ergonnection.Dial(address, self, magic)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer socket.Close()

	a.logger.Info("Connected, sending handshake")

	// Send handshake
	if err := socket.SendHandshake(); err != nil {
		return fmt.Errorf("failed to send handshake: %w", err)
	}

	// Accept handshake
	if err := socket.AcceptHandshake(); err != nil {
		return fmt.Errorf("failed to accept handshake: %w", err)
	}

	peerInfo := socket.GetPeerInfo()
	a.logger.Info("Handshake completed",
		zap.String("peer_agent", peerInfo.AgentName),
		zap.String("peer_name", peerInfo.PeerName),
		zap.String("peer_version", peerInfo.Version.String()),
	)

	fmt.Println()
	fmt.Println("=======================================================")
	fmt.Println("  Ergonnection Go - Connected!")
	fmt.Println("=======================================================")
	fmt.Println()
	fmt.Printf("Connected to: %s / %s\n", peerInfo.AgentName, peerInfo.PeerName)
	fmt.Printf("Peer version: %s\n", peerInfo.Version.String())
	if peerInfo.HasPublicAddress() {
		fmt.Printf("Public address: %s\n", peerInfo.PublicAddress.String())
	}
	fmt.Printf("Features: %d\n", len(peerInfo.Features))
	fmt.Println()

	// Request peers
	a.logger.Info("Sending GetPeers request")
	if err := socket.Send(ergonnection.GetPeers{}); err != nil {
		return fmt.Errorf("failed to send GetPeers: %w", err)
	}

	// Set read deadline for receiving response
	socket.SetReadDeadline(time.Now().Add(30 * time.Second))

	// Wait for Peers response (or other messages)
	fmt.Println("Waiting for messages from peer...")
	fmt.Println()

	for i := 0; i < 10; i++ {
		msg, err := socket.AcceptMessage()
		if err != nil {
			a.logger.Warn("Error receiving message", zap.Error(err))
			break
		}

		switch m := msg.(type) {
		case ergonnection.GetPeers:
			fmt.Printf("[%d] Received: GetPeers request\n", i+1)
		case ergonnection.Peers:
			fmt.Printf("[%d] Received: Peers (%d peers)\n", i+1, len(m.PeerList))
			for j, peer := range m.PeerList {
				addr := "no public address"
				if peer.HasPublicAddress() {
					addr = peer.PublicAddress.String()
				}
				fmt.Printf("     %d. %s - %s @ %s\n", j+1, peer.PeerName, peer.Version.String(), addr)
			}
		case ergonnection.Inv:
			fmt.Printf("[%d] Received: Inv (type=%d, %d elements)\n", i+1, m.TypeId, len(m.Elements))
		case ergonnection.ModifierRequest:
			fmt.Printf("[%d] Received: ModifierRequest (type=%d, %d elements)\n", i+1, m.TypeId, len(m.Elements))
		case ergonnection.ModifierResponse:
			fmt.Printf("[%d] Received: ModifierResponse (type=%d, %d modifiers)\n", i+1, m.TypeId, len(m.Modifiers))
		case ergonnection.SyncInfoOld:
			fmt.Printf("[%d] Received: SyncInfoOld (%d header IDs)\n", i+1, len(m.LastHeaderIDs))
		case ergonnection.SyncInfoNew:
			fmt.Printf("[%d] Received: SyncInfoNew (%d headers)\n", i+1, len(m.Headers))
		default:
			fmt.Printf("[%d] Received: Unknown message type %T\n", i+1, msg)
		}
	}

	fmt.Println()
	a.logger.Info("Application completed successfully")

	return nil
}

