package internal

import (
	"context"
	"fmt"

	datapacket "github.com/sliplane/datapacket-go"
	"github.com/spf13/cobra"
)

var invoiceCmd = &cobra.Command{
	Use:   "invoice",
	Short: "Manage invoices",
}

func init() {
	invoiceCmd.AddCommand(invoiceListCmd)
	invoiceCmd.AddCommand(invoiceGetCmd)

	invoiceListCmd.Flags().Int("page", 0, "page index")
	invoiceListCmd.Flags().Int("page-size", 20, "page size")
	invoiceListCmd.Flags().StringSlice("status", nil, "filter by payment status (PAID, NOT_PAID, PAST_DUE)")
}

var invoiceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List invoices",
	RunE:  runInvoiceList,
}

func runInvoiceList(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	input := &datapacket.PaginatedInvoicesInput{}

	if page, _ := cmd.Flags().GetInt("page"); page > 0 {
		input.PageIndex = page
	}
	if pageSize, _ := cmd.Flags().GetInt("page-size"); pageSize > 0 {
		input.PageSize = pageSize
	}

	if statuses, _ := cmd.Flags().GetStringSlice("status"); len(statuses) > 0 {
		filter := &datapacket.InvoicesInput{}
		for _, s := range statuses {
			filter.PaymentStatusIn = append(filter.PaymentStatusIn, datapacket.PaymentStatus(s))
		}
		input.Filter = filter
	}

	resp, err := client.Invoices(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		headers := []string{"NUMBER", "PERIOD", "TOTAL", "STATUS", "DUE DATE"}
		var rows [][]string
		for _, inv := range resp.Entries {
			status := ""
			if inv.Payment != nil {
				status = string(inv.Payment.Status)
			}
			rows = append(rows, []string{
				inv.InvoiceNumber,
				fmt.Sprintf("%s - %s", inv.Period.From.Format("2006-01-02"), inv.Period.To.Format("2006-01-02")),
				fmt.Sprintf("%.2f %s", inv.Total, inv.Currency),
				status,
				inv.DueDate.Format("2006-01-02"),
			})
		}
		printer.PrintTable(headers, rows)
		if !resp.IsLastPage {
			fmt.Printf("\nPage %d of %d (%d total invoices)\n", resp.CurrentPageIndex+1, resp.PageCount, resp.EntriesTotalCount)
		}
		return nil
	}

	return printer.Print(resp)
}

var invoiceGetCmd = &cobra.Command{
	Use:   "get <number>",
	Short: "Get invoice details",
	Args:  cobra.ExactArgs(1),
	RunE:  runInvoiceGet,
}

func runInvoiceGet(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	invoice, err := client.Invoice(context.Background(), datapacket.InvoiceInput{
		InvoiceNumber: args[0],
	})
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		fmt.Println("Invoice Information")
		fmt.Println("-------------------")
		status := ""
		method := ""
		paidOn := ""
		if invoice.Payment != nil {
			status = string(invoice.Payment.Status)
			if invoice.Payment.Method != nil {
				method = string(*invoice.Payment.Method)
			}
			if invoice.Payment.PaidOn != nil {
				paidOn = invoice.Payment.PaidOn.Format("2006-01-02")
			}
		}
		printer.PrintKeyValue([][2]string{
			{"Invoice Number", invoice.InvoiceNumber},
			{"Period", fmt.Sprintf("%s - %s", invoice.Period.From.Format("2006-01-02"), invoice.Period.To.Format("2006-01-02"))},
			{"Created", invoice.CreatedAt.Format("2006-01-02")},
			{"Due Date", invoice.DueDate.Format("2006-01-02")},
			{"Payment Status", status},
			{"Payment Method", method},
			{"Paid On", paidOn},
		})

		fmt.Println("\nLine Items")
		fmt.Println("----------")
		headers := []string{"DESCRIPTION", "QTY", "UNIT PRICE", "AMOUNT", "TYPE"}
		var rows [][]string
		for _, item := range invoice.InvoiceItems {
			itemType := ""
			if item.Type != nil {
				itemType = string(*item.Type)
			}
			rows = append(rows, []string{
				item.Description,
				fmt.Sprintf("%.2f", item.Quantity),
				fmt.Sprintf("%.2f", item.UnitPrice),
				fmt.Sprintf("%.2f", item.Amount),
				itemType,
			})
		}
		printer.PrintTable(headers, rows)

		fmt.Println("\nTotals")
		fmt.Println("------")
		printer.PrintKeyValue([][2]string{
			{"Subtotal", fmt.Sprintf("%.2f %s", invoice.Subtotal, invoice.Currency)},
			{"VAT", fmt.Sprintf("%.2f %s", invoice.TotalVat, invoice.Currency)},
			{"Total", fmt.Sprintf("%.2f %s", invoice.Total, invoice.Currency)},
		})
		return nil
	}

	return printer.Print(invoice)
}
