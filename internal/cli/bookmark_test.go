package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/pragmatico/markist-cli/internal/api"
)

const testBookmarkID = "2f0c1a52-6a0f-4a3e-9a52-0f0f3f1f2a11"

// recordingServer answers every bookmark read with one bookmark and records
// each request as "METHOD path?query body".
func recordingServer(t *testing.T) *[]string {
	t.Helper()
	withConfigDir(t)
	var requests []string
	title := "A Great Article"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests = append(requests, strings.TrimSpace(r.Method+" "+r.URL.RequestURI()+" "+string(body)))
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(api.BookmarkDto{ID: testBookmarkID, URL: "https://example.com/a", Title: &title})
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(server.Close)
	t.Setenv("MARKIST_API_URL", server.URL)
	saveTestAuth(t, server.URL)
	return &requests
}

func run(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	cmd.SetArgs(args)
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.ExecuteContext(context.Background())
	return out.String(), err
}

func assertRequests(t *testing.T, got *[]string, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("requests = %q, want %q", *got, want)
	}
}

const (
	lookupRequest = "GET /api/v1/bookmarks/lookup?url=https%3A%2F%2Fexample.com%2Fa"
	itemPath      = "/api/v1/bookmarks/" + testBookmarkID
)

func TestReadAcceptsAURLOrAnID(t *testing.T) {
	requests := recordingServer(t)
	out, err := run(t, newReadCommand(), "https://example.com/a")
	if err != nil {
		t.Fatal(err)
	}
	if out != "Marked as read: A Great Article\n" {
		t.Errorf("out = %q", out)
	}
	assertRequests(t, requests, lookupRequest, "POST "+itemPath+"/read")

	*requests = nil
	if _, err := run(t, newReadCommand(), testBookmarkID); err != nil {
		t.Fatal(err)
	}
	assertRequests(t, requests, "GET "+itemPath, "POST "+itemPath+"/read")
}

func TestEditSendsOnlyChangedFields(t *testing.T) {
	cases := []struct {
		name string
		args []string
		body string
	}{
		{"title", []string{"--title", "New"}, `{"title":"New"}`},
		{"tags with a space", []string{"--tags", "rust, machine learning"}, `{"tags":["rust","machine learning"]}`},
		{"clear tags", []string{"--tags", ""}, `{"tags":[]}`},
		{"clear summary", []string{"--summary", ""}, `{"summary":""}`},
		{"dequeue", []string{"--read-later=false"}, `{"readLater":false}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requests := recordingServer(t)
			if _, err := run(t, newEditCommand(), append([]string{"https://example.com/a"}, c.args...)...); err != nil {
				t.Fatal(err)
			}
			assertRequests(t, requests, lookupRequest, "PATCH "+itemPath+" "+c.body)
		})
	}
}

func TestEditWithNoFlagsSendsNothing(t *testing.T) {
	requests := recordingServer(t)
	if _, err := run(t, newEditCommand(), testBookmarkID); !errors.Is(err, errNothingToEdit) {
		t.Fatalf("err = %v, want errNothingToEdit", err)
	}
	if len(*requests) != 0 {
		t.Fatalf("requests = %q, want none", *requests)
	}
}

func stubDeletePrompt(t *testing.T, interactive, answer bool) {
	t.Helper()
	origPrompt, origConfirm := canPrompt, confirmDelete
	canPrompt = func() bool { return interactive }
	confirmDelete = func(string) (bool, error) { return answer, nil }
	t.Cleanup(func() { canPrompt, confirmDelete = origPrompt, origConfirm })
}

func TestDeleteOnlyHappensAfterConfirmation(t *testing.T) {
	cases := []struct {
		name                string
		interactive, answer bool
		args                []string
		wantErr             error
		wantDeleted         bool
	}{
		{"answered yes", true, true, nil, nil, true},
		{"answered no", true, false, nil, nil, false},
		{"no terminal", false, true, nil, errDeleteNeedsYes, false},
		{"no terminal with --yes", false, false, []string{"--yes"}, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requests := recordingServer(t)
			stubDeletePrompt(t, c.interactive, c.answer)
			_, err := run(t, newDeleteCommand(), append([]string{"https://example.com/a"}, c.args...)...)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			deleted := strings.Contains(strings.Join(*requests, "\n"), "DELETE "+itemPath)
			if deleted != c.wantDeleted {
				t.Fatalf("deleted = %v, want %v (requests %q)", deleted, c.wantDeleted, *requests)
			}
		})
	}
}

func TestNewCommandsRequireLogin(t *testing.T) {
	withConfigDir(t)
	for name, c := range map[string]struct {
		cmd  *cobra.Command
		args []string
	}{
		"read":        {newReadCommand(), []string{testBookmarkID}},
		"edit":        {newEditCommand(), []string{testBookmarkID, "--title", "x"}},
		"delete":      {newDeleteCommand(), []string{testBookmarkID, "--yes"}},
		"tags":        {newTagsCommand(), []string{}},
		"collections": {newCollectionsCommand(), []string{}},
	} {
		if _, err := run(t, c.cmd, c.args...); !errors.Is(err, ErrNotLoggedIn) {
			t.Errorf("%s: err = %v, want ErrNotLoggedIn", name, err)
		}
	}
}

// fixtureServer replays one of the contract fixtures the server's Zod schemas
// are checked against.
func fixtureServer(t *testing.T, wantURI, fixture string) {
	t.Helper()
	withConfigDir(t)
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "api", fixture))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != wantURI {
			t.Errorf("uri = %s, want %s", r.URL.RequestURI(), wantURI)
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(server.Close)
	t.Setenv("MARKIST_API_URL", server.URL)
	saveTestAuth(t, server.URL)
}

func TestTagsOutput(t *testing.T) {
	fixtureServer(t, "/api/v1/tags", "tag-list.json")
	out, err := run(t, newTagsCommand())
	if err != nil {
		t.Fatal(err)
	}
	if want := "   12  machine learning\n    4  rust\n"; out != want {
		t.Fatalf("out = %q, want %q", out, want)
	}
}

func TestCollectionsList(t *testing.T) {
	fixtureServer(t, "/api/v1/collections", "collection-list.json")
	out, err := run(t, newCollectionsCommand())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "1. Rust reading") || !strings.Contains(out, "rust-reading · 2 links · public") {
		t.Fatalf("out = %q", out)
	}
}

func TestCollectionsShowSomeoneElses(t *testing.T) {
	fixtureServer(t, "/api/v1/collections/rust-reading?owner=dev_user", "collection.json")
	out, err := run(t, newCollectionsCommand(), "@dev_user/rust-reading")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "A Tour of Rust Async Runtimes") || !strings.Contains(out, "notes: Start here") {
		t.Fatalf("out = %q", out)
	}
	// An untitled link falls back to its URL.
	if !strings.Contains(out, "2. https://example.com/b") {
		t.Fatalf("out = %q", out)
	}
}

func TestParseCollectionRefRejectsMalformed(t *testing.T) {
	for _, ref := range []string{"", "@sam/", "/slug", "@/slug", "a/b/c"} {
		if _, _, err := parseCollectionRef(ref); err == nil {
			t.Errorf("parseCollectionRef(%q) error = nil, want an error", ref)
		}
	}
}

func TestIDsFlagShowsIDs(t *testing.T) {
	items := samplePlainBookmarks()
	if got := bookmarksToItems(items, true)[0].Description(); !strings.Contains(got, "id: bkm_1") {
		t.Errorf("description = %q, want the id", got)
	}
	if got := bookmarksToItems(items, false)[0].Description(); strings.Contains(got, "bkm_1") {
		t.Errorf("description = %q, want no id", got)
	}
}
