package internal

import (
	"fmt"

	datapacket "github.com/sliplane/datapacket-go"
)

func newClient() (*datapacket.Client, error) {
	apiKey := getAPIKey()
	if apiKey == "" {
		return nil, fmt.Errorf("API key required. Set via --api-key, DATAPACKET_API_KEY, or config file")
	}

	var opts []datapacket.Option
	if ep := getEndpoint(); ep != "" {
		opts = append(opts, datapacket.WithEndpoint(ep))
	}

	return datapacket.New(apiKey, opts...), nil
}
