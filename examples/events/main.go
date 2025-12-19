package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"

	ergonnection "github.com/mgpai22/ergonnection-go"
)

func main() {
	nodeHost := os.Getenv("ERGO_NODE_HOST")
	if nodeHost == "" {
		nodeHost = "213.239.193.208"
	}

	nodePort := os.Getenv("ERGO_NODE_PORT")
	if nodePort == "" {
		nodePort = "9031"
	}

	address := fmt.Sprintf("%s:%s", nodeHost, nodePort)

	for {
		if err := runListener(address); err != nil {
			log.Printf("Error: %v, attempting to reconnect in 5 seconds...", err)
			time.Sleep(5 * time.Second)
		}
	}
}

func runListener(address string) error {
	version, err := ergonnection.ParseVersion("5.0.12")
	if err != nil {
		return fmt.Errorf("parsing version: %w", err)
	}

	peer, err := ergonnection.NewPeer(
		"ergoref",
		"ergo-mainnet-5.0.12",
		version,
		ergonnection.BasicFeatureSet,
	)
	if err != nil {
		return fmt.Errorf("creating peer: %w", err)
	}

	socket, err := ergonnection.Dial(address, peer, ergonnection.MainnetMagic)
	if err != nil {
		return fmt.Errorf("connecting to node: %w", err)
	}
	defer socket.Close()

	if err := socket.SendHandshake(); err != nil {
		return fmt.Errorf("sending handshake: %w", err)
	}

	if err := socket.AcceptHandshake(); err != nil {
		return fmt.Errorf("accepting handshake: %w", err)
	}

	peerInfo := socket.GetPeerInfo()
	log.Printf("Connected to peer: %s (%s) v%s", peerInfo.AgentName, peerInfo.PeerName, peerInfo.Version.String())

	if peerInfo.PublicAddress != nil {
		log.Printf("Peer public address: %s", peerInfo.PublicAddress.String())
	}

	log.Println("Listening for blocks and transactions...")

	for {
		msg, err := socket.AcceptMessage()
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			return fmt.Errorf("receiving message: %w", err)
		}

		switch m := msg.(type) {
		case ergonnection.Inv:
			handleInv(socket, m)
		case ergonnection.ModifierResponse:
			handleModifierResponse(m)
		}
	}
}

func handleInv(socket *ergonnection.Socket, inv ergonnection.Inv) {
	timestamp := hhmmss()

	switch inv.TypeId {
	case ergonnection.ModifierTypeTransaction:
		txIds := make([]string, len(inv.Elements))
		for i, elem := range inv.Elements {
			txIds[i] = hex.EncodeToString(elem)
		}
		fmt.Printf("[%s] Received ID(s) of transaction(s) in Inv message: %s\n",
			timestamp, strings.Join(txIds, ", "))

		for _, txId := range txIds {
			fmt.Printf("[%s] mempool: %s\n", timestamp, txId)
		}

		req := ergonnection.ModifierRequest{
			TypeId:   ergonnection.ModifierTypeTransaction,
			Elements: inv.Elements,
		}
		if err := socket.Send(req); err != nil {
			log.Printf("Error sending modifier request for transactions: %v", err)
		}

	case ergonnection.ModifierTypeHeader:
		headerIds := make([]string, len(inv.Elements))
		for i, elem := range inv.Elements {
			headerIds[i] = hex.EncodeToString(elem)
		}
		fmt.Printf("[%s] Received ID(s) of header(s) in Inv message: %s\n",
			timestamp, strings.Join(headerIds, ", "))

		for _, headerId := range headerIds {
			fmt.Printf("[%s] newBlock: %s\n", timestamp, headerId)
		}

		req := ergonnection.ModifierRequest{
			TypeId:   ergonnection.ModifierTypeHeader,
			Elements: inv.Elements,
		}
		if err := socket.Send(req); err != nil {
			log.Printf("Error sending modifier request for headers: %v", err)
		}
	}
}

func handleModifierResponse(resp ergonnection.ModifierResponse) {
	timestamp := hhmmss()

	for _, modifier := range resp.Modifiers {
		switch m := modifier.(type) {
		case *ergonnection.Header:
			headerId := hex.EncodeToString(m.ID())
			fmt.Printf("[%s] newHeight: %s height=%d\n", timestamp, headerId, m.Height)
		}
	}
}

func hhmmss() string {
	return time.Now().Format("15:04:05")
}
