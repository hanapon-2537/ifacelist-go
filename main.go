package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/hanapon-2537/ifacelist-go/internal/iface"
)

func main() {
	var opts iface.Options
	flag.BoolVar(&opts.UpOnly, "up-only", false, "show only interfaces that are up")
	flag.Parse()

	records, err := iface.Collect()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ifacelist:", err)
		os.Exit(1)
	}
	if err := iface.Render(os.Stdout, records, opts); err != nil {
		fmt.Fprintln(os.Stderr, "ifacelist:", err)
		os.Exit(1)
	}
}
