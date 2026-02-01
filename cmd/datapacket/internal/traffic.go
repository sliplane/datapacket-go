package internal

import (
	"context"
	"fmt"
	"strings"
	"time"

	datapacket "github.com/sliplane/datapacket-go"
	"github.com/spf13/cobra"
)

var trafficCmd = &cobra.Command{
	Use:   "traffic",
	Short: "View traffic statistics",
}

func init() {
	trafficCmd.AddCommand(trafficShowCmd)

	trafficShowCmd.Flags().String("from", "", "start date (YYYY-MM-DD), defaults to 30 days ago")
	trafficShowCmd.Flags().String("to", "", "end date (YYYY-MM-DD), defaults to today")
	trafficShowCmd.Flags().StringSlice("server", nil, "filter by server names")
	trafficShowCmd.Flags().StringSlice("location", nil, "filter by locations")
	trafficShowCmd.Flags().StringSlice("region", nil, "filter by regions")
}

var trafficShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show traffic statistics",
	RunE:  runTrafficShow,
}

func runTrafficShow(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	now := time.Now()
	from := now.AddDate(0, 0, -30)
	to := now

	if fromStr, _ := cmd.Flags().GetString("from"); fromStr != "" {
		parsed, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			return fmt.Errorf("invalid from date: %w", err)
		}
		from = parsed
	}

	if toStr, _ := cmd.Flags().GetString("to"); toStr != "" {
		parsed, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			return fmt.Errorf("invalid to date: %w", err)
		}
		to = parsed
	}

	input := datapacket.TrafficInput{
		From: from,
		To:   to,
	}

	filter := &datapacket.TrafficServersInput{}
	hasFilter := false

	if servers, _ := cmd.Flags().GetStringSlice("server"); len(servers) > 0 {
		filter.NameIn = servers
		hasFilter = true
	}
	if locs, _ := cmd.Flags().GetStringSlice("location"); len(locs) > 0 {
		filter.LocationIn = locs
		hasFilter = true
	}
	if regions, _ := cmd.Flags().GetStringSlice("region"); len(regions) > 0 {
		filter.RegionIn = regions
		hasFilter = true
	}

	if hasFilter {
		input.Filter = filter
	}

	traffic, err := client.Traffic(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		fmt.Printf("Traffic Statistics (%s to %s)\n", from.Format("2006-01-02"), to.Format("2006-01-02"))
		fmt.Println(strings.Repeat("=", 50))

		fmt.Println("\nAggregated Traffic")
		fmt.Println("------------------")
		printTrafficStats(printer, "Inbound", traffic.Aggregated.StatisticsIn)
		printTrafficStats(printer, "Outbound", traffic.Aggregated.StatisticsOut)

		if len(traffic.PerServer) > 0 {
			fmt.Println("\nPer-Server Traffic")
			fmt.Println("------------------")
			headers := []string{"SERVER", "ALIAS", "IN AVG", "IN P95", "OUT AVG", "OUT P95"}
			var rows [][]string
			for _, ps := range traffic.PerServer {
				inAvg, inP95 := "-", "-"
				outAvg, outP95 := "-", "-"
				if ps.Traffic.StatisticsIn != nil {
					inAvg = formatBandwidth(ps.Traffic.StatisticsIn.Average)
					inP95 = formatBandwidth(ps.Traffic.StatisticsIn.P95)
				}
				if ps.Traffic.StatisticsOut != nil {
					outAvg = formatBandwidth(ps.Traffic.StatisticsOut.Average)
					outP95 = formatBandwidth(ps.Traffic.StatisticsOut.P95)
				}
				rows = append(rows, []string{
					ps.Server.Name,
					strPtr(ps.Server.Alias),
					inAvg,
					inP95,
					outAvg,
					outP95,
				})
			}
			printer.PrintTable(headers, rows)
		}
		return nil
	}

	return printer.Print(traffic)
}

func printTrafficStats(printer *Printer, label string, stats *datapacket.TrafficStatistics) {
	if stats == nil {
		fmt.Printf("%s: No data\n", label)
		return
	}
	fmt.Printf("%s:\n", label)
	printer.PrintKeyValue([][2]string{
		{"  Average", formatBandwidth(stats.Average)},
		{"  P95", formatBandwidth(stats.P95)},
		{"  Maximum", formatBandwidth(stats.Maximum)},
		{"  Total", formatBytes(stats.Sum)},
	})
}

func formatBandwidth(bps float64) string {
	if bps >= 1e12 {
		return fmt.Sprintf("%.2f Tbps", bps/1e12)
	}
	if bps >= 1e9 {
		return fmt.Sprintf("%.2f Gbps", bps/1e9)
	}
	if bps >= 1e6 {
		return fmt.Sprintf("%.2f Mbps", bps/1e6)
	}
	if bps >= 1e3 {
		return fmt.Sprintf("%.2f Kbps", bps/1e3)
	}
	return fmt.Sprintf("%.2f bps", bps)
}

func formatBytes(bytes float64) string {
	if bytes >= 1e15 {
		return fmt.Sprintf("%.2f PB", bytes/1e15)
	}
	if bytes >= 1e12 {
		return fmt.Sprintf("%.2f TB", bytes/1e12)
	}
	if bytes >= 1e9 {
		return fmt.Sprintf("%.2f GB", bytes/1e9)
	}
	if bytes >= 1e6 {
		return fmt.Sprintf("%.2f MB", bytes/1e6)
	}
	if bytes >= 1e3 {
		return fmt.Sprintf("%.2f KB", bytes/1e3)
	}
	return fmt.Sprintf("%.0f B", bytes)
}

