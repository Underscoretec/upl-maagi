package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/documents/domain"
)

// A Typst template version can't be rendered through the HTML path: it fails with a clear error
// instead of compiling Typst source as Handlebars.
func TestRenderHTML_RefusesTypstVersions(t *testing.T) {
	s := &DocumentGenerationService{}
	_, err := s.renderHTML(context.Background(), &domain.TemplateVersion{VersionNumber: 2, Engine: domain.TemplateEngineTypst}, GenerateDocumentRequest{}, nil)
	assert.ErrorIs(t, err, ErrTemplateEngineUnsupported)
}

func TestTemplateVersion_EngineDefaultsToHTML(t *testing.T) {
	assert.Equal(t, domain.TemplateEngineHTML, (&domain.TemplateVersion{}).EngineOrDefault())
	assert.Equal(t, domain.TemplateEngineTypst, (&domain.TemplateVersion{Engine: domain.TemplateEngineTypst}).EngineOrDefault())
}
