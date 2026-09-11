package iface

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func fixture() []Record {
	return []Record{
		{Index: 1, Name: "lo", MTU: 65536, Up: true, Addresses: []string{"127.0.0.1/8", "::1/128"}},
		{Index: 2, Name: "eth0", MTU: 1500, Up: true, Addresses: []string{"192.0.2.10/24", "fe80::1/64"}},
		{Index: 7, Name: "wg0", MTU: 1420, Up: false, Addresses: nil},
	}
}

func TestSortUsesIndexThenName(t *testing.T) {
	records := []Record{{Index: 2, Name: "wlan0"}, {Index: 1, Name: "eth1"}, {Index: 1, Name: "eth0"}}
	Sort(records)
	got := []string{records[0].Name, records[1].Name, records[2].Name}
	want := []string{"eth0", "eth1", "wlan0"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestFilterUpOnly(t *testing.T) {
	records := fixture()
	filtered := Filter(records, Options{UpOnly: true})
	if len(filtered) != 2 {
		t.Fatalf("filtered length = %d, want 2", len(filtered))
	}
	for _, record := range filtered {
		if !record.Up {
			t.Fatalf("filtered record %s is down", record.Name)
		}
	}
}

func TestRenderIncludesHeaderAndRows(t *testing.T) {
	var buffer bytes.Buffer
	if err := Render(&buffer, fixture(), Options{}); err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	scanner := bufio.NewScanner(&buffer)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scanner error = %v", err)
	}
	if len(lines) != 4 {
		t.Fatalf("line count = %d, want 4", len(lines))
	}
	if !strings.Contains(lines[0], "NAME") || !strings.Contains(lines[0], "ADDRESSES") {
		t.Fatalf("header = %q", lines[0])
	}
	if !strings.Contains(lines[1], "lo") || !strings.Contains(lines[1], "65536") {
		t.Fatalf("first row = %q", lines[1])
	}
	if !strings.Contains(lines[3], "wg0") || !strings.Contains(lines[3], "-") {
		t.Fatalf("last row = %q", lines[3])
	}
}

func TestRenderUpOnlyDropsDownRows(t *testing.T) {
	var buffer bytes.Buffer
	if err := Render(&buffer, fixture(), Options{UpOnly: true}); err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	output := buffer.String()
	if strings.Contains(output, "wg0") {
		t.Fatalf("output contains down interface: %q", output)
	}
	if !strings.Contains(output, "eth0") || !strings.Contains(output, "lo") {
		t.Fatalf("output missing up interfaces: %q", output)
	}
}
