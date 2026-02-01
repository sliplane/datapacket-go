package internal

import (
	"context"
	"fmt"

	datapacket "github.com/sliplane/datapacket-go"
	"github.com/spf13/cobra"
)

var dnsCmd = &cobra.Command{
	Use:   "dns",
	Short: "Manage reverse DNS records",
}

func init() {
	dnsCmd.AddCommand(dnsGetCmd)
	dnsCmd.AddCommand(dnsSetCmd)
}

var dnsGetCmd = &cobra.Command{
	Use:   "get <ip>",
	Short: "Get reverse DNS record for an IP",
	Args:  cobra.ExactArgs(1),
	RunE:  runDnsGet,
}

func runDnsGet(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	record, err := client.ReverseDnsRecord(context.Background(), datapacket.ReverseDnsRecordInput{
		IP: args[0],
	})
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		hostname := "(not set)"
		if record.Hostname != nil {
			hostname = *record.Hostname
		}
		printer.PrintKeyValue([][2]string{
			{"IP", record.IP.IP},
			{"CIDR", record.IP.CIDR},
			{"Type", string(record.IP.Type)},
			{"Hostname", hostname},
		})
		return nil
	}

	return printer.Print(record)
}

var dnsSetCmd = &cobra.Command{
	Use:   "set <ip> [hostname]",
	Short: "Set or clear reverse DNS record",
	Long:  "Set reverse DNS hostname for an IP. Omit hostname to clear the record.",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runDnsSet,
}

func runDnsSet(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	input := datapacket.SetReverseDnsRecordInput{
		IP: args[0],
	}

	if len(args) > 1 {
		hostname := args[1]
		input.Hostname = &hostname
	}

	ip, err := client.SetReverseDnsRecord(context.Background(), input)
	if err != nil {
		return err
	}

	if len(args) > 1 {
		fmt.Printf("Reverse DNS for %s set to: %s\n", ip.IP, args[1])
	} else {
		fmt.Printf("Reverse DNS for %s cleared\n", ip.IP)
	}
	return nil
}
