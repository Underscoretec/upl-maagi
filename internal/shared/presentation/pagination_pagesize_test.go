package presentation

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestQueryPageSize(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		query string
		want  int
	}{
		{"", 20},
		{"page_size=50", 50},
		{"limit=30", 30},
		{"page_size=50&limit=30", 50},
		{"page_size=500", 100},
		{"page_size=0", 20},
		{"page_size=abc&limit=15", 15},
		{"page_size=-3", 20},
	}
	for _, c := range cases {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx.Request = httptest.NewRequest("GET", "/x?"+c.query, nil)
		if got := QueryPageSize(ctx, 20, 100); got != c.want {
			t.Errorf("%q: got %d, want %d", c.query, got, c.want)
		}
	}
}
