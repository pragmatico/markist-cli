// Package api is the Go mirror of the /api/v1 contract: the DTO shapes
// defined in src/lib/api-v1/dto.ts, the error envelope in
// src/lib/api-auth/errors.ts, and an HTTP client skeleton that talks to
// them. cli/testdata/api/*.json are validated against the TS Zod schemas by
// src/lib/api-v1/contract.test.ts, so the field names and nullability here
// must stay byte-for-byte in sync with dto.ts.
package api

// MatchSource mirrors the MATCH_SOURCES tuple in src/lib/api-v1/dto.ts.
type MatchSource string

// MatchSourceTag, MatchSourceNote, MatchSourceKeyword, MatchSourceEntity,
// and MatchSourceSemantic are the possible MatchSource values.
const (
	MatchSourceTag      MatchSource = "tag"
	MatchSourceNote     MatchSource = "note"
	MatchSourceKeyword  MatchSource = "keyword"
	MatchSourceEntity   MatchSource = "entity"
	MatchSourceSemantic MatchSource = "semantic"
)

// ContentKind mirrors CONTENT_KINDS in src/lib/bookmarks/types.ts.
type ContentKind string

// ContentKindArticle, ContentKindDocs, ContentKindRepo, ContentKindProfile,
// ContentKindFeed, ContentKindVideo, and ContentKindOther are the possible
// ContentKind values.
const (
	ContentKindArticle ContentKind = "article"
	ContentKindDocs    ContentKind = "docs"
	ContentKindRepo    ContentKind = "repo"
	ContentKindProfile ContentKind = "profile"
	ContentKindFeed    ContentKind = "feed"
	ContentKindVideo   ContentKind = "video"
	ContentKindOther   ContentKind = "other"
)

// BookmarkDto mirrors BookmarkDtoSchema (src/lib/api-v1/dto.ts). It never
// carries content_text, embeddings or note bodies.
type BookmarkDto struct {
	ID              string        `json:"id"`
	URL             string        `json:"url"`
	Title           *string       `json:"title"`
	Summary         *string       `json:"summary"`
	Tags            []string      `json:"tags"`
	ReadTimeMinutes *int          `json:"readTimeMinutes"`
	ReadLater       bool          `json:"readLater"`
	ContentKind     *ContentKind  `json:"contentKind"`
	MatchedVia      []MatchSource `json:"matchedVia"`
	CreatedAt       string        `json:"createdAt"`
}

// BookmarkListDto mirrors BookmarkListDtoSchema: items ranked and cut to
// `limit`, `total` counting every match, `truncated` when some were cut.
type BookmarkListDto struct {
	Items     []BookmarkDto `json:"items"`
	Total     int           `json:"total"`
	Truncated bool          `json:"truncated"`
}

// SharedItemDto mirrors SharedItemDtoSchema. Unlike BookmarkDto, notes are
// included here -- they were explicitly shared.
type SharedItemDto struct {
	ShareID    string   `json:"shareId"`
	URL        string   `json:"url"`
	Title      *string  `json:"title"`
	Summary    *string  `json:"summary"`
	Tags       []string `json:"tags"`
	SharedBy   *string  `json:"sharedBy"`
	SharedAt   string   `json:"sharedAt"`
	Notes      []string `json:"notes"`
	MarkistURL string   `json:"markistUrl"`
}

// SharedListDto mirrors SharedListDtoSchema.
type SharedListDto struct {
	Items []SharedItemDto `json:"items"`
}

// MeDto mirrors MeDtoSchema.
type MeDto struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

// TagDto is one entry of TagListDto.
type TagDto struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// TagListDto mirrors TagListDtoSchema.
type TagListDto struct {
	Items []TagDto `json:"items"`
}

// CollectionSummaryDto is one entry of CollectionListDto.
type CollectionSummaryDto struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Tags        []string `json:"tags"`
	Visibility  string   `json:"visibility"`
	ItemCount   int      `json:"itemCount"`
	UpdatedAt   string   `json:"updatedAt"`
	MarkistURL  string   `json:"markistUrl"`
}

// CollectionListDto mirrors CollectionListDtoSchema.
type CollectionListDto struct {
	Items []CollectionSummaryDto `json:"items"`
}

// CollectionItemDto mirrors CollectionItemDtoSchema.
type CollectionItemDto struct {
	URL             string   `json:"url"`
	Title           *string  `json:"title"`
	Summary         *string  `json:"summary"`
	Tags            []string `json:"tags"`
	ReadTimeMinutes *int     `json:"readTimeMinutes"`
	CuratorNote     *string  `json:"curatorNote"`
}

// CollectionDto mirrors CollectionDtoSchema.
type CollectionDto struct {
	Slug          string              `json:"slug"`
	Name          string              `json:"name"`
	Description   *string             `json:"description"`
	OwnerUsername string              `json:"ownerUsername"`
	Tags          []string            `json:"tags"`
	Visibility    string              `json:"visibility"`
	UpdatedAt     string              `json:"updatedAt"`
	MarkistURL    string              `json:"markistUrl"`
	Items         []CollectionItemDto `json:"items"`
}
