package iface

import (
	"fmt"
	"net"
	"sort"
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

// Options controls filtering.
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
