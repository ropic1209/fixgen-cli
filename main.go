// Command fixgen renders fixture payloads from a JSON schema description.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ropic1209/fixgen-cli/internal/gen"
)

// run parses arguments, loads the schema and writes the JSON array.
func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("fixgen", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	count := fs.Int("count", 10, "number of records to render")
	seed := fs.Int64("seed", 0, "seed for the deterministic generator")
	indent := fs.Bool("indent", false, "pretty-print the JSON array")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: fixgen <schema.json> [--count N] [--seed N]")
	}
	if *count < 0 {
		return fmt.Errorf("count must be zero or greater, got %d", *count)
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return fmt.Errorf("read schema: %w", err)
	}
	schema, err := gen.ParseSchema(data)
	if err != nil {
		return err
	}
	records := gen.New(schema, *seed).Generate(*count)
	return gen.WriteJSON(stdout, records, *indent)
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "fixgen:", err)
		os.Exit(1)
	}
}
