package internal

import (
	"context"
	"fmt"
	"strings"

	datapacket "github.com/sliplane/datapacket-go"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Manage servers",
}

func init() {
	serverCmd.AddCommand(serverListCmd)
	serverCmd.AddCommand(serverGetCmd)
	serverCmd.AddCommand(serverPowerCmd)
	serverCmd.AddCommand(serverAliasCmd)
	serverCmd.AddCommand(serverBootDeviceCmd)
	serverCmd.AddCommand(serverPrimaryIpCmd)
	serverCmd.AddCommand(serverTagsCmd)
	serverCmd.AddCommand(serverIpmiPasswordCmd)
	serverCmd.AddCommand(serverConfigureLinksCmd)
	serverCmd.AddCommand(serverProvisionCmd)

	// List flags
	serverListCmd.Flags().StringSlice("name", nil, "filter by server names")
	serverListCmd.Flags().StringSlice("location", nil, "filter by locations")
	serverListCmd.Flags().StringSlice("region", nil, "filter by regions")
	serverListCmd.Flags().StringSlice("status", nil, "filter by status (ACTIVE, PROVISIONING, etc)")
	serverListCmd.Flags().StringSlice("power", nil, "filter by power status (ON, OFF)")
	serverListCmd.Flags().Int("page", 0, "page index")
	serverListCmd.Flags().Int("page-size", 20, "page size")

	// Provision flags
	serverProvisionCmd.Flags().String("config-id", "", "configuration ID (required)")
	serverProvisionCmd.Flags().String("billing", "MONTHLY", "billing period: DAILY or MONTHLY")
	serverProvisionCmd.Flags().String("os", "", "operating system image ID (required)")
	serverProvisionCmd.Flags().StringSlice("ssh-keys", nil, "SSH key names")
	serverProvisionCmd.Flags().Bool("no-lagg", false, "disable link aggregation")
	serverProvisionCmd.Flags().String("script", "", "post-install script name")
	serverProvisionCmd.MarkFlagRequired("config-id")
	serverProvisionCmd.MarkFlagRequired("os")
}

var serverListCmd = &cobra.Command{
	Use:   "list",
	Short: "List servers",
	RunE:  runServerList,
}

func runServerList(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	input := &datapacket.PaginatedServersInput{}

	if page, _ := cmd.Flags().GetInt("page"); page > 0 {
		input.PageIndex = page
	}
	if pageSize, _ := cmd.Flags().GetInt("page-size"); pageSize > 0 {
		input.PageSize = pageSize
	}

	filter := &datapacket.ServersInput{}
	hasFilter := false

	if names, _ := cmd.Flags().GetStringSlice("name"); len(names) > 0 {
		filter.NameIn = names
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
	if statuses, _ := cmd.Flags().GetStringSlice("status"); len(statuses) > 0 {
		for _, s := range statuses {
			filter.ServerStatusV2In = append(filter.ServerStatusV2In, datapacket.ServerStatusV2(strings.ToUpper(s)))
		}
		hasFilter = true
	}
	if powers, _ := cmd.Flags().GetStringSlice("power"); len(powers) > 0 {
		for _, p := range powers {
			filter.PowerStatusIn = append(filter.PowerStatusIn, datapacket.PowerStatus(strings.ToUpper(p)))
		}
		hasFilter = true
	}

	if hasFilter {
		input.Filter = filter
	}

	resp, err := client.Servers(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		headers := []string{"NAME", "ALIAS", "LOCATION", "STATUS", "POWER", "PRIMARY IP", "CPU", "RAM"}
		var rows [][]string
		for _, s := range resp.Entries {
			primaryIP := ""
			for _, ip := range s.Network.IpAddresses {
				if ip.IsPrimary && ip.Type == datapacket.IpAddressTypeIPv4 {
					primaryIP = ip.IP
					break
				}
			}
			cpu := ""
			if len(s.Hardware.Cpus) > 0 {
				cpu = s.Hardware.Cpus[0].Name
			}
			ram := 0
			for _, r := range s.Hardware.Rams {
				ram += r.Size
			}
			rows = append(rows, []string{
				s.Name,
				strPtr(s.Alias),
				s.Location.Short,
				string(s.StatusV2),
				string(s.PowerStatus),
				primaryIP,
				cpu,
				fmt.Sprintf("%d GB", ram),
			})
		}
		printer.PrintTable(headers, rows)
		if !resp.IsLastPage {
			fmt.Printf("\nPage %d of %d (%d total servers)\n", resp.CurrentPageIndex+1, resp.PageCount, resp.EntriesTotalCount)
		}
		return nil
	}

	return printer.Print(resp)
}

var serverGetCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Get server details",
	Args:  cobra.ExactArgs(1),
	RunE:  runServerGet,
}

func runServerGet(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	name := args[0]
	server, err := client.Server(context.Background(), datapacket.ServerInput{Name: &name})
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		printServerDetails(printer, server)
		return nil
	}

	return printer.Print(server)
}

func printServerDetails(printer *Printer, s *datapacket.Server) {
	primaryIP := ""
	for _, ip := range s.Network.IpAddresses {
		if ip.IsPrimary && ip.Type == datapacket.IpAddressTypeIPv4 {
			primaryIP = ip.IP
			break
		}
	}

	cpu := ""
	if len(s.Hardware.Cpus) > 0 {
		cpu = fmt.Sprintf("%dx %s (%d cores)", len(s.Hardware.Cpus), s.Hardware.Cpus[0].Name, s.Hardware.Cpus[0].Cores)
	}

	ram := 0
	for _, r := range s.Hardware.Rams {
		ram += r.Size
	}

	var storage []string
	for _, st := range s.Hardware.Storage {
		storage = append(storage, fmt.Sprintf("%d GB %s", st.Size, st.Type))
	}

	var tags []string
	for _, t := range s.Tags {
		tags = append(tags, fmt.Sprintf("%s=%s", t.Key, t.Value))
	}

	fmt.Println("Server Information")
	fmt.Println("------------------")
	printer.PrintKeyValue([][2]string{
		{"Name", s.Name},
		{"Alias", strPtr(s.Alias)},
		{"Hostname", strPtr(s.Hostname)},
		{"Status", string(s.StatusV2)},
		{"Power", string(s.PowerStatus)},
		{"Location", fmt.Sprintf("%s (%s)", s.Location.Name, s.Location.Short)},
	})

	fmt.Println("\nHardware")
	fmt.Println("--------")
	printer.PrintKeyValue([][2]string{
		{"CPU", cpu},
		{"RAM", fmt.Sprintf("%d GB", ram)},
		{"Storage", strings.Join(storage, ", ")},
		{"RAID", string(s.System.Raid)},
	})

	fmt.Println("\nNetwork")
	fmt.Println("-------")
	printer.PrintKeyValue([][2]string{
		{"Primary IP", primaryIP},
		{"Uplink", fmt.Sprintf("%d Gbps", s.Network.UplinkCapacity)},
		{"DDoS Shield", string(s.Network.DdosShieldLevel)},
		{"Link Aggregation", boolStr(s.Network.HasLinkAggregation)},
	})

	if s.Network.Ipmi.IP != nil {
		fmt.Println("\nIPMI")
		fmt.Println("----")
		printer.PrintKeyValue([][2]string{
			{"IP", strPtr(s.Network.Ipmi.IP)},
			{"Username", strPtr(s.Network.Ipmi.Username)},
		})
	}

	fmt.Println("\nSystem")
	fmt.Println("------")
	printer.PrintKeyValue([][2]string{
		{"OS", s.System.OperatingSystem.Name},
		{"Traffic Plan", s.TrafficPlan.Name},
	})

	if len(tags) > 0 {
		fmt.Println("\nTags")
		fmt.Println("----")
		for _, t := range tags {
			fmt.Println(t)
		}
	}

	fmt.Println("\nIP Addresses")
	fmt.Println("------------")
	for _, ip := range s.Network.IpAddresses {
		primary := ""
		if ip.IsPrimary {
			primary = " (primary)"
		}
		fmt.Printf("%s %s%s\n", ip.CIDR, ip.Type, primary)
	}
}

var serverPowerCmd = &cobra.Command{
	Use:   "power <action> <name>",
	Short: "Perform power action on server",
	Long:  "Power actions: on, off, reset, cycle, soft",
	Args:  cobra.ExactArgs(2),
	RunE:  runServerPower,
}

func runServerPower(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	actionStr := strings.ToUpper(args[0])
	name := args[1]

	var action datapacket.PowerAction
	switch actionStr {
	case "ON":
		action = datapacket.PowerActionOn
	case "OFF":
		action = datapacket.PowerActionOff
	case "RESET":
		action = datapacket.PowerActionReset
	case "CYCLE":
		action = datapacket.PowerActionCycle
	case "SOFT":
		action = datapacket.PowerActionSoft
	default:
		return fmt.Errorf("invalid power action: %s (use: on, off, reset, cycle, soft)", args[0])
	}

	server, err := client.PerformServerPowerAction(context.Background(), datapacket.PerformServerPowerActionInput{
		Action: action,
		Server: datapacket.ServerInput{Name: &name},
	})
	if err != nil {
		return err
	}

	fmt.Printf("Power action %s performed on %s (current power status: %s)\n", actionStr, server.Name, server.PowerStatus)
	return nil
}

var serverAliasCmd = &cobra.Command{
	Use:   "alias <name> [alias]",
	Short: "Set or clear server alias",
	Long:  "Set server alias. Omit alias to clear it.",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runServerAlias,
}

func runServerAlias(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	name := args[0]
	input := datapacket.SetServerAliasInput{
		Server: datapacket.ServerInput{Name: &name},
	}

	if len(args) > 1 {
		alias := args[1]
		input.Alias = &alias
	}

	server, err := client.SetServerAlias(context.Background(), input)
	if err != nil {
		return err
	}

	if server.Alias != nil {
		fmt.Printf("Alias for %s set to: %s\n", server.Name, *server.Alias)
	} else {
		fmt.Printf("Alias for %s cleared\n", server.Name)
	}
	return nil
}

var serverBootDeviceCmd = &cobra.Command{
	Use:   "boot-device <device> <name>",
	Short: "Set server boot device",
	Long:  "Boot devices: disk, pxe, safe_mode, diagnostic, bios",
	Args:  cobra.ExactArgs(2),
	RunE:  runServerBootDevice,
}

func runServerBootDevice(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	deviceStr := strings.ToUpper(args[0])
	name := args[1]

	var device datapacket.BootDevice
	switch deviceStr {
	case "DISK":
		device = datapacket.BootDeviceDisk
	case "PXE":
		device = datapacket.BootDevicePXE
	case "SAFE_MODE":
		device = datapacket.BootDeviceSafeMode
	case "DIAGNOSTIC":
		device = datapacket.BootDeviceDiagnostic
	case "BIOS":
		device = datapacket.BootDeviceBIOS
	default:
		return fmt.Errorf("invalid boot device: %s (use: disk, pxe, safe_mode, diagnostic, bios)", args[0])
	}

	server, err := client.SetServerBootDevice(context.Background(), datapacket.SetServerBootDeviceInput{
		BootDevice: device,
		Server:     datapacket.ServerInput{Name: &name},
	})
	if err != nil {
		return err
	}

	fmt.Printf("Boot device for %s set to: %s\n", server.Name, deviceStr)
	return nil
}

var serverPrimaryIpCmd = &cobra.Command{
	Use:   "primary-ip <ip> <name>",
	Short: "Set server primary IP address",
	Args:  cobra.ExactArgs(2),
	RunE:  runServerPrimaryIp,
}

func runServerPrimaryIp(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	ip := args[0]
	name := args[1]

	server, err := client.SetServerPrimaryIp(context.Background(), datapacket.SetServerPrimaryIpInput{
		IP:     ip,
		Server: datapacket.ServerInput{Name: &name},
	})
	if err != nil {
		return err
	}

	fmt.Printf("Primary IP for %s set to: %s\n", server.Name, ip)
	return nil
}

var serverTagsCmd = &cobra.Command{
	Use:   "tags <name> [key=value...]",
	Short: "Set server tags",
	Long:  "Set server tags. Omit tags to clear all. Use key=value format.",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runServerTags,
}

func runServerTags(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	name := args[0]
	var tags []datapacket.ServerTagInput

	for _, arg := range args[1:] {
		parts := strings.SplitN(arg, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid tag format: %s (use key=value)", arg)
		}
		tags = append(tags, datapacket.ServerTagInput{
			Key:   parts[0],
			Value: parts[1],
		})
	}

	_, err = client.SetServerTags(context.Background(), datapacket.SetServerTagsInput{
		Server: datapacket.ServerInput{Name: &name},
		Tags:   tags,
	})
	if err != nil {
		return err
	}

	if len(tags) > 0 {
		fmt.Printf("Tags for %s updated (%d tags)\n", name, len(tags))
	} else {
		fmt.Printf("Tags for %s cleared\n", name)
	}
	return nil
}

var serverIpmiPasswordCmd = &cobra.Command{
	Use:   "ipmi-password <name>",
	Short: "Change server IPMI password",
	Long:  "Change IPMI password. You will be prompted for the new password.",
	Args:  cobra.ExactArgs(1),
	RunE:  runServerIpmiPassword,
}

func runServerIpmiPassword(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	name := args[0]

	fmt.Print("Enter new IPMI password: ")
	var password string
	fmt.Scanln(&password)

	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	server, err := client.ChangeServerIpmiPassword(context.Background(), datapacket.ChangeIpmiPasswordInput{
		Server:   datapacket.ServerInput{Name: &name},
		Password: password,
	})
	if err != nil {
		return err
	}

	fmt.Printf("IPMI password for %s changed successfully\n", server.Name)
	return nil
}

var serverConfigureLinksCmd = &cobra.Command{
	Use:   "configure-links <name>",
	Short: "Configure server link aggregation",
	Args:  cobra.ExactArgs(1),
	RunE:  runServerConfigureLinks,
}

func init() {
	serverConfigureLinksCmd.Flags().Bool("enable", false, "enable link aggregation")
	serverConfigureLinksCmd.Flags().Bool("disable", false, "disable link aggregation")
}

func runServerConfigureLinks(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	name := args[0]
	enable, _ := cmd.Flags().GetBool("enable")
	disable, _ := cmd.Flags().GetBool("disable")

	if enable == disable {
		return fmt.Errorf("specify either --enable or --disable")
	}

	task, err := client.ConfigureServerLinks(context.Background(), datapacket.ConfigureServerLinksInput{
		Server:          datapacket.ServerInput{Name: &name},
		LinkAggregation: enable,
	})
	if err != nil {
		return err
	}

	action := "enabled"
	if disable {
		action = "disabled"
	}
	fmt.Printf("Link aggregation %s requested for %s (task ID: %s, status: %s)\n", action, name, task.TaskID, task.Status)
	return nil
}

var serverProvisionCmd = &cobra.Command{
	Use:   "provision",
	Short: "Provision a new server",
	RunE:  runServerProvision,
}

func runServerProvision(cmd *cobra.Command, args []string) error {
	client, err := newClient()
	if err != nil {
		return err
	}

	configID, _ := cmd.Flags().GetString("config-id")
	billingStr, _ := cmd.Flags().GetString("billing")
	osID, _ := cmd.Flags().GetString("os")
	sshKeys, _ := cmd.Flags().GetStringSlice("ssh-keys")
	noLagg, _ := cmd.Flags().GetBool("no-lagg")
	scriptName, _ := cmd.Flags().GetString("script")

	var billing datapacket.ProvisioningBillingPeriod
	switch strings.ToUpper(billingStr) {
	case "DAILY":
		billing = datapacket.ProvisioningBillingPeriodDaily
	case "MONTHLY":
		billing = datapacket.ProvisioningBillingPeriodMonthly
	default:
		return fmt.Errorf("invalid billing period: %s (use: DAILY or MONTHLY)", billingStr)
	}

	input := datapacket.ProvisionServerInput{
		ConfigurationID: configID,
		BillingPeriod:   billing,
		OsImageID:       osID,
	}

	if len(sshKeys) > 0 {
		input.SSHKeyNames = sshKeys
	}
	if noLagg {
		t := true
		input.DisableLinkAggregation = &t
	}
	if scriptName != "" {
		input.PostInstallScriptName = &scriptName
	}

	server, err := client.ProvisionServer(context.Background(), input)
	if err != nil {
		return err
	}

	printer := newPrinter()
	if printer.IsTable() {
		fmt.Printf("Server provisioned: %s\n", server.Name)
		fmt.Printf("Status: %s\n", server.StatusV2)
		fmt.Printf("Location: %s\n", server.Location.Name)
		return nil
	}

	return printer.Print(server)
}
