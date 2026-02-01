package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/olekukonko/tablewriter"
	"gopkg.in/yaml.v3"
)

type Printer struct {
	format    string
	noHeaders bool
	writer    io.Writer
}

func newPrinter() *Printer {
	return &Printer{
		format:    getOutput(),
		noHeaders: getNoHeaders(),
		writer:    os.Stdout,
	}
}

func (p *Printer) Print(data any) error {
	switch p.format {
	case "json":
		return p.printJSON(data)
	case "yaml":
		return p.printYAML(data)
	default:
		return fmt.Errorf("use PrintTable for table output")
	}
}

func (p *Printer) printJSON(data any) error {
	enc := json.NewEncoder(p.writer)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func (p *Printer) printYAML(data any) error {
	enc := yaml.NewEncoder(p.writer)
	enc.SetIndent(2)
	return enc.Encode(data)
}

func (p *Printer) PrintTable(headers []string, rows [][]string) {
	table := tablewriter.NewWriter(p.writer)
	if !p.noHeaders {
		table.SetHeader(headers)
	}
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetBorder(false)
	table.SetTablePadding("  ")
	table.SetNoWhiteSpace(true)
	table.AppendBulk(rows)
	table.Render()
}

func (p *Printer) IsTable() bool {
	return p.format == "table"
}

func (p *Printer) PrintSingle(label, value string) {
	fmt.Fprintf(p.writer, "%s: %s\n", label, value)
}

func (p *Printer) PrintKeyValue(pairs [][2]string) {
	for _, pair := range pairs {
		fmt.Fprintf(p.writer, "%s: %s\n", pair[0], pair[1])
	}
}

func strPtr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func boolStr(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
