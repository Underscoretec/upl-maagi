// Command pdfpoc renders the PDF renderer proof-of-concept fixtures through the
// current path (Handlebars + Chromium via the documents rendering package) and
// exports the same data for the other engines. Not production code: see
// docs/proposals/operations/platform-image-versions/pdf-rendering-service.md §9.
//
//	pdfpoc html  -templates configs/reference/document_templates.json -out DIR
//	pdfpoc pdf   -in DIR -out DIR          (Chromium, run in the pdfpoc-chromium image)
//	pdfpoc bench -html FILE -n 20 -burst 50 -conc 2
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	docServices "maagi/internal/modules/documents/application/services"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	sharedDomain "maagi/internal/shared/domain"
	sharedLogger "maagi/internal/shared/infrastructure/logger"
)

type templateFile struct {
	Name     string `json:"name"`
	Versions []struct {
		HTMLTemplate string `json:"html_template"`
		Published    bool   `json:"published"`
	} `json:"versions"`
}

// Options is what the converter receives for one document.
type Options struct {
	PageSize     string `json:"page_size"`
	Orientation  string `json:"orientation"`
	MarginTop    string `json:"margin_top"`
	MarginRight  string `json:"margin_right"`
	MarginBottom string `json:"margin_bottom"`
	MarginLeft   string `json:"margin_left"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: pdfpoc html|pdf|bench ...")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "html":
		err = cmdHTML(os.Args[2:])
	case "pdf":
		err = cmdPDF(os.Args[2:])
	case "bench":
		err = cmdBench(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func brandSettings(pageSize string) *domain.BrandSettings {
	b := domain.NewBrandSettings(sharedDomain.MustParseID("550e8400-e29b-41d4-a716-446655440001"))
	a := agencyBranding()
	b.CompanyName = a["company_name"].(string)
	b.CompanyTagline = a["company_tagline"].(string)
	b.CompanyEmail = a["company_email"].(string)
	b.CompanyPhone = a["company_phone"].(string)
	b.CompanyWebsite = a["company_website"].(string)
	b.CompanyAddress = a["company_address"].(string)
	b.TaxID = a["tax_id"].(string)
	b.PrimaryColor = a["primary_color"].(string)
	b.SecondaryColor = a["secondary_color"].(string)
	b.AccentColor = a["accent_color"].(string)
	b.FooterText = a["footer_text"].(string)
	b.LogoURL = logoDataURI()
	b.StampURL = stampDataURI()
	b.PageSize = pageSize
	return b
}

func cmdHTML(args []string) error {
	fs := flag.NewFlagSet("html", flag.ExitOnError)
	tplPath := fs.String("templates", "configs/reference/document_templates.json", "platform templates")
	agencyDir := fs.String("agency", "docs/proposals/agency/templates", "agency template variants (.hbs + _sample.json)")
	out := fs.String("out", "out", "output directory")
	_ = fs.Parse(args)

	raw, err := os.ReadFile(*tplPath)
	if err != nil {
		return err
	}
	var tpls []templateFile
	if err := json.Unmarshal(raw, &tpls); err != nil {
		return err
	}
	byName := map[string]string{}
	for _, t := range tpls {
		for _, v := range t.Versions {
			if v.Published {
				byName[t.Name] = v.HTMLTemplate
			}
		}
	}

	logger := quietLogger()
	svc, err := rendering.NewRenderingService(logger)
	if err != nil {
		return err
	}
	engine := rendering.NewHandlebarsEngine(logger)
	for _, d := range []string{"html", "data"} {
		if err := os.MkdirAll(filepath.Join(*out, d), 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(*out, "data", "logo.png"), logoPNG(), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*out, "data", "stamp.png"), stampPNG(), 0o644); err != nil {
		return err
	}

	fixtures := allFixtures()
	for _, f := range fixtures {
		if _, ok := byName[f.Template]; !ok {
			return fmt.Errorf("template %q not found", f.Template)
		}
	}
	if *agencyDir != "" {
		af, err := agencyFixtures(*agencyDir, byName)
		if err != nil {
			return err
		}
		fixtures = append(fixtures, af...)
	}
	var failures []string
	for _, f := range fixtures {
		tpl := byName[f.Template]
		// Round-trip through JSON so the data is exactly what a JSON consumer
		// (the Typst port) receives.
		var data map[string]interface{}
		b, _ := json.Marshal(f.Data)
		_ = json.Unmarshal(b, &data)

		branding := brandSettings(f.PageSize)
		rc := rendering.RenderContext{
			Data:     data,
			Branding: branding,
			Language: f.Language,
			Metadata: map[string]interface{}{
				"generated_at":   "2026-11-29T10:00:00Z",
				"document_type":  f.Template,
				"related_entity": "poc",
			},
			Agency: sampleAgency().TemplateData(f.Language),
		}
		html, err := svc.RenderTemplateToHTML(context.Background(), tpl, rc)
		if err != nil {
			// Recorded, not fatal: a template that fails today is a finding.
			failures = append(failures, fmt.Sprintf("%s\t%v", f.ID, err))
			fmt.Printf("%-40s FAILED on the current path: %v\n", f.ID, err)
			continue
		}
		opts := rendering.DefaultPDFOptions()
		opts.PageSize = branding.PageSize
		opts.Orientation = branding.PageOrientation
		opts = overrideFromPageCSS(html, opts)
		o := Options{opts.PageSize, opts.Orientation, opts.MarginTop, opts.MarginRight, opts.MarginBottom, opts.MarginLeft}
		if err := os.WriteFile(filepath.Join(*out, "html", f.ID+".html"), []byte(html), 0o644); err != nil {
			return err
		}
		ob, _ := json.MarshalIndent(o, "", "  ")
		if err := os.WriteFile(filepath.Join(*out, "html", f.ID+".json"), ob, 0o644); err != nil {
			return err
		}

		// Data for the Typst port: the same data, with amounts and dates
		// formatted by the Go helpers (proposal §4.3).
		addFormatted(engine, data, f.Language)
		ab := agencyBranding()
		ab["logo"] = "logo.png"
		td := map[string]interface{}{"language": f.Language, "page_size": f.PageSize, "branding": ab, "data": data,
			"agency": sampleAgency().TemplateData(f.Language)}
		tb, _ := json.MarshalIndent(td, "", "  ")
		if err := os.WriteFile(filepath.Join(*out, "data", f.ID+".json"), tb, 0o644); err != nil {
			return err
		}
		fmt.Printf("%-40s %s %s\n", f.ID, o.PageSize, o.MarginTop)
	}
	return os.WriteFile(filepath.Join(*out, "html-failures.tsv"), []byte(strings.Join(failures, "\n")+"\n"), 0o644)
}

// agencyFixtures adds the agency template variants kept in the repo (the .hbs
// files agencies load through Setup Template), each with its sample data, in
// French on A4. Templates are registered in byName under "agency:<file>".
func agencyFixtures(dir string, byName map[string]string) ([]Fixture, error) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.hbs"))
	sort.Strings(files)
	sampleFor := map[string]string{
		"rent_notice_modern":      "rental_invoice_sample.json",
		"renter_statement_modern": "renter_account_statement_sample.json",
	}
	var out []Fixture
	for _, f := range files {
		base := strings.TrimSuffix(filepath.Base(f), ".hbs")
		sample, ok := sampleFor[base]
		if !ok {
			key := strings.TrimSuffix(strings.TrimSuffix(base, "_stamped"), "_modern")
			sample = key + "_sample.json"
		}
		raw, err := os.ReadFile(filepath.Join(dir, sample))
		if err != nil {
			fmt.Printf("%-40s skipped: no sample data (%s)\n", base, sample)
			continue
		}
		var data map[string]interface{}
		if err := json.Unmarshal(raw, &data); err != nil {
			return nil, fmt.Errorf("%s: %w", sample, err)
		}
		tpl, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		name := "agency:" + base
		byName[name] = string(tpl)
		out = append(out, Fixture{ID: "agency_" + base + "_fr", Template: name, Language: "fr", PageSize: "A4", Data: data})

		// Scenario samples next to the main one (<sample>_<case>.json), e.g. a
		// cheque part-payment receipt: one more fixture each.
		variants, _ := filepath.Glob(filepath.Join(dir, strings.TrimSuffix(sample, ".json")+"_*.json"))
		sort.Strings(variants)
		for _, v := range variants {
			scenario := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(v), strings.TrimSuffix(sample, ".json")+"_"), ".json")
			raw, err := os.ReadFile(v)
			if err != nil {
				return nil, err
			}
			var vd map[string]interface{}
			if err := json.Unmarshal(raw, &vd); err != nil {
				return nil, fmt.Errorf("%s: %w", filepath.Base(v), err)
			}
			out = append(out, Fixture{ID: "agency_" + base + "_fr_" + scenario, Template: name, Language: "fr", PageSize: "A4", Data: vd})
		}
	}
	return out, nil
}

var notMoney = map[string]bool{"penaltyRate": true, "quantity": true, "noticeDays": true}
var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// addFormatted adds key_fmt next to every amount and ISO date, formatted by
// the Handlebars helpers so FCFA and dates are formatted in one place.
func addFormatted(e *rendering.HandlebarsEngine, v interface{}, lang string) {
	switch x := v.(type) {
	case map[string]interface{}:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		for _, k := range keys {
			switch val := x[k].(type) {
			case float64:
				if !notMoney[k] {
					x[k+"_fmt"] = renderSnippet(e, `{{formatCurrency v "XOF"}}`, val, lang)
				}
			case string:
				if isoDate.MatchString(val) {
					x[k+"_fmt"] = renderSnippet(e, `{{formatDate v "DD/MM/YYYY"}}`, val, lang)
				}
			default:
				addFormatted(e, val, lang)
			}
		}
	case []interface{}:
		for _, it := range x {
			addFormatted(e, it, lang)
		}
	}
}

func renderSnippet(e *rendering.HandlebarsEngine, tpl string, v interface{}, lang string) string {
	s, err := e.Render(tpl, &rendering.RenderContext{Data: map[string]interface{}{"v": v}, Language: lang})
	if err != nil {
		return fmt.Sprint(v)
	}
	return s
}

// overrideFromPageCSS mirrors the rendering package's private helper so the
// options file records what Chromium is given.
var rePageSize = regexp.MustCompile(`(?i)@page\s*\{[^}]*size\s*:\s*([A-Za-z0-9]+)(?:\s+(landscape|portrait))?\s*;`)
var rePageMargin = regexp.MustCompile(`(?i)@page\s*\{[^}]*margin\s*:\s*(\d+(?:mm|px|in|cm)?)\s*;`)

func overrideFromPageCSS(html string, o rendering.PDFGenerationOptions) rendering.PDFGenerationOptions {
	m := rePageSize.FindStringSubmatch(html)
	if len(m) < 2 {
		return o
	}
	switch strings.ToUpper(m[1]) {
	case "A4":
		o.PageSize = "A4"
	case "A5":
		o.PageSize = "A5"
	case "LETTER":
		o.PageSize = "Letter"
	case "LEGAL":
		o.PageSize = "Legal"
	}
	if len(m) >= 3 && m[2] != "" {
		o.Orientation = strings.ToLower(m[2])
	}
	if mm := rePageMargin.FindStringSubmatch(html); len(mm) >= 2 {
		v := mm[1]
		if v == "0" {
			v = "0mm"
		}
		o.MarginTop, o.MarginRight, o.MarginBottom, o.MarginLeft = v, v, v, v
	}
	return o
}

func loadOptions(path string) (rendering.PDFGenerationOptions, error) {
	opts := rendering.DefaultPDFOptions()
	b, err := os.ReadFile(path)
	if err != nil {
		return opts, err
	}
	var o Options
	if err := json.Unmarshal(b, &o); err != nil {
		return opts, err
	}
	opts.PageSize, opts.Orientation = o.PageSize, o.Orientation
	opts.MarginTop, opts.MarginRight, opts.MarginBottom, opts.MarginLeft = o.MarginTop, o.MarginRight, o.MarginBottom, o.MarginLeft
	return opts, nil
}

func cmdPDF(args []string) error {
	fs := flag.NewFlagSet("pdf", flag.ExitOnError)
	in := fs.String("in", "out/html", "directory of .html + .json")
	out := fs.String("out", "out/chromium", "output directory")
	_ = fs.Parse(args)
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	svc, err := rendering.NewRenderingService(quietLogger())
	if err != nil {
		return err
	}
	files, _ := filepath.Glob(filepath.Join(*in, "*.html"))
	sort.Strings(files)
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".html")
		html, _ := os.ReadFile(f)
		opts, err := loadOptions(strings.TrimSuffix(f, ".html") + ".json")
		if err != nil {
			return err
		}
		start := time.Now()
		pdf, err := svc.RenderHTMLToPDF(context.Background(), string(html), opts)
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		if err := os.WriteFile(filepath.Join(*out, id+".pdf"), pdf, 0o644); err != nil {
			return err
		}
		fmt.Printf("%-40s %6d ms %7d bytes\n", id, time.Since(start).Milliseconds(), len(pdf))
	}
	return nil
}

// cmdBench measures one document: n sequential renders, then a burst at the
// given concurrency. The process render gate is sized so the bulk slots equal
// -conc (concurrency+1, one kept for on-screen requests, as in production).
func cmdBench(args []string) error {
	fs := flag.NewFlagSet("bench", flag.ExitOnError)
	htmlPath := fs.String("html", "", "HTML file")
	n := fs.Int("n", 20, "sequential renders")
	burst := fs.Int("burst", 50, "documents in the burst (0 = none)")
	conc := fs.Int("conc", 2, "burst concurrency")
	_ = fs.Parse(args)
	os.Setenv("PDF_RENDER_CONCURRENCY", fmt.Sprint(*conc+1))

	html, err := os.ReadFile(*htmlPath)
	if err != nil {
		return err
	}
	opts, err := loadOptions(strings.TrimSuffix(*htmlPath, ".html") + ".json")
	if err != nil {
		return err
	}
	svc, err := rendering.NewRenderingService(quietLogger())
	if err != nil {
		return err
	}
	ctx := rendering.WithBulkRender(context.Background())
	res := map[string]interface{}{"engine": "chromium", "conc": *conc}

	if *n > 0 {
		var lat []float64
		for i := 0; i < *n; i++ {
			s := time.Now()
			if _, err := svc.RenderHTMLToPDF(ctx, string(html), opts); err != nil {
				return err
			}
			lat = append(lat, float64(time.Since(s).Microseconds())/1000)
		}
		res["single_ms"] = summary(lat)
	}
	if *burst > 0 {
		var mu sync.Mutex
		var lat []float64
		var wg sync.WaitGroup
		jobs := make(chan int)
		errs := 0
		start := time.Now()
		for w := 0; w < *conc; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range jobs {
					s := time.Now()
					_, err := svc.RenderHTMLToPDF(ctx, string(html), opts)
					mu.Lock()
					if err != nil {
						errs++
					} else {
						lat = append(lat, float64(time.Since(s).Microseconds())/1000)
					}
					mu.Unlock()
				}
			}()
		}
		for i := 0; i < *burst; i++ {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		res["burst"] = map[string]interface{}{
			"n": *burst, "errors": errs, "wall_s": time.Since(start).Seconds(),
			"latency_ms": summary(lat),
		}
	}
	b, _ := json.Marshal(res)
	fmt.Println(string(b))
	return nil
}

func quietLogger() sharedDomain.Logger {
	l, err := sharedLogger.NewDomainLogger("error", "production")
	if err != nil {
		return sharedLogger.NewDefaultDomainLogger()
	}
	return l
}

func summary(v []float64) map[string]float64 {
	if len(v) == 0 {
		return nil
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	q := func(p float64) float64 {
		i := int(p*float64(len(s)-1) + 0.5)
		return s[i]
	}
	return map[string]float64{"p50": q(0.5), "p95": q(0.95), "max": s[len(s)-1], "min": s[0]}
}

// sampleAgency is the agency object every fixture renders with: legal
// details and collection accounts as an agency records them in Agency
// Configuration (AGIRE Group's letterhead and RIBs; the Mobile Money number is
// made up).
func sampleAgency() *docServices.AgencyDocumentDetails {
	return &docServices.AgencyDocumentDetails{
		Name:      "AGIRE Group",
		LegalName: "AGIRE Group",
		Street:    "Cocody 2 Plateaux, Cité les Vallons, Immeuble Sirocco",
		City:      "Abidjan",
		Legal: map[string]any{
			"legal_form": "sarl", "share_capital": float64(1000000), "identification": "separate",
			"rccm": "CI-ABJ-2005-B-3439", "ncc": "0532236X", "postal_box": "22 BP 278 Abidjan 22",
			"representative_name": "KOUAME Koutou René", "representative_title": "Gérant",
		},
		LegalLabels:     map[string]string{"legal_form": "SARL"},
		CapitalCurrency: "FCFA",
		CollectionAccounts: []docServices.AgencyCollectionAccount{
			{Kind: "bank_transfer", Label: "BNI", IsPrimary: true, Details: map[string]string{
				"bank_name": "BNI", "account_name": "AGIRE GROUP", "bank_code": "CI092", "branch_code": "01009",
				"account_number": "003395090008", "rib_key": "74", "iban": "CI93 CI09 2010 0900 3395 0900 0874", "swift_code": "CSSSCIABXXX"}},
			{Kind: "bank_transfer", Label: "Orabank", Details: map[string]string{
				"bank_name": "Orabank", "account_name": "AGIRE GROUP", "bank_code": "CI121", "branch_code": "01301",
				"account_number": "030416607001", "rib_key": "71", "swift_code": "ORBKCIAB"}},
			{Kind: "mobile_money", Label: "Orange Money", Details: map[string]string{
				"provider": "orange_money", "phone": "+225 07 00 00 00 00", "account_name": "AGIRE GROUP"}},
		},
	}
}
