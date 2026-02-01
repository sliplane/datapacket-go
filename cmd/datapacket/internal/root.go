package internal

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	cfgFile   string
	apiKey    string
	endpoint  string
	output    string
	noHeaders bool
	version   = "dev"
)

func SetVersion(v string) {
	version = v
}

var rootCmd = &cobra.Command{
	Use:   "datapacket",
	Short: "DataPacket CLI - manage bare metal servers",
	Long:  `A command-line interface for the DataPacket bare metal cloud platform.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return initConfig()
	},
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default $HOME/.datapacket.yaml)")
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "API key")
	rootCmd.PersistentFlags().StringVar(&endpoint, "endpoint", "", "API endpoint")
	rootCmd.PersistentFlags().StringVarP(&output, "output", "o", "table", "output format: table, json, yaml")
	rootCmd.PersistentFlags().BoolVar(&noHeaders, "no-headers", false, "omit table headers")

	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(completionCmd)
	rootCmd.AddCommand(accountCmd)
	rootCmd.AddCommand(serverCmd)
	rootCmd.AddCommand(locationCmd)
	rootCmd.AddCommand(osCmd)
	rootCmd.AddCommand(provisioningCmd)
	rootCmd.AddCommand(invoiceCmd)
	rootCmd.AddCommand(subscriptionCmd)
	rootCmd.AddCommand(trafficCmd)
	rootCmd.AddCommand(scriptCmd)
	rootCmd.AddCommand(dnsCmd)
	rootCmd.AddCommand(supportCmd)
}

func Execute() error {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return err
	}
	return nil
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("datapacket %s\n", version)
	},
}

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for your shell.

To load completions:

Bash:
  $ source <(datapacket completion bash)
  # To load completions for each session, execute once:
  # Linux:
  $ datapacket completion bash > /etc/bash_completion.d/datapacket
  # macOS:
  $ datapacket completion bash > $(brew --prefix)/etc/bash_completion.d/datapacket

Zsh:
  $ source <(datapacket completion zsh)
  # To load completions for each session, execute once:
  $ datapacket completion zsh > "${fpath[1]}/_datapacket"

Fish:
  $ datapacket completion fish | source
  # To load completions for each session, execute once:
  $ datapacket completion fish > ~/.config/fish/completions/datapacket.fish

PowerShell:
  PS> datapacket completion powershell | Out-String | Invoke-Expression
  # To load completions for each session, execute once:
  PS> datapacket completion powershell > datapacket.ps1
  # and source this file from your PowerShell profile.
`,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	DisableFlagsInUseLine: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			return rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			return rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			return rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
		}
		return nil
	},
}
