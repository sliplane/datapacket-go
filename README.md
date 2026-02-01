# Unofficial DataPacket Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/sliplane/datapacket-go.svg)](https://pkg.go.dev/github.com/sliplane/datapacket-go)

Go SDK and CLI for the [DataPacket API](https://api.datapacket.com/).

## CLI

### Install

```bash
go install github.com/sliplane/datapacket-go/cmd/datapacket@latest
```

### Configure

```bash
# Option 1: Environment variable
export DATAPACKET_API_KEY="your-api-key"

# Option 2: Config file (~/.datapacket.yaml)
echo "api_key: your-api-key" > ~/.datapacket.yaml
```

### Usage

```bash
datapacket account                      # Show account info
datapacket server list                  # List servers
datapacket server get <name>            # Server details
datapacket server power on <name>       # Power on server
datapacket location list                # List data centers
datapacket os list                      # List operating systems
datapacket provisioning search          # Search available configs
datapacket invoice list                 # List invoices
datapacket dns get <ip>                 # Get reverse DNS
datapacket dns set <ip> <hostname>      # Set reverse DNS
```

Output formats: `--output table|json|yaml`

Shell completion: `datapacket completion bash|zsh|fish`

## SDK

### Install

```bash
go get github.com/sliplane/datapacket-go
```

### Usage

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
