package internal

import (
	"context"

	"github.com/spf13/cobra"
)

var osCmd = &cobra.Command{
	Use:   "os",
	Short: "Manage operating systems",
}

func init() {
	osCmd.AddCommand(osListCmd)
}

var osListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available operating systems",
	RunE:  runOsList,
}

func runOsList(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	operatingSystems, err := client.OperatingSystems(context.Background())
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		headers := []string{"IMAGE ID", "NAME"}
		var rows [][]string
		for _, os := range operatingSystems {
			rows = append(rows, []string{os.OsImageID, os.Name})
		}
		printer.PrintTable(headers, rows)
		return nil
	}

	return printer.Print(operatingSystems)
}
