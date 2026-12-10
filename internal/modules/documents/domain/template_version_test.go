package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	docDomain "maagi/internal/modules/documents/domain"
	"maagi/internal/shared/domain"
)

// newTestTemplateVersion returns a minimal draft TemplateVersion for testing.
func newTestTemplateVersion(t *testing.T) *docDomain.TemplateVersion {
	t.Helper()
	templateID := domain.NewID()
	createdBy := domain.NewID()

	tv, err := docDomain.NewTemplateVersion(
		templateID,
		1,
		"<html>{{content}}</html>",
		createdBy,
	)
	require.NoError(t, err)
	return tv
}

// --- Publish tests ---

func TestPublish_TransitionsFromDraftToPublished(t *testing.T) {
	tv := newTestTemplateVersion(t)
	require.Equal(t, docDomain.VersionDraft, tv.Status)

	publishedBy := domain.NewID()
	err := tv.Publish(publishedBy)

	require.NoError(t, err)
	assert.Equal(t, docDomain.VersionPublished, tv.Status)
	assert.NotNil(t, tv.PublishedAt)
	assert.Equal(t, publishedBy.String(), tv.PublishedBy.String())
}

func TestPublish_IsIdempotent_ReturnsNilWhenAlreadyPublished(t *testing.T) {
	tv := newTestTemplateVersion(t)
	publishedBy := domain.NewID()

	// First publish
	err := tv.Publish(publishedBy)
	require.NoError(t, err)

	firstPublishedAt := tv.PublishedAt

	// Second publish — must not return an error (idempotent).
	err = tv.Publish(publishedBy)
	assert.NoError(t, err)

	// Status must remain published.
	assert.Equal(t, docDomain.VersionPublished, tv.Status)

	// PublishedAt must NOT have been updated by the second call.
	assert.Equal(t, firstPublishedAt, tv.PublishedAt,
		"PublishedAt should not change when Publish is called on an already-published version")
}

func TestPublish_DoesNotUpdatePublishedAtWhenAlreadyPublished(t *testing.T) {
	tv := newTestTemplateVersion(t)
	publishedBy := domain.NewID()

	// First publish — captures the timestamp.
	err := tv.Publish(publishedBy)
	require.NoError(t, err)
	require.NotNil(t, tv.PublishedAt)
	originalTime := *tv.PublishedAt

	// Second publish — the method returns before setting PublishedAt.
	err = tv.Publish(domain.NewID())
	require.NoError(t, err)

	assert.Equal(t, originalTime, *tv.PublishedAt,
		"PublishedAt must equal the timestamp from the first Publish call")
}

func TestRenderableHTML_IncludesCSSContent(t *testing.T) {
	withHead := &docDomain.TemplateVersion{HTMLTemplate: "<html><head><title>x</title></head><body>B</body></html>", CSSContent: "p{color:red}"}
	assert.Equal(t, "<html><head><title>x</title><style>\np{color:red}\n</style>\n</head><body>B</body></html>", withHead.RenderableHTML())

	bare := &docDomain.TemplateVersion{HTMLTemplate: "<div>B</div>", CSSContent: " p{} "}
	assert.Equal(t, "<style>\np{}\n</style>\n<div>B</div>", bare.RenderableHTML())

	noCSS := &docDomain.TemplateVersion{HTMLTemplate: "<div>B</div>"}
	assert.Equal(t, "<div>B</div>", noCSS.RenderableHTML())
}
