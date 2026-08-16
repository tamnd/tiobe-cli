package cli

import (
	"os"

	"github.com/spf13/cobra"
)

func (a *App) exportCmd() *cobra.Command {
	var outFile string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export all TIOBE index entries as JSONL",
		Long: `export fetches the current TIOBE index and writes one JSON record per line.

Examples:
  tiobe export > tiobe.jsonl
  tiobe export --out tiobe.jsonl
  tiobe export -o csv > tiobe.csv`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			entries, err := a.client.Index(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			if outFile != "" {
				f, err := os.Create(outFile)
				if err != nil {
					return codeError(exitError, err)
				}
				defer f.Close()
				r := a.newRendererTo(f)
				return r.Render(entries)
			}
			return a.renderOrEmpty(entries, len(entries))
		},
	}
	cmd.Flags().StringVar(&outFile, "out", "", "write output to FILE instead of stdout")
	return cmd
}
