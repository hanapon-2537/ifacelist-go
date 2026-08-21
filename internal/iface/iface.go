package iface

import (
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"text/tabwriter"
)

// Record is one interface row in the listing.
type Record struct {
	Index     int
	Name      string
	MTU       int
	Flags     string
	Up        bool
	Addresses []string
}

// Options controls rendering and filtering.
type Options struct {
	UpOnly bool
}

// Collect reads the host interface table and normalizes each row.
func Collect() ([]Record, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	records := make([]Record, 0, len(interfaces))
	for _, ni := range interfaces {
		record := Record{
			Index: ni.Index,
			Name:  ni.Name,
			MTU:   ni.MTU,
			Flags: ni.Flags.String(),
			Up:    ni.Flags&net.FlagUp != 0,
		}

		addresses, err := ni.Addrs()
		if err != nil {
			return nil, fmt.Errorf("addresses for %s: %w", ni.Name, err)
		}
		for _, address := range addresses {
			record.Addresses = append(record.Addresses, address.String())
		}
		sort.Strings(record.Addresses)
		records = append(records, record)
	}

	Sort(records)
	return records, nil
}

// Sort orders records by index and then by name.
func Sort(records []Record) {
	sort.SliceStable(records, func(i, j int) bool {
		if records[i].Index != records[j].Index {
			return records[i].Index < records[j].Index
		}
		return records[i].Name < records[j].Name
	})
}

// Filter removes down interfaces when UpOnly is set.
func Filter(records []Record, opts Options) []Record {
	if !opts.UpOnly {
		return records
	}

	filtered := make([]Record, 0, len(records))
	for _, record := range records {
		if record.Up {
			filtered = append(filtered, record)
		}
	}
	return filtered
}

// Render writes a stable, tab-aligned interface table.
func Render(w io.Writer, records []Record, opts Options) error {
	rows := Filter(records, opts)
	writer := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "NAME\tINDEX\tMTU\tSTATE\tADDRESSES"); err != nil {
		return err
	}

	for _, record := range rows {
		state := "down"
		if record.Up {
			state = "up"
		}
		addresses := strings.Join(record.Addresses, ",")
		if addresses == "" {
			addresses = "-"
		}
		if _, err := fmt.Fprintf(writer, "%s\t%d\t%d\t%s\t%s\n", record.Name, record.Index, record.MTU, state, addresses); err != nil {
			return err
		}
	}
	return writer.Flush()
}
