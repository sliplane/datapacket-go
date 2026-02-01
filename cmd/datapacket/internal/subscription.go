package internal

import (
	"context"
	"fmt"

	datapacket "github.com/sliplane/datapacket-go"
	"github.com/spf13/cobra"
)

var subscriptionCmd = &cobra.Command{
	Use:   "subscription",
	Short: "Manage subscriptions",
}

func init() {
	subscriptionCmd.AddCommand(subscriptionListCmd)
	subscriptionCmd.AddCommand(subscriptionGetCmd)

	subscriptionListCmd.Flags().Int("page", 0, "page index")
	subscriptionListCmd.Flags().Int("page-size", 20, "page size")
	subscriptionListCmd.Flags().StringSlice("type", nil, "filter by type (PREPAID, POSTPAID, TRIAL)")
}

var subscriptionListCmd = &cobra.Command{
	Use:   "list",
	Short: "List subscriptions",
	RunE:  runSubscriptionList,
}

func runSubscriptionList(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	input := &datapacket.PaginatedSubscriptionsInput{}

	if page, _ := cmd.Flags().GetInt("page"); page > 0 {
		input.PageIndex = page
	}
	if pageSize, _ := cmd.Flags().GetInt("page-size"); pageSize > 0 {
		input.PageSize = pageSize
	}

	if types, _ := cmd.Flags().GetStringSlice("type"); len(types) > 0 {
		filter := &datapacket.SubscriptionsInput{}
		for _, t := range types {
			filter.TypeIn = append(filter.TypeIn, datapacket.SubscriptionType(t))
		}
		input.Filter = filter
	}

	resp, err := client.Subscriptions(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		headers := []string{"NAME", "TYPE", "SUBTOTAL", "BILLING CYCLE", "CREATED"}
		var rows [][]string
		for _, sub := range resp.Entries {
			cycle := ""
			if sub.BillingCycle != nil {
				cycle = fmt.Sprintf("%d %s", sub.BillingCycle.Quantity, sub.BillingCycle.Unit)
			}
			rows = append(rows, []string{
				sub.Name,
				string(sub.Type),
				fmt.Sprintf("%.2f %s", sub.Subtotal, sub.Currency),
				cycle,
				sub.CreatedAt.Format("2006-01-02"),
			})
		}
		printer.PrintTable(headers, rows)
		if !resp.IsLastPage {
			fmt.Printf("\nPage %d of %d (%d total subscriptions)\n", resp.CurrentPageIndex+1, resp.PageCount, resp.EntriesTotalCount)
		}
		return nil
	}

	return printer.Print(resp)
}

var subscriptionGetCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Get subscription details",
	Args:  cobra.ExactArgs(1),
	RunE:  runSubscriptionGet,
}

func runSubscriptionGet(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	subscription, err := client.Subscription(context.Background(), datapacket.SubscriptionInput{
		Name: args[0],
	})
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		fmt.Println("Subscription Information")
		fmt.Println("------------------------")
		cycle := ""
		if subscription.BillingCycle != nil {
			cycle = fmt.Sprintf("%d %s (start day: %d)", subscription.BillingCycle.Quantity, subscription.BillingCycle.Unit, subscription.BillingCycle.Start)
		}
		printer.PrintKeyValue([][2]string{
			{"Name", subscription.Name},
			{"Type", string(subscription.Type)},
			{"Subtotal", fmt.Sprintf("%.2f %s", subscription.Subtotal, subscription.Currency)},
			{"Billing Cycle", cycle},
			{"Created", subscription.CreatedAt.Format("2006-01-02")},
		})

		if len(subscription.SubscriptionItems) > 0 {
			fmt.Println("\nItems")
			fmt.Println("-----")
			headers := []string{"DESCRIPTION", "PRICE", "TYPE"}
			var rows [][]string
			for _, item := range subscription.SubscriptionItems {
				desc := ""
				if item.Description != nil {
					desc = *item.Description
				}
				rows = append(rows, []string{
					desc,
					fmt.Sprintf("%.2f %s", item.Price, item.Currency),
					string(item.Type),
				})
			}
			printer.PrintTable(headers, rows)
		}
		return nil
	}

	return printer.Print(subscription)
}
