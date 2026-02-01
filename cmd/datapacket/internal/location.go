package internal

import (
	"context"

	"github.com/spf13/cobra"
)

var locationCmd = &cobra.Command{
	Use:   "location",
	Short: "Manage locations",
}

func init() {
	locationCmd.AddCommand(locationListCmd)
}

var locationListCmd = &cobra.Command{
	Use:   "list",
	Short: "List data center locations",
	RunE:  runLocationList,
}

func runLocationList(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	locations, err := client.Locations(context.Background())
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		headers := []string{"IDENTIFIER", "NAME", "SHORT", "REGION"}
		var rows [][]string
		for _, loc := range locations {
			rows = append(rows, []string{
				string(loc.Identifier),
				loc.Name,
				loc.Short,
				string(loc.Region),
			})
		}
		printer.PrintTable(headers, rows)
		return nil
	}

	return printer.Print(locations)
}
