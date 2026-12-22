package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/pragmatico/markist-cli/internal/api"
	"github.com/pragmatico/markist-cli/internal/config"
	"github.com/pragmatico/markist-cli/internal/ui"
)

func newSearchCommand() *cobra.Command {
	var tags []string
	var readLater bool
	var limit int
	var open int
	var ids bool

	cmd := &cobra.Command{
		Use:   "search [query...]",
		Short: "Search your library",
		Long: `Searches your Markist library by free text, tags, or both. Results render
as an interactive picker in a terminal, or a numbered plain-text list when
piped or run with --plain.`,
		Example: `  markist search rust async runtimes
  markist search --tag rust --tag cli
  markist search "vector databases" --limit 20`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSearch(cmd, args, tags, readLater, limit, open, ids)
		},
	}

	cmd.Flags().StringArrayVar(&tags, "tag", nil, "filter by tag (repeatable, AND semantics)")
	cmd.Flags().BoolVar(&readLater, "read-later", false, "search the read-later queue only")
	cmd.Flags().IntVar(&limit, "limit", 50, "maximum number of results (max 200)")
	cmd.Flags().IntVar(&open, "open", 0, "open the Nth result without showing the picker")
	cmd.Flags().BoolVar(&ids, "ids", false, "show each bookmark's id")

	return cmd
}

func runSearch(cmd *cobra.Command, args []string, tags []string, readLater bool, limit, open int, ids bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.Auth.AccessToken == "" {
		return ErrNotLoggedIn
	}

	query := strings.TrimSpace(strings.Join(args, " "))

	apiURL := resolveAPIURL(flags.apiURL, cfg.APIURL)
	client := api.NewClientFromConfig(apiURL, cfg)

	resp, err := client.ListBookmarks(cmd.Context(), api.ListBookmarksParams{
		Query:     query,
		Tags:      tags,
		ReadLater: readLater,
		Limit:     clampLimit(limit),
	})
	if err != nil {
		return err
	}

	if flags.json {
		return ui.WriteJSON(cmd.OutOrStdout(), resp)
	}

	emptyMsg := "No bookmarks match your search."
	if described := describeSearch(query, tags); described != "" {
		emptyMsg = fmt.Sprintf("No bookmarks match %q.", described)
	}

	return renderResults(cmd, bookmarksToItems(resp.Items, ids), renderOptions{
		open:     open,
		title:    "Search results",
		emptyMsg: emptyMsg,
		footer:   ui.Footer(len(resp.Items), resp.Total, resp.Truncated),
	})
}
