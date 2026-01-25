package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/sliplane/datapacket-go"
)

func main() {
	apiKey := os.Getenv("DATAPACKET_API_KEY")
	if apiKey == "" {
		log.Fatal("DATAPACKET_API_KEY required")
	}

	client := datapacket.New(apiKey)
	ctx := context.Background()

	// Get account info
	account, err := client.Account(ctx)
	if err != nil {
		log.Fatalf("account: %v", err)
	}
	fmt.Printf("Account: %s (%s)\n", *account.Name, account.Email)

	fmt.Println("\nServers:")
	for server, err := range client.ServerIterator(ctx, nil) {
		if err != nil {
			log.Fatalf("servers: %v", err)
		}
		fmt.Printf("  - %s (%s) %s\n", server.Name, server.Location.Name, server.StatusV2)
	}

	server, err := client.Server(ctx, datapacket.ServerInput{Name: ptr("DP-12345")})
	if err != nil {
		if apiErr, ok := err.(datapacket.APIError); ok && apiErr.IsNotFound() {
			fmt.Println("\nServer DP-12345 not found")
		} else {
			log.Fatalf("server: %v", err)
		}
	} else {
		fmt.Printf("\nServer: %s at %s\n", server.Name, server.Location.Name)
	}

	configs, err := client.ProvisioningConfigurations(ctx, &datapacket.ProvisioningConfigurationsInput{
		LocationIdentifierIn: []datapacket.LocationIdentifier{datapacket.LocationFrankfurt},
		Memory:               &datapacket.IntRange{Min: ptr(64)},
		StockCount:           &datapacket.IntRange{Min: ptr(1)},
	})
	if err != nil {
		log.Fatalf("configurations: %v", err)
	}
	fmt.Printf("\nConfigurations in Frankfurt (64GB+ RAM, in stock): %d\n", len(configs))
	for _, cfg := range configs[:min(5, len(configs))] {
		fmt.Printf("  - %s: %d GB RAM, %s/month\n", cfg.Cpus[0].Name, cfg.Memory, cfg.MonthlyHwPrice.Amount)
	}

	osList, err := client.OperatingSystems(ctx)
	if err != nil {
		log.Fatalf("operating systems: %v", err)
	}
	fmt.Printf("\nOperating systems: %d\n", len(osList))
	for _, os := range osList[:min(5, len(osList))] {
		fmt.Printf("  - %s (%s)\n", os.Name, os.OsImageID)
	}
}

func ptr[T any](v T) *T {
	return &v
}
