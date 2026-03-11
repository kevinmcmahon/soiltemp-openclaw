package main

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"time"

	"github.com/kevinmcmahon/soiltemp-openclaw/soiltemp"
)

type errorResponse struct {
	Error string `json:"error"`
}

func main() {
	zip := flag.String("zip", "", "5-digit US ZIP code, e.g. 60201")
	unit := flag.String("unit", "f", "temperature unit: c|celsius|f|fahrenheit")
	timeout := flag.Duration("timeout", 10*time.Second, "request timeout")
	pretty := flag.Bool("pretty", false, "pretty-print JSON")
	flag.Parse()

	if *zip == "" {
		writeJSON(errorResponse{Error: "missing required flag: -zip"}, *pretty)
		os.Exit(2)
	}

	u, err := soiltemp.NormalizeUnit(*unit)
	if err != nil {
		writeJSON(errorResponse{Error: err.Error()}, *pretty)
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := soiltemp.New()
	out, err := client.LatestByZIP(ctx, *zip, u)
	if err != nil {
		writeJSON(errorResponse{Error: err.Error()}, *pretty)
		os.Exit(1)
	}

	writeJSON(out, *pretty)
}

func writeJSON(v any, pretty bool) {
	enc := json.NewEncoder(os.Stdout)
	if pretty {
		enc.SetIndent("", "  ")
	}
	_ = enc.Encode(v)
}
