package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"github.com/pragmatico/markist-cli/internal/api"
	"github.com/pragmatico/markist-cli/internal/ui"
)

// confirmDelete and canPrompt are seams over the interactive prompt and the
// terminal check, so tests can drive both answers.
var (
	confirmDelete = ui.Confirm
	canPrompt     = func() bool { return ui.IsInteractive() && isatty.IsTerminal(os.Stdin.Fd()) }
)

var (
	errNothingToEdit     = errors.New("nothing to change: pass --title, --summary, --tags or --read-later")
	errDeleteNeedsYes    = errors.New("refusing to delete without confirmation: pass --yes")
	errEmptyBookmarkArgs = errors.New("expected a bookmark URL or id")
)

// resolveBookmark turns the URL or id a user typed into the bookmark itself,
// so every command can name what it acted on and a typo fails before any write.
func resolveBookmark(ctx context.Context, client *api.Client, ref string) (*api.BookmarkDto, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, errEmptyBookmarkArgs
	}
	if strings.Contains(ref, "://") {
		return client.LookupBookmark(ctx, ref)
	}
	return client.Bookmark(ctx, ref)
}

// bookmarkAction is the --json output of read, edit and delete.
type bookmarkAction struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Status string `json:"status"`
}

func reportAction(cmd *cobra.Command, b *api.BookmarkDto, status, label string) error {
	if flags.json {
		return ui.WriteJSON(cmd.OutOrStdout(), bookmarkAction{ID: b.ID, URL: b.URL, Status: status})
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", label, titleOr(b.Title, b.URL))
	return err
}

func newReadCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "read <url|id>",
		Short: "Mark a bookmark as read",
		Long: `Marks a bookmark as read, which takes it out of your read-later queue. It
stays in your library.`,
		Example: `  markist read https://example.com/article
  markist list --read-later --ids`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := signedInClient()
			if err != nil {
				return err
			}
			b, err := resolveBookmark(cmd.Context(), client, args[0])
			if err != nil {
				return err
			}
			if err := client.MarkRead(cmd.Context(), b.ID); err != nil {
				return err
			}
			return reportAction(cmd, b, "read", "Marked as read")
		},
	}
}

func newEditCommand() *cobra.Command {
	var title, summary, tags string
	var readLater bool

	cmd := &cobra.Command{
		Use:   "edit <url|id>",
		Short: "Change a bookmark's title, summary, tags or read-later status",
		Long: `Changes only the fields you pass. --tags replaces the bookmark's whole tag
list with the comma-separated names you give; pass "" to clear a field.`,
		Example: `  markist edit https://example.com/article --title "A better title"
  markist edit https://example.com/article --tags "rust,machine learning"
  markist edit https://example.com/article --read-later
  markist edit https://example.com/article --read-later=false --tags ""`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var in api.EditBookmarkRequest
			if cmd.Flags().Changed("title") {
				in.Title = &title
			}
			if cmd.Flags().Changed("summary") {
				in.Summary = &summary
			}
			if cmd.Flags().Changed("tags") {
				names := splitTags(tags)
				in.Tags = &names
			}
			if cmd.Flags().Changed("read-later") {
				in.ReadLater = &readLater
			}
			if in == (api.EditBookmarkRequest{}) {
				return errNothingToEdit
			}

			client, err := signedInClient()
			if err != nil {
				return err
			}
			b, err := resolveBookmark(cmd.Context(), client, args[0])
			if err != nil {
				return err
			}
			if err := client.EditBookmark(cmd.Context(), b.ID, in); err != nil {
				return err
			}
			if title != "" {
				b.Title = &title
			}
			return reportAction(cmd, b, "updated", "Updated")
		},
	}

	cmd.Flags().StringVar(&title, "title", "", "new title")
	cmd.Flags().StringVar(&summary, "summary", "", "new summary")
	cmd.Flags().StringVar(&tags, "tags", "", "comma-separated tags that replace the current ones")
	cmd.Flags().BoolVar(&readLater, "read-later", false, "add to the read-later queue (=false removes it)")

	return cmd
}

// splitTags never returns nil: an empty list must be sent as [] to clear the
// tags, not dropped from the request.
func splitTags(raw string) []string {
	names := []string{}
	for _, name := range strings.Split(raw, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func newDeleteCommand() *cobra.Command {
	var yes bool

	cmd := &cobra.Command{
		Use:   "delete <url|id>",
		Short: "Permanently delete a bookmark",
		Long: `Permanently deletes a bookmark and its notes from your library. Asks first;
--yes skips the question and is required when there is no terminal to ask in.

Anything you already shared or added to a collection keeps its own copy.`,
		Example: `  markist delete https://example.com/article
  markist delete https://example.com/article --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := signedInClient()
			if err != nil {
				return err
			}
			if !yes && (flags.json || !canPrompt()) {
				return errDeleteNeedsYes
			}
			b, err := resolveBookmark(cmd.Context(), client, args[0])
			if err != nil {
				return err
			}
			if !yes {
				ok, err := confirmDelete(fmt.Sprintf("Permanently delete %q (%s)?", titleOr(b.Title, b.URL), b.URL))
				if err != nil {
					return err
				}
				if !ok {
					_, err := fmt.Fprintln(cmd.OutOrStdout(), "Nothing deleted.")
					return err
				}
			}
			if err := client.DeleteBookmark(cmd.Context(), b.ID); err != nil {
				return err
			}
			return reportAction(cmd, b, "deleted", "Deleted")
		},
	}

	cmd.Flags().BoolVar(&yes, "yes", false, "delete without asking")

	return cmd
}
