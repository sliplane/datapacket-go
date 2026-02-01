package internal

import (
	"context"

	"github.com/spf13/cobra"
)

var accountCmd = &cobra.Command{
	Use:   "account",
	Short: "Show account information",
	RunE:  runAccount,
}

func runAccount(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	account, err := client.Account(context.Background())
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		printer.PrintKeyValue([][2]string{
			{"Name", strPtr(account.Name)},
			{"Email", account.Email},
			{"Hostname", strPtr(account.Hostname)},
			{"Created", account.CreatedAt.Format("2006-01-02")},
		})
		return nil
	}

	return printer.Print(account)
}
