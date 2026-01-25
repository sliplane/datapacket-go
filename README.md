# Unofficial DataPacket Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/sliplane/datapacket-go.svg)](https://pkg.go.dev/github.com/sliplane/datapacket-go)

Go client for the [DataPacket API](https://api.datapacket.com/).

## Installation

```bash
go get github.com/sliplane/datapacket-go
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
