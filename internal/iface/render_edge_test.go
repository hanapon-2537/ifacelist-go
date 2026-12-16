package iface

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderEmptyAddressesUsesDash(t *testing.T) {
	var buffer bytes.Buffer
	records := []Record{{Index: 9, Name: "tun0", MTU: 1400, Up: true}}
	if err := Render(&buffer, records, Options{}); err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	output := buffer.String()
	if !strings.Contains(output, "tun0") {
		t.Fatalf("output missing interface: %q", output)
	}
	if !strings.Contains(output, "-") {
		t.Fatalf("output missing dash fallback: %q", output)
	}
}
