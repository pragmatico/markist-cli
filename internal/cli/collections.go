package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/pragmatico/markist-cli/internal/api"
	"github.com/pragmatico/markist-cli/internal/ui"
)

func newCollectionsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "collections [slug | @user/slug]",
		Short: "Browse your collections, or the links inside one",
		Long: `With no argument, lists your collections. With a slug, lists the links in that
collection. Use @user/slug for someone else's collection that is public or
shared with you.`,
		Example: `  markist collections
  markist collections rust-reading
  markist collections @sam/rust-reading`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := signedInClient()
			if err != nil {
				return err
			}
			if len(args) == 0 {
				return runCollectionList(cmd, client)
			}
			return runCollectionShow(cmd, client, args[0])
		},
	}
}

func runCollectionList(cmd *cobra.Command, client *api.Client) error {
	resp, err := client.Collections(cmd.Context())
	if err != nil {
		return err
	}
	if flags.json {
		return ui.WriteJSON(cmd.OutOrStdout(), resp)
	}
	return renderResults(cmd, collectionsToItems(resp.Items, nowFunc()), renderOptions{
		title:    "Your collections",
		emptyMsg: "No collections yet.",
	})
}

func runCollectionShow(cmd *cobra.Command, client *api.Client, ref string) error {
	owner, slug, err := parseCollectionRef(ref)
	if err != nil {
		return err
	}
	resp, err := client.Collection(cmd.Context(), owner, slug)
	if err != nil {
		return err
	}
	if flags.json {
		return ui.WriteJSON(cmd.OutOrStdout(), resp)
	}
	return renderResults(cmd, collectionLinksToItems(resp.Items), renderOptions{
		title:    fmt.Sprintf("%s · @%s", resp.Name, resp.OwnerUsername),
		emptyMsg: "This collection is empty.",
	})
}

// parseCollectionRef splits "slug" or "@user/slug". An empty owner means the
// signed-in user.
func parseCollectionRef(ref string) (owner, slug string, err error) {
	owner, slug, hasOwner := strings.Cut(ref, "/")
	if !hasOwner {
		owner, slug = "", ref
	}
	owner = strings.TrimPrefix(owner, "@")
	if slug == "" || strings.Contains(slug, "/") || (hasOwner && owner == "") {
		return "", "", fmt.Errorf("invalid collection %q: expected a slug or @user/slug", ref)
	}
	return owner, slug, nil
}

func collectionsToItems(items []api.CollectionSummaryDto, now time.Time) []ui.Item {
	out := make([]ui.Item, len(items))
	for i, c := range items {
		links := "links"
		if c.ItemCount == 1 {
			links = "link"
		}
		meta := []string{c.Slug, fmt.Sprintf("%d %s", c.ItemCount, links), c.Visibility}
		if updatedAt, err := time.Parse(time.RFC3339, c.UpdatedAt); err == nil {
			meta = append(meta, ui.RelativeTimeCompact(updatedAt, now))
		}
		out[i] = ui.Item{
			ItemTitle: c.Name,
			URL:       c.MarkistURL,
			Tags:      c.Tags,
			Meta:      strings.Join(meta, " · "),
		}
	}
	return out
}

func collectionLinksToItems(items []api.CollectionItemDto) []ui.Item {
	out := make([]ui.Item, len(items))
	for i, link := range items {
		out[i] = ui.Item{
			ItemTitle:   titleOr(link.Title, link.URL),
			URL:         link.URL,
			Hostname:    hostnameOf(link.URL),
			Tags:        link.Tags,
			ReadMinutes: link.ReadTimeMinutes,
		}
		if link.CuratorNote != nil && *link.CuratorNote != "" {
			out[i].Notes = []string{*link.CuratorNote}
		}
	}
	return out
}
