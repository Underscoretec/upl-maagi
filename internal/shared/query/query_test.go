package query

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func testConfig() FilterConfig {
	return FilterConfig{
		Fields: map[string]FieldConfig{
			"status": {
				Column: "status", Type: TypeEnum,
				Ops:        []Operator{OpEq, OpNe, OpIn},
				EnumValues: []string{"active", "pending", "closed"},
			},
			"property_id": {Column: "property_id", Type: TypeUUID, Ops: []Operator{OpEq, OpIn}},
			"rent":        {Column: "monthly_rent", Type: TypeFloat, Ops: []Operator{OpEq, OpGt, OpGte, OpLt, OpLte}},
			"name":        {Column: "renter_name", Type: TypeString, Ops: []Operator{OpEq, OpLike}},
			"start":       {Column: "start_date", Type: TypeDate, Ops: []Operator{OpGte, OpLte}},
		},
		Sortable: map[string]string{
			"created_at": "created_at",
			"rent":       "monthly_rent",
		},
		SearchColumns: []string{"renter_name", "renter_code"},
		DefaultSort:   "created_at DESC",
	}
}

func ctxWithQuery(rawQuery string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest("GET", "/x?"+rawQuery, nil)
	c.Request = req
	return c
}

func q(params url.Values) *gin.Context { return ctxWithQuery(params.Encode()) }

func TestParse_Defaults(t *testing.T) {
	lq, err := Parse(ctxWithQuery(""), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lq.Pagination.Page != 1 || lq.Pagination.PageSize != 20 {
		t.Fatalf("expected page 1 size 20, got %d/%d", lq.Pagination.Page, lq.Pagination.PageSize)
	}
	if lq.DefaultSort != "created_at DESC" {
		t.Fatalf("DefaultSort not carried: %q", lq.DefaultSort)
	}
	if len(lq.Filters) != 0 {
		t.Fatalf("expected no filters, got %d", len(lq.Filters))
	}
}

func TestParse_EqShorthandAndOp(t *testing.T) {
	lq, err := Parse(ctxWithQuery("status=active&rent=gte:1000"), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lq.Filters) != 2 {
		t.Fatalf("expected 2 filters, got %d", len(lq.Filters))
	}
	found := map[string]Filter{}
	for _, f := range lq.Filters {
		found[f.Column] = f
	}
	if found["status"].Op != OpEq || found["status"].Value != "active" {
		t.Fatalf("status filter wrong: %+v", found["status"])
	}
	if found["monthly_rent"].Op != OpGte {
		t.Fatalf("rent op wrong: %+v", found["monthly_rent"])
	}
	if v, ok := found["monthly_rent"].Value.(float64); !ok || v != 1000 {
		t.Fatalf("rent value wrong: %+v", found["monthly_rent"].Value)
	}
}

func TestParse_In(t *testing.T) {
	lq, err := Parse(ctxWithQuery("status=in:active,pending"), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lq.Filters) != 1 || lq.Filters[0].Op != OpIn {
		t.Fatalf("expected 1 IN filter, got %+v", lq.Filters)
	}
	vals, ok := lq.Filters[0].Value.([]interface{})
	if !ok || len(vals) != 2 {
		t.Fatalf("expected 2 IN values, got %+v", lq.Filters[0].Value)
	}
}

func TestParse_Like(t *testing.T) {
	lq, err := Parse(ctxWithQuery("name=like:smith"), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lq.Filters[0].Value != "smith" {
		t.Fatalf("expected the search text as typed, got %v", lq.Filters[0].Value)
	}
}

func TestBuildWhere_LikeAndSearchUseSearchForms(t *testing.T) {
	lq, err := Parse(ctxWithQuery("name=like:50%25_x&q=Kouam%C3%A9"), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	where, args, _ := lq.BuildWhere(1)
	if !strings.Contains(where, "app.search_key(renter_name) LIKE '%' || app.search_pattern($1) || '%'") {
		t.Fatalf("like filter not rendered as a search-form contains: %s", where)
	}
	if !strings.Contains(where, "app.search_pattern($2)") {
		t.Fatalf("free-text search not rendered as a search-form contains: %s", where)
	}
	if args[0] != "50%_x" || args[1] != "Kouamé" {
		t.Fatalf("expected the texts as typed (the database escapes them), got %v", args)
	}
}

func TestParse_Sort(t *testing.T) {
	lq, err := Parse(ctxWithQuery("sort=rent:desc,created_at"), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lq.Sorts) != 2 {
		t.Fatalf("expected 2 sorts, got %d", len(lq.Sorts))
	}
	if lq.Sorts[0].Column != "monthly_rent" || lq.Sorts[0].Dir != "DESC" {
		t.Fatalf("first sort wrong: %+v", lq.Sorts[0])
	}
	if lq.Sorts[1].Column != "created_at" || lq.Sorts[1].Dir != "ASC" {
		t.Fatalf("second sort wrong: %+v", lq.Sorts[1])
	}
}

func TestParse_Search(t *testing.T) {
	lq, err := Parse(q(url.Values{"q": {"foo bar"}}), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lq.Search != "foo bar" {
		t.Fatalf("search not captured: %q", lq.Search)
	}
	if len(lq.SearchColumns) != 2 {
		t.Fatalf("search columns not carried: %+v", lq.SearchColumns)
	}
}

// TestParse_SearchAlias: the `search` param is accepted as an alias for `q`
// (several frontend services send `search`), and `q` still wins when both exist.
func TestParse_SearchAlias(t *testing.T) {
	lq, err := Parse(q(url.Values{"search": {"R-B9MNF"}}), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lq.Search != "R-B9MNF" {
		t.Fatalf("search alias not captured: %q", lq.Search)
	}

	both, err := Parse(q(url.Values{"q": {"canonical"}, "search": {"alias"}}), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if both.Search != "canonical" {
		t.Fatalf("q should win over search alias: %q", both.Search)
	}
}

func TestParse_Errors(t *testing.T) {
	cases := map[string]string{
		"unknown enum":       "status=nope",
		"bad uuid":           "property_id=not-a-uuid",
		"bad float":          "rent=gte:abc",
		"disallowed op":      "status=gt:active",
		"unsortable field":   "sort=status",
		"bad sort direction": "sort=rent:sideways",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(ctxWithQuery(raw), testConfig()); err == nil {
				t.Fatalf("expected error for %q", raw)
			}
		})
	}
}

func TestBuildWhere(t *testing.T) {
	lq, err := Parse(ctxWithQuery("status=in:active,pending&rent=gte:1000&q=smith"), testConfig())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	where, args, next := lq.BuildWhere(1)
	if where == "" {
		t.Fatal("expected non-empty where")
	}
	// 2 IN args + 1 rent arg + 1 search arg = 4; next = 5
	if len(args) != 4 {
		t.Fatalf("expected 4 args, got %d (%v)", len(args), args)
	}
	if next != 5 {
		t.Fatalf("expected next=5, got %d", next)
	}
}

func TestBuildWhere_Empty(t *testing.T) {
	lq, _ := Parse(ctxWithQuery(""), testConfig())
	where, args, next := lq.BuildWhere(1)
	if where != "" || len(args) != 0 || next != 1 {
		t.Fatalf("expected empty build, got where=%q args=%v next=%d", where, args, next)
	}
}

func TestOrderBySQL(t *testing.T) {
	lq, _ := Parse(ctxWithQuery("sort=rent:desc"), testConfig())
	if got := lq.OrderBySQL(); got != "ORDER BY monthly_rent DESC" {
		t.Fatalf("unexpected order by: %q", got)
	}
	def, _ := Parse(ctxWithQuery(""), testConfig())
	if got := def.OrderBySQL(); got != "ORDER BY created_at DESC" {
		t.Fatalf("expected default sort, got %q", got)
	}
}
