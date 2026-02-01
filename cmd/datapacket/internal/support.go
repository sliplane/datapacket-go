package internal

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	datapacket "github.com/sliplane/datapacket-go"
	"github.com/spf13/cobra"
)

var supportCmd = &cobra.Command{
	Use:   "support",
	Short: "Manage support requests",
}

func init() {
	supportCmd.AddCommand(supportListCmd)
	supportCmd.AddCommand(supportGetCmd)
	supportCmd.AddCommand(supportCreateCmd)
	supportCmd.AddCommand(supportReplyCmd)

	supportListCmd.Flags().Int("page", 0, "page index")
	supportListCmd.Flags().Int("page-size", 20, "page size")
	supportListCmd.Flags().String("status", "", "filter by status (OPEN, CLOSED)")
	supportListCmd.Flags().StringSlice("category", nil, "filter by category")

	supportCreateCmd.Flags().String("subject", "", "subject type (required)")
	supportCreateCmd.Flags().String("priority", "NORMAL", "priority: NORMAL, HIGH, URGENT")
	supportCreateCmd.Flags().String("message", "", "message content (or use stdin)")
	supportCreateCmd.Flags().StringSlice("servers", nil, "related server names")
	supportCreateCmd.MarkFlagRequired("subject")
}

var supportListCmd = &cobra.Command{
	Use:   "list",
	Short: "List support requests",
	RunE:  runSupportList,
}

func runSupportList(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	input := &datapacket.PaginatedSupportRequestsInput{}

	if page, _ := cmd.Flags().GetInt("page"); page > 0 {
		input.PageIndex = page
	}
	if pageSize, _ := cmd.Flags().GetInt("page-size"); pageSize > 0 {
		input.PageSize = pageSize
	}

	filter := &datapacket.SupportRequestsInput{}
	hasFilter := false

	if status, _ := cmd.Flags().GetString("status"); status != "" {
		s := datapacket.SupportRequestStatus(strings.ToUpper(status))
		filter.Status = &s
		hasFilter = true
	}
	if categories, _ := cmd.Flags().GetStringSlice("category"); len(categories) > 0 {
		for _, c := range categories {
			filter.CategoriesIn = append(filter.CategoriesIn, datapacket.SupportRequestCategory(strings.ToUpper(c)))
		}
		hasFilter = true
	}

	if hasFilter {
		input.Filter = filter
	}

	requests, err := client.SupportRequests(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		headers := []string{"ID", "SUBJECT", "STATUS", "REPLIES", "LAST REPLY", "CREATED"}
		var rows [][]string
		for _, r := range requests {
			rows = append(rows, []string{
				fmt.Sprintf("%d", r.ID),
				r.Subject,
				string(r.Status),
				fmt.Sprintf("%d", r.NumberOfReplies),
				r.LastReplyAt.Format("2006-01-02 15:04"),
				r.CreatedAt.Format("2006-01-02"),
			})
		}
		printer.PrintTable(headers, rows)
		return nil
	}

	return printer.Print(requests)
}

var supportGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get support request details",
	Args:  cobra.ExactArgs(1),
	RunE:  runSupportGet,
}

func runSupportGet(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	var id int
	fmt.Sscanf(args[0], "%d", &id)

	request, err := client.SupportRequest(context.Background(), datapacket.SupportRequestInput{
		ID: id,
	})
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		fmt.Println("Support Request")
		fmt.Println("---------------")
		category := ""
		if request.Category != nil {
			category = string(*request.Category)
		}
		printer.PrintKeyValue([][2]string{
			{"ID", fmt.Sprintf("%d", request.ID)},
			{"Subject", request.Subject},
			{"Status", string(request.Status)},
			{"Category", category},
			{"From", fmt.Sprintf("%s <%s>", request.FullName, request.Email)},
			{"Created", request.CreatedAt.Format("2006-01-02 15:04")},
			{"Updated", request.UpdatedAt.Format("2006-01-02 15:04")},
			{"Replies", fmt.Sprintf("%d", request.NumberOfReplies)},
		})

		if len(request.Posts) > 0 {
			fmt.Println("\nMessages")
			fmt.Println("--------")
			for i, post := range request.Posts {
				if i > 0 {
					fmt.Println()
				}
				fmt.Printf("[%s] %s <%s> (%s):\n", post.CreatedAt.Format("2006-01-02 15:04"), post.FullName, post.Email, post.PostBy)
				fmt.Println(post.Contents)
			}
		}
		return nil
	}

	return printer.Print(request)
}

var supportCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a support request",
	Long: `Create a support request.

Subject types:
  HARDWARE_ISSUE, HARDWARE_OTHER
  NETWORK_ROUTING, NETWORK_BGP, NETWORK_ADDITIONAL_IPS, NETWORK_OTHER
  SALES_SERVER_ORDER, SALES_PRICING, SALES_BANDWIDTH_PLAN, SALES_OTHER,
  SALES_CANCELLATION, SALES_SERVER_UPGRADE`,
	RunE: runSupportCreate,
}

func runSupportCreate(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	subject, _ := cmd.Flags().GetString("subject")
	priority, _ := cmd.Flags().GetString("priority")
	message, _ := cmd.Flags().GetString("message")
	servers, _ := cmd.Flags().GetStringSlice("servers")

	if message == "" {
		fmt.Println("Enter message (end with Ctrl+D):")
		scanner := bufio.NewScanner(os.Stdin)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		message = strings.Join(lines, "\n")
	}

	if message == "" {
		return fmt.Errorf("message cannot be empty")
	}

	input := datapacket.CreateSupportRequestInput{
		Subject:  datapacket.SupportRequestSubject(strings.ToUpper(subject)),
		Priority: datapacket.SupportRequestPriority(strings.ToUpper(priority)),
		Message:  message,
	}

	if len(servers) > 0 {
		input.Servers = servers
	}

	_, err = client.CreateSupportRequest(context.Background(), input)
	if err != nil {
		return err
	}

	fmt.Println("Support request created successfully")
	return nil
}

var supportReplyCmd = &cobra.Command{
	Use:   "reply <id>",
	Short: "Reply to a support request",
	Args:  cobra.ExactArgs(1),
	RunE:  runSupportReply,
}

func init() {
	supportReplyCmd.Flags().String("message", "", "reply message (or use stdin)")
}

func runSupportReply(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	var id int
	fmt.Sscanf(args[0], "%d", &id)

	message, _ := cmd.Flags().GetString("message")

	if message == "" {
		fmt.Println("Enter reply (end with Ctrl+D):")
		scanner := bufio.NewScanner(os.Stdin)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		message = strings.Join(lines, "\n")
	}

	if message == "" {
		return fmt.Errorf("message cannot be empty")
	}

	_, err = client.SupportRequestReply(context.Background(), datapacket.SupportRequestReplyInput{
		ID:      id,
		Message: message,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Reply sent to support request #%d\n", id)
	return nil
}
