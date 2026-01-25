# Unofficial DataPacket Go SDK

[![Go Reference](https://pkg.go.dev/badge/sliplane.io/datapacket.svg)](https://pkg.go.dev/sliplane.io/datapacket)

Go client for the [DataPacket API](https://api.datapacket.com/).

## Installation

```bash
go get sliplane.io/datapacket
```

## Usage

```go
client := datapacket.New("your-api-key")
ctx := context.Background()

// Get account info
account, err := client.Account(ctx)

// List all servers
for server, err := range client.ServerIterator(ctx, nil) {
    fmt.Printf("%s (%s)\n", server.Name, server.Location.Name)
}

// Error handling
server, err := client.Server(ctx, datapacket.ServerInput{Name: ptr("DP-99999")})
if apiErr, ok := err.(datapacket.APIError); ok && apiErr.IsNotFound() {
    // handle not found
}
```

## License

MIT
