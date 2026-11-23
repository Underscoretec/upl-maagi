package handlers

import (
	"testing"
)

// TODO: Refactor these tests to use interfaces
// The handler currently accepts concrete *services.MagicLinkService
// but tests need to use mocks. Refactor to use interface-based dependency injection.

func TestMagicLinkHandler_RequestMagicLink(t *testing.T) {
	t.Skip("Skipping test - handler needs interface refactoring to support mocking")
}

func TestMagicLinkHandler_VerifyMagicLink(t *testing.T) {
	t.Skip("Skipping test - handler needs interface refactoring to support mocking")
}
