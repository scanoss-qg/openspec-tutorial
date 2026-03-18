// Code generated during OpenSpec apply: basic-cli
// Spec: openspec/changes/basic-cli/specs/scanner.md
package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/myorg/cryptoscan/internal/scanner"
	"github.com/spf13/cobra"
)

var verbose bool

var scanCmd = &cobra.Command{
	Use:          "scan <file>",
	Short:        "Scan a source file for cryptographic algorithm usage",
	Args:         cobra.ExactArgs(1),
	RunE:         runScan,
	SilenceUsage: true,
}

func init() {
	scanCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show matched code snippet")
	rootCmd.AddCommand(scanCmd)
}

func runScan(cmd *cobra.Command, args []string) error {
	path := args[0]

	findings, err := scanner.ScanFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(2)
	}

	if len(findings) == 0 {
		os.Exit(0)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if verbose {
		fmt.Fprintln(w, "LINE\tALGORITHM\tSEVERITY\tCATEGORY\tSNIPPET")
	} else {
		fmt.Fprintln(w, "LINE\tALGORITHM\tSEVERITY\tCATEGORY")
	}

	for _, f := range findings {
		if verbose {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n",
				f.Line, f.Algorithm, f.Severity, f.Category, f.Snippet)
		} else {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\n",
				f.Line, f.Algorithm, f.Severity, f.Category)
		}
	}
	w.Flush()

	os.Exit(1)
	return nil
}
