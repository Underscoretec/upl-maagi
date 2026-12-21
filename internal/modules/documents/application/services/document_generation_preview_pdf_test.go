package services

import (
	"strings"
	"testing"
)

func TestWithPreviewMark(t *testing.T) {
	got := withPreviewMark("<html><body><p>Statement</p></BODY></html>", "PREVIEW")
	if !strings.Contains(got, ">PREVIEW</div></BODY>") {
		t.Errorf("mark not placed before </body>: %s", got)
	}
	if got := withPreviewMark("<p>no body</p>", "A<B"); !strings.HasSuffix(got, ">A&lt;B</div>") {
		t.Errorf("mark not appended and escaped: %s", got)
	}
}
