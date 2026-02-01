package internal

import (
	"context"
	"fmt"
	"strings"

	datapacket "github.com/sliplane/datapacket-go"
	"github.com/spf13/cobra"
)

var provisioningCmd = &cobra.Command{
	Use:   "provisioning",
	Short: "Search provisioning configurations",
}

func init() {
	provisioningCmd.AddCommand(provisioningSearchCmd)

	provisioningSearchCmd.Flags().StringSlice("location", nil, "filter by location identifiers")
	provisioningSearchCmd.Flags().StringSlice("region", nil, "filter by regions (EU, NA, AP, etc)")
	provisioningSearchCmd.Flags().StringSlice("cpu", nil, "filter by CPU names")
	provisioningSearchCmd.Flags().Int("min-cores", 0, "minimum CPU cores")
	provisioningSearchCmd.Flags().Int("max-cores", 0, "maximum CPU cores")
	provisioningSearchCmd.Flags().Int("min-memory", 0, "minimum memory in GB")
	provisioningSearchCmd.Flags().Int("max-memory", 0, "maximum memory in GB")
	provisioningSearchCmd.Flags().Int("min-stock", 0, "minimum stock count")
	provisioningSearchCmd.Flags().String("max-monthly-price", "", "maximum monthly price (e.g., 100.00)")
	provisioningSearchCmd.Flags().String("max-daily-price", "", "maximum daily price (e.g., 5.00)")
}

var provisioningSearchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search available server configurations",
	RunE:  runProvisioningSearch,
}

func runProvisioningSearch(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	input := &datapacket.ProvisioningConfigurationsInput{}

	if locs, _ := cmd.Flags().GetStringSlice("location"); len(locs) > 0 {
		for _, loc := range locs {
			input.LocationIdentifierIn = append(input.LocationIdentifierIn, datapacket.LocationIdentifier(strings.ToUpper(loc)))
		}
	}

	if regions, _ := cmd.Flags().GetStringSlice("region"); len(regions) > 0 {
		for _, r := range regions {
			input.RegionIn = append(input.RegionIn, datapacket.Region(strings.ToUpper(r)))
		}
	}

	if cpus, _ := cmd.Flags().GetStringSlice("cpu"); len(cpus) > 0 {
		input.CpuNameIn = cpus
	}

	minCores, _ := cmd.Flags().GetInt("min-cores")
	maxCores, _ := cmd.Flags().GetInt("max-cores")
	if minCores > 0 || maxCores > 0 {
		input.CpuCores = &datapacket.IntRange{}
		if minCores > 0 {
			input.CpuCores.Min = &minCores
		}
		if maxCores > 0 {
			input.CpuCores.Max = &maxCores
		}
	}

	minMem, _ := cmd.Flags().GetInt("min-memory")
	maxMem, _ := cmd.Flags().GetInt("max-memory")
	if minMem > 0 || maxMem > 0 {
		input.Memory = &datapacket.IntRange{}
		if minMem > 0 {
			input.Memory.Min = &minMem
		}
		if maxMem > 0 {
			input.Memory.Max = &maxMem
		}
	}

	minStock, _ := cmd.Flags().GetInt("min-stock")
	if minStock > 0 {
		input.StockCount = &datapacket.IntRange{Min: &minStock}
	}

	if maxMonthly, _ := cmd.Flags().GetString("max-monthly-price"); maxMonthly != "" {
		max := datapacket.Decimal(maxMonthly)
		input.MonthlyHwPriceAmount = &datapacket.DecimalRange{Max: &max}
	}

	if maxDaily, _ := cmd.Flags().GetString("max-daily-price"); maxDaily != "" {
		max := datapacket.Decimal(maxDaily)
		input.DailyHwPriceAmount = &datapacket.DecimalRange{Max: &max}
	}

	configs, err := client.ProvisioningConfigurations(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		headers := []string{"CONFIG ID", "LOCATION", "CPU", "CORES", "MEMORY", "STORAGE", "MONTHLY", "DAILY", "STOCK"}
		var rows [][]string
		for _, cfg := range configs {
			cpu := ""
			cores := 0
			if len(cfg.Cpus) > 0 {
				cpu = cfg.Cpus[0].Name
				cores = cfg.Cpus[0].Cores * len(cfg.Cpus)
			}

			var storage []string
			for _, s := range cfg.Storage {
				storage = append(storage, fmt.Sprintf("%dx%dGB %s", 1, s.Size, s.Type))
			}
			storageStr := strings.Join(storage, ", ")
			if len(storageStr) > 30 {
				storageStr = storageStr[:27] + "..."
			}

			rows = append(rows, []string{
				cfg.ConfigurationID,
				cfg.Location.Short,
				cpu,
				fmt.Sprintf("%d", cores),
				fmt.Sprintf("%d GB", cfg.Memory),
				storageStr,
				fmt.Sprintf("%s %s", cfg.MonthlyHwPrice.Amount, cfg.MonthlyHwPrice.Currency),
				fmt.Sprintf("%s %s", cfg.DailyHwPrice.Amount, cfg.DailyHwPrice.Currency),
				fmt.Sprintf("%d", cfg.StockCount),
			})
		}
		printer.PrintTable(headers, rows)
		fmt.Printf("\n%d configurations found\n", len(configs))
		return nil
	}

	return printer.Print(configs)
}
