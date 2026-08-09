// Command sysdeps reports the shared libraries an ELF binary tree links against.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// options holds everything the CLI accepts.
type options struct {
	missingOnly bool
	asJSON      bool
	catalogURL  string
	libDirs     stringList
	roots       []string
}

// stringList collects a repeatable flag value.
type stringList []string

func (s *stringList) String() string {
	return strings.Join(*s, ",")
}

func (s *stringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func run(args []string, stdout, stderr io.Writer) int {
	var opts options
	flags := flag.NewFlagSet("sysdeps", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.BoolVar(&opts.missingOnly, "missing-only", false, "print only binaries with unresolved libraries")
	flags.BoolVar(&opts.asJSON, "json", false, "emit the report as JSON")
	flags.StringVar(&opts.catalogURL, "catalog", "", "URL returning a soname to package catalog")
	flags.Var(&opts.libDirs, "lib-dir", "library search directory (repeatable)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	opts.roots = flags.Args()
	if len(opts.roots) == 0 {
		fmt.Fprintln(stderr, "usage: sysdeps [flags] path...")
		return 2
	}

	report, err := buildReport(opts)
	if err != nil {
		fmt.Fprintf(stderr, "sysdeps: %v\n", err)
		return 1
	}
	if opts.asJSON {
		if err := writeJSON(stdout, report); err != nil {
			fmt.Fprintf(stderr, "sysdeps: %v\n", err)
			return 1
		}
		return 0
	}
	writeTable(stdout, report)
	return 0
}

// writeTable renders one tab-separated line per binary.
func writeTable(w io.Writer, report []Binary) {
	for _, entry := range report {
		if len(entry.Missing) == 0 {
			fmt.Fprintf(w, "%s\tok\t%d\n", entry.Path, len(entry.Needed))
			continue
		}
		fmt.Fprintf(w, "%s\tmissing\t%s\n", entry.Path, strings.Join(entry.Missing, ","))
	}
}

// writeJSON renders the whole report as an indented array.
func writeJSON(w io.Writer, report []Binary) error {
	if report == nil {
		report = []Binary{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}
