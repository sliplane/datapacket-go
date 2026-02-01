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

var scriptCmd = &cobra.Command{
	Use:   "script",
	Short: "Manage post-install scripts",
}

func init() {
	scriptCmd.AddCommand(scriptListCmd)
	scriptCmd.AddCommand(scriptCreateCmd)
	scriptCmd.AddCommand(scriptUpdateCmd)
	scriptCmd.AddCommand(scriptDeleteCmd)

	scriptListCmd.Flags().Int("page", 0, "page index")
	scriptListCmd.Flags().Int("page-size", 20, "page size")

	scriptCreateCmd.Flags().String("name", "", "script name (required)")
	scriptCreateCmd.Flags().String("file", "", "file containing script content")
	scriptCreateCmd.Flags().Bool("auto-select", false, "auto-select script for new servers")
	scriptCreateCmd.MarkFlagRequired("name")

	scriptUpdateCmd.Flags().String("name", "", "new script name")
	scriptUpdateCmd.Flags().String("file", "", "file containing new script content")
	scriptUpdateCmd.Flags().Bool("auto-select", false, "auto-select script for new servers")
	scriptUpdateCmd.Flags().Bool("no-auto-select", false, "disable auto-select")
}

var scriptListCmd = &cobra.Command{
	Use:   "list",
	Short: "List post-install scripts",
	RunE:  runScriptList,
}

func runScriptList(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	input := &datapacket.PaginatedPostInstallScriptsInput{}

	if page, _ := cmd.Flags().GetInt("page"); page > 0 {
		input.PageIndex = page
	}
	if pageSize, _ := cmd.Flags().GetInt("page-size"); pageSize > 0 {
		input.PageSize = pageSize
	}

	resp, err := client.PostInstallScripts(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		headers := []string{"ID", "NAME", "AUTO-SELECT", "CREATED", "UPDATED"}
		var rows [][]string
		for _, s := range resp.Entries {
			rows = append(rows, []string{
				s.ID,
				s.Name,
				boolStr(s.IsAutoSelected),
				s.CreatedAt.Format("2006-01-02"),
				s.UpdatedAt.Format("2006-01-02"),
			})
		}
		printer.PrintTable(headers, rows)
		if !resp.IsLastPage {
			fmt.Printf("\nPage %d of %d (%d total scripts)\n", resp.CurrentPageIndex+1, resp.PageCount, resp.EntriesTotalCount)
		}
		return nil
	}

	return printer.Print(resp)
}

var scriptCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a post-install script",
	RunE:  runScriptCreate,
}

func runScriptCreate(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	name, _ := cmd.Flags().GetString("name")
	file, _ := cmd.Flags().GetString("file")
	autoSelect, _ := cmd.Flags().GetBool("auto-select")

	var content string
	if file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("reading file: %w", err)
		}
		content = string(data)
	} else {
		fmt.Println("Enter script content (end with Ctrl+D):")
		scanner := bufio.NewScanner(os.Stdin)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		content = strings.Join(lines, "\n")
	}

	if content == "" {
		return fmt.Errorf("script content cannot be empty")
	}

	input := datapacket.CreatePostInstallScriptInput{
		Name:    name,
		Content: content,
	}
	if autoSelect {
		input.IsAutoSelected = &autoSelect
	}

	script, err := client.CreatePostInstallScript(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		fmt.Printf("Script created: %s (ID: %s)\n", script.Name, script.ID)
		return nil
	}

	return printer.Print(script)
}

var scriptUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a post-install script",
	Args:  cobra.ExactArgs(1),
	RunE:  runScriptUpdate,
}

func runScriptUpdate(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	id := args[0]
	input := datapacket.UpdatePostInstallScriptInput{ID: id}

	if name, _ := cmd.Flags().GetString("name"); name != "" {
		input.Name = &name
	}

	if file, _ := cmd.Flags().GetString("file"); file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("reading file: %w", err)
		}
		content := string(data)
		input.Content = &content
	}

	autoSelect, _ := cmd.Flags().GetBool("auto-select")
	noAutoSelect, _ := cmd.Flags().GetBool("no-auto-select")
	if autoSelect {
		t := true
		input.IsAutoSelected = &t
	} else if noAutoSelect {
		f := false
		input.IsAutoSelected = &f
	}

	script, err := client.UpdatePostInstallScript(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		fmt.Printf("Script updated: %s (ID: %s)\n", script.Name, script.ID)
		return nil
	}

	return printer.Print(script)
}

var scriptDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a post-install script",
	Args:  cobra.ExactArgs(1),
	RunE:  runScriptDelete,
}

func runScriptDelete(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	id := args[0]

	_, err = client.DeletePostInstallScript(context.Background(), datapacket.DeletePostInstallScriptInput{
		ID: id,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Script deleted: %s\n", id)
	return nil
}
