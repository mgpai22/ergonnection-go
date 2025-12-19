# ergonnection-go

A Go implementation of the Ergo blockchain P2P protocol. This library allows you to connect directly to Ergo nodes and communicate using the native peer-to-peer protocol, enabling real-time block and transaction monitoring, peer discovery, and low-level blockchain interactions.

## Features

- **Direct P2P Connection**: Connect to Ergo nodes without going through the REST API
- **Real-time Events**: Listen for new blocks, transactions, and other network events as they happen
- **Full Protocol Support**: Handshake, inventory messages, modifier requests/responses, peer discovery
- **Mainnet & Testnet**: Support for both networks via magic bytes
- **Transaction & Header Parsing**: Full deserialization of Ergo transactions and block headers
- **ErgoTree Support**: Parse and validate ErgoTree scripts with ergo-lib-go integration

## Installation

```bash
go get github.com/mgpai22/ergonnection-go
```

## Quick Start

### Basic Connection

```go
package main

import (
    "fmt"
    "log"

    ergonnection "github.com/mgpai22/ergonnection-go"
)

func main() {
    // Create peer identity
    version, _ := ergonnection.ParseVersion("5.0.12")
    peer, _ := ergonnection.NewPeer(
        "my-agent",           // Agent name
        "my-ergo-client",     // Peer name
        version,
        ergonnection.BasicFeatureSet,
    )

    // Connect to a node (P2P port, typically 9030 for mainnet)
    socket, err := ergonnection.Dial("node.example.com:9030", peer, ergonnection.MainnetMagic)
    if err != nil {
        log.Fatal(err)
    }
    defer socket.Close()

    // Perform handshake
    if err := socket.SendHandshake(); err != nil {
        log.Fatal(err)
    }
    if err := socket.AcceptHandshake(); err != nil {
        log.Fatal(err)
    }

    // Get connected peer info
    peerInfo := socket.GetPeerInfo()
    fmt.Printf("Connected to: %s v%s\n", peerInfo.PeerName, peerInfo.Version)
}
```

### Listening for New Blocks and Transactions

```go
package main

import (
    "encoding/hex"
    "fmt"
    "log"
    "time"

    ergonnection "github.com/mgpai22/ergonnection-go"
)

func main() {
    version, _ := ergonnection.ParseVersion("5.0.12")
    peer, _ := ergonnection.NewPeer(
        "block-listener",
        "ergo-mainnet-5.0.12",
        version,
        ergonnection.BasicFeatureSet,
    )

    socket, err := ergonnection.Dial("213.239.193.208:9030", peer, ergonnection.MainnetMagic)
    if err != nil {
        log.Fatal(err)
    }
    defer socket.Close()

    socket.SendHandshake()
    socket.AcceptHandshake()

    fmt.Println("Listening for blocks and transactions...")

    for {
        msg, err := socket.AcceptMessage()
        if err != nil {
            log.Printf("Error: %v", err)
            break
        }

        switch m := msg.(type) {
        case ergonnection.Inv:
            handleInventory(socket, m)
        case ergonnection.ModifierResponse:
            handleModifierResponse(m)
        }
    }
}

func handleInventory(socket *ergonnection.Socket, inv ergonnection.Inv) {
    switch inv.TypeId {
    case ergonnection.ModifierTypeTransaction:
        for _, elem := range inv.Elements {
            fmt.Printf("[TX] %s\n", hex.EncodeToString(elem))
        }
        // Request full transaction data
        socket.Send(ergonnection.ModifierRequest{
            TypeId:   ergonnection.ModifierTypeTransaction,
            Elements: inv.Elements,
        })

    case ergonnection.ModifierTypeHeader:
        for _, elem := range inv.Elements {
            fmt.Printf("[BLOCK] %s\n", hex.EncodeToString(elem))
        }
        // Request full header data
        socket.Send(ergonnection.ModifierRequest{
            TypeId:   ergonnection.ModifierTypeHeader,
            Elements: inv.Elements,
        })
    }
}

func handleModifierResponse(resp ergonnection.ModifierResponse) {
    for _, modifier := range resp.Modifiers {
        switch m := modifier.(type) {
        case *ergonnection.Header:
            fmt.Printf("[HEADER] Height: %d, ID: %s\n", 
                m.Height, hex.EncodeToString(m.ID()))
        case *ergonnection.ErgoTransaction:
            fmt.Printf("[TRANSACTION] ID: %s, Inputs: %d, Outputs: %d\n",
                hex.EncodeToString(m.ID()), len(m.Inputs), len(m.OutputCandidates))
        }
    }
}
```

## Core Types

### Socket

The main connection type for communicating with Ergo nodes.

```go
// Create a new connection
socket, err := ergonnection.Dial(address, peer, networkMagic)

// Send a message
socket.Send(message)

// Receive a message (blocking)
msg, err := socket.AcceptMessage()

// Get peer info after handshake
peerInfo := socket.GetPeerInfo()

// Close the connection
socket.Close()
```

### Peer

Represents identity information for P2P connections.

```go
peer, err := ergonnection.NewPeer(
    agentName,    // Your agent identifier
    peerName,     // Your peer name
    version,      // Protocol version
    features,     // Feature set (use BasicFeatureSet)
)
```

### Version

Semantic versioning for the protocol.

```go
version, err := ergonnection.ParseVersion("5.0.12")
fmt.Println(version.String()) // "5.0.12"
```

### Network Magic

Network identifiers for mainnet and testnet:

```go
ergonnection.MainnetMagic // []byte{1, 0, 2, 4}
ergonnection.TestnetMagic // []byte{2, 0, 2, 3}
```

## Message Types

### Inv (Inventory)

Announces new modifiers (transactions, headers) to peers.

```go
type Inv struct {
    TypeId   int      // ModifierTypeTransaction (2) or ModifierTypeHeader (101)
    Elements [][]byte // 32-byte modifier IDs
}
```

### ModifierRequest

Request full modifier data by ID.

```go
type ModifierRequest struct {
    TypeId   int      // Type of modifiers to request
    Elements [][]byte // 32-byte modifier IDs
}
```

### ModifierResponse

Response containing full modifier data.

```go
type ModifierResponse struct {
    TypeId    int
    Modifiers []Modifier // Header, ErgoTransaction, or UnknownModifier
}
```

### GetPeers / Peers

Peer discovery messages.

```go
// Request peers
socket.Send(ergonnection.GetPeers{})

// Handle response
case ergonnection.Peers:
    for _, peer := range m.PeerList {
        fmt.Printf("Peer: %s\n", peer.PublicAddress)
    }
```

### SyncInfo

Synchronization information (old and new formats supported).

```go
type SyncInfoOld struct {
    LastHeaderIDs [][]byte
}

type SyncInfoNew struct {
    Headers []*Header
}
```

## Modifier Types

### Header

Block header containing proof-of-work solution.

```go
type Header struct {
    HeaderVersion    byte
    ParentId         []byte
    AdProofsRoot     []byte
    StateRoot        []byte
    TransactionsRoot []byte
    Timestamp        uint64
    NBits            uint32
    Height           int
    ExtensionHash    []byte
    Votes            []byte
    PowSolution      *AutolykosSolution
}
```

### ErgoTransaction

Full transaction with inputs and outputs.

```go
type ErgoTransaction struct {
    Inputs           []Input
    DataInputs       []DataInput
    OutputCandidates []ErgoBoxCandidate
}

type ErgoBoxCandidate struct {
    Value               uint64            // nanoERG amount
    ErgoTree            []byte            // Contract script
    CreationHeight      int
    Tokens              map[TokenId]uint64
    AdditionalRegisters map[int][]byte    // R4-R9
}
```

## Non-Blocking Message Listener

For applications that need to handle messages asynchronously:

```go
listener := socket.Listen()

listener.All(func(msg ergonnection.Message) {
    switch m := msg.(type) {
    case ergonnection.Inv:
        // Handle inventory
    case ergonnection.ModifierResponse:
        // Handle modifier response
    }
})

// Later, stop the listener
listener.Stop()
```

## CLI Application

The library includes a CLI application for monitoring:

```bash
# Build
go build -o ergonnection ./cmd/ergonnection

# Run with default config
./ergonnection

# Run with custom config
./ergonnection -config /path/to/config.yaml

# Show version
./ergonnection -version
```

### Configuration File

```yaml
node:
  host: "127.0.0.1"
  port: 9030
  network: "mainnet"  # or "testnet"

peer:
  agent_name: "my-client"
  peer_name: "my-ergo-client"
  version: "5.0.24"

logging:
  level: "info"
  file: ""              # stdout only; or path for file logging
  max_size_mb: 100
  max_backups: 3
  max_age_days: 28
  compress: true
```

## ErgoTree Utilities

Parse and validate ErgoTree scripts:

```go
// Parse ErgoTree from bytes
treeBytes, consumed, err := ergonnection.ParseErgoTreeFromBytes(data)

// Validate an ErgoTree
err := ergonnection.ValidateErgoTree(treeBytes)

// Convert ErgoTree to address
address, err := ergonnection.ErgoTreeToAddress(treeBytes, true) // true for mainnet
```

## VLQ Encoding

The library provides VLQ (Variable Length Quantity) encoding utilities used in the Ergo protocol:

```go
// Reader
reader := ergonnection.NewVLQReader(r)
value, err := reader.ReadUnsignedInt()
data, err := reader.ReadNFully(32)

// Writer
writer := ergonnection.NewVLQWriter(w)
writer.WriteUnsignedInt(value)
writer.Write(data)

// ZigZag encoding for signed integers
encoded := ergonnection.EncodeZigZagInt(signedValue)
decoded := ergonnection.DecodeZigZagInt(encodedValue)
```

## Example: Event Monitor

See the complete example in `examples/events/main.go`:

```bash
# Run the event monitor
ERGO_NODE_HOST=213.239.193.208 ERGO_NODE_PORT=9030 go run ./examples/events/
```

Output:
```
2024/01/15 10:30:45 Connected to peer: ergo-mainnet (ergo-mainnet-5.0.24) v5.0.24
2024/01/15 10:30:45 Listening for blocks and transactions...
[10:30:52] Received ID(s) of transaction(s) in Inv message: abc123...
[10:30:52] mempool: abc123...
[10:31:15] Received ID(s) of header(s) in Inv message: def456...
[10:31:15] newBlock: def456...
[10:31:15] newHeight: def456... height=1234567
```

## Error Handling

Common errors you may encounter:

```go
ergonnection.ErrInvalidMagic     // Wrong network magic bytes
ergonnection.ErrMagicLength      // Magic must be 4 bytes
ergonnection.ErrUnsupportedMessage // Unknown message code
ergonnection.ErrUnsupportedModifier // Unknown modifier type
ergonnection.ErrInvalidVersion   // Cannot parse version string
ergonnection.ErrStringTooLong    // Peer name/agent > 255 chars
```

## Reconnection Pattern

Handle disconnections gracefully:

```go
for {
    err := runConnection()
    if err != nil {
        log.Printf("Disconnected: %v, reconnecting in 5s...", err)
        time.Sleep(5 * time.Second)
    }
}
```

## Dependencies

- `golang.org/x/crypto` - Blake2b hashing
- `github.com/sigmaspace-io/ergo-lib-go` - ErgoTree validation
- `go.uber.org/zap` - Structured logging (CLI only)
- `gopkg.in/yaml.v3` - Configuration parsing (CLI only)

## Contributing

Contributions are welcome! Please ensure tests pass:

```bash
make test
make lint
```

## License

MIT License

## Acknowledgments

This is a Go port of [ergonnection](https://github.com/Satergo/ergonnection) (Java) by Satergo.

