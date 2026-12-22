package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/pragmatico/markist-cli/internal/ui"
)

func newTagsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tags",
		Short: "Show your most-used tags",
		Long: `Lists your 10 most-used tags with how many bookmarks carry each one. Use a
name with "markist list --tag".`,
		Example: `  markist tags
  markist list --tag "machine learning"`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := signedInClient()
			if err != nil {
				return err
			}
			resp, err := client.Tags(cmd.Context())
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			if flags.json {
				return ui.WriteJSON(out, resp)
			}
			if len(resp.Items) == 0 {
				_, err := fmt.Fprintln(out, "No tags yet.")
				return err
			}
			for _, tag := range resp.Items {
				if _, err := fmt.Fprintf(out, "%5d  %s\n", tag.Count, tag.Name); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
