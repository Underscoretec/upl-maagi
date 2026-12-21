package services

// move_comparison.go — composes the signed move-out condition report (the "état
// des lieux de sortie") from a lease's exit report (move-out) with the move-in
// entry report folded in for comparison, plus meter deltas, keys, general comment,
// and the two-party signatures. This is the data behind the generated document
// type move_condition_report — see docs/proposals/agency/move-out-inspection-and-settlement.md §3.

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MoveComparisonRow is one area/item line: entry (move-in) condition vs exit
// (move-out) condition, with a changed flag. Labels are already localized.
type MoveComparisonRow struct {
	Area    string `json:"area"`
	Item    string `json:"item"`
	Entry   string `json:"entry"`
	Exit    string `json:"exit"`
	Changed bool   `json:"changed"`
	Notes   string `json:"notes"`
}

// MoveComparisonMeter is a utility meter's entry→exit reading with consumption.
type MoveComparisonMeter struct {
	Utility string `json:"utility"`
	Entry   string `json:"entry"`
	Exit    string `json:"exit"`
	Delta   string `json:"delta"`
}

// MoveComparisonKey is a key/badge custody line on the exit (clefs remises).
type MoveComparisonKey struct {
	Label  string `json:"label"`
	Count  int    `json:"count"`
	Action string `json:"action"` // handed_over | returned
}

// MoveComparisonSignature is a party's signature rendered on the état.
type MoveComparisonSignature struct {
	Role     string `json:"role"` // renter | agency
	Name     string `json:"name"`
	Method   string `json:"method"`
	SignedAt string `json:"signed_at"`
}

// MoveComparisonView is the composed exit report / état des lieux de sortie
// (header + comparison rows + meters + keys + general comment + signatures).
type MoveComparisonView struct {
	LeaseID          string                    `json:"lease_id"`
	RenterName       string                    `json:"renter_name"`
	RenterSalutation string                    `json:"renter_salutation,omitempty"`
	PropertyTitle    string                    `json:"property_title"`
	MoveInDate       string                    `json:"move_in_date"`
	MoveOutDate      string                    `json:"move_out_date"`
	HasEntry         bool                      `json:"has_entry"`
	HasExit          bool                      `json:"has_exit"`
	EntrySigned      bool                      `json:"entry_signed"`
	Rows             []MoveComparisonRow       `json:"rows"`
	Meters           []MoveComparisonMeter     `json:"meters"`
	Keys             []MoveComparisonKey       `json:"keys"`
	Signatures       []MoveComparisonSignature `json:"signatures"`
	CommentGeneral   string                    `json:"comment_general"`
	ChangedCount     int                       `json:"changed_count"`
	Language         string                    `json:"language"`
}

// BuildLeaseComparison composes the comparison for a lease: the most recent
// move-in's signed entry report vs the most recent move-out's exit report, plus
// meter deltas. Requires a move-out to exist (the comparison is a move-out
// artifact); the entry report is optional (flagged via HasEntry). Labels are
// localized via the resolved inspection template, then a built-in EN/FR map, then
// humanized. language is "fr" (default) or "en".
func (s *MoveEventService) BuildLeaseComparison(ctx context.Context, tenantID, leaseID sharedDomain.ID, language string) (MoveComparisonView, error) {
	lang := normalizeLang(language)
	if leaseID.IsEmpty() {
		return MoveComparisonView{}, moveInvalid("invalid lease id")
	}

	f := domain.MoveEventFilter{LeaseID: &leaseID, Limit: 100}
	events, _, err := s.repo.List(ctx, tenantID, f)
	if err != nil {
		return MoveComparisonView{}, err
	}

	entryEvent := latestEvent(events, domain.MoveDirectionIn)
	exitEvent := latestEvent(events, domain.MoveDirectionOut)
	if exitEvent == nil {
		return MoveComparisonView{}, moveInvalid("no move-out exists for this lease to compare")
	}

	entryReport, entryMeters := s.loadArtifacts(ctx, tenantID, entryEvent, domain.ConditionReportEntry)
	exitReport, exitMeters := s.loadArtifacts(ctx, tenantID, exitEvent, domain.ConditionReportExit)

	labels := s.buildLabelResolver(ctx, tenantID, lang)

	view := MoveComparisonView{
		LeaseID:          leaseID.String(),
		RenterName:       firstNonEmpty(exitEvent.RenterName, entryEventName(entryEvent)),
		RenterSalutation: firstNonEmpty(exitEvent.RenterSalutation, entryEventSalutation(entryEvent)),
		PropertyTitle:    firstNonEmpty(exitEvent.PropertyTitle, entryEventProperty(entryEvent)),
		MoveInDate:       formatEventDate(entryEvent),
		MoveOutDate:      formatEventDate(exitEvent),
		HasEntry:         entryReport != nil,
		HasExit:          exitReport != nil,
		EntrySigned:      entryReport != nil && entryReport.SignedAt != nil,
		Language:         lang,
	}

	view.Rows = buildComparisonRows(entryReport, exitReport, labels)
	for _, r := range view.Rows {
		if r.Changed {
			view.ChangedCount++
		}
	}
	view.Meters = buildMeterComparison(entryMeters, exitMeters, labels)
	view.CommentGeneral = exitEvent.Notes

	// Keys returned/handed over on the exit (clefs remises).
	if keys, kerr := s.repo.GetKeyCustody(ctx, exitEvent.ID, tenantID); kerr == nil {
		for _, k := range keys {
			view.Keys = append(view.Keys, MoveComparisonKey{Label: k.Label, Count: k.Count, Action: string(k.Action)})
		}
	}

	// Two-party signatures from the exit report.
	if exitReport != nil {
		for _, sig := range exitReport.Signatures {
			signedAt := ""
			if sig.SignedAt != nil {
				signedAt = sig.SignedAt.Format("02/01/2006")
			}
			view.Signatures = append(view.Signatures, MoveComparisonSignature{
				Role: string(sig.Role), Name: sig.SignatoryName, Method: string(sig.Method), SignedAt: signedAt,
			})
		}
	}
	return view, nil
}

// loadArtifacts fetches the report of the given kind + the meter readings for an
// event (nil-safe when the event is nil or has no such report).
func (s *MoveEventService) loadArtifacts(ctx context.Context, tenantID sharedDomain.ID, ev *domain.MoveEvent, kind domain.ConditionReportKind) (*domain.ConditionReport, []*domain.MeterReading) {
	if ev == nil {
		return nil, nil
	}
	var report *domain.ConditionReport
	if reports, err := s.repo.GetConditionReports(ctx, ev.ID, tenantID); err == nil {
		for _, r := range reports {
			if r.Kind == kind {
				report = r
				break
			}
		}
	}
	meters, _ := s.repo.GetMeterReadings(ctx, ev.ID, tenantID)
	return report, meters
}

// buildComparisonRows unions the (area,item) keys of the entry and exit reports,
// ordered by area then item, and localizes each condition. A row is "changed"
// when both sides have a condition and they differ.
func buildComparisonRows(entry, exit *domain.ConditionReport, labels labelResolver) []MoveComparisonRow {
	type cell struct{ condition, notes string }
	entryByKey := map[string]cell{}
	exitByKey := map[string]cell{}
	order := []string{}
	seen := map[string]bool{}
	areaItem := map[string][2]string{}

	add := func(items []domain.ConditionReportItem, dst map[string]cell) {
		for _, it := range items {
			key := it.Area + "\x00" + it.Item
			dst[key] = cell{condition: it.Condition, notes: it.Notes}
			if !seen[key] {
				seen[key] = true
				order = append(order, key)
				areaItem[key] = [2]string{it.Area, it.Item}
			}
		}
	}
	if entry != nil {
		add(entry.Items, entryByKey)
	}
	if exit != nil {
		add(exit.Items, exitByKey)
	}

	// Stable order: area, then item.
	sort.SliceStable(order, func(i, j int) bool {
		a, b := areaItem[order[i]], areaItem[order[j]]
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		return a[1] < b[1]
	})

	rows := make([]MoveComparisonRow, 0, len(order))
	for _, key := range order {
		ai := areaItem[key]
		e := entryByKey[key]
		x := exitByKey[key]
		rows = append(rows, MoveComparisonRow{
			Area:    labels.area(ai[0]),
			Item:    labels.item(ai[1]),
			Entry:   labels.condition(e.condition),
			Exit:    labels.condition(x.condition),
			Changed: e.condition != "" && x.condition != "" && e.condition != x.condition,
			Notes:   firstNonEmpty(x.notes, e.notes),
		})
	}
	return rows
}

// buildMeterComparison unions utilities across entry+exit readings, computing the
// entry→exit consumption delta where both are present.
func buildMeterComparison(entry, exit []*domain.MeterReading, labels labelResolver) []MoveComparisonMeter {
	type mr struct {
		value float64
		unit  string
		set   bool
	}
	entryBy := map[string]mr{}
	exitBy := map[string]mr{}
	order := []string{}
	seen := map[string]bool{}
	index := func(readings []*domain.MeterReading, dst map[string]mr) {
		for _, r := range readings {
			dst[r.Utility] = mr{value: r.Value, unit: r.Unit, set: true}
			if !seen[r.Utility] {
				seen[r.Utility] = true
				order = append(order, r.Utility)
			}
		}
	}
	index(entry, entryBy)
	index(exit, exitBy)
	sort.Strings(order)

	out := make([]MoveComparisonMeter, 0, len(order))
	for _, u := range order {
		e := entryBy[u]
		x := exitBy[u]
		unit := firstNonEmpty(x.unit, e.unit)
		m := MoveComparisonMeter{
			Utility: labels.utility(u),
			Entry:   fmtMeter(e.set, e.value, unit),
			Exit:    fmtMeter(x.set, x.value, unit),
		}
		if e.set && x.set {
			m.Delta = fmtMeter(true, x.value-e.value, unit)
		}
		out = append(out, m)
	}
	return out
}

// ── label resolution ─────────────────────────────────────────────────────────

type labelResolver struct {
	lang       string
	areas      map[string]string
	items      map[string]string
	conditions map[string]string
	utilities  map[string]string
}

func (l labelResolver) area(code string) string      { return l.lookup(l.areas, code) }
func (l labelResolver) item(code string) string      { return l.lookup(l.items, code) }
func (l labelResolver) condition(code string) string { return l.lookup(l.conditions, code) }
func (l labelResolver) utility(code string) string   { return l.lookup(l.utilities, code) }

func (l labelResolver) lookup(m map[string]string, code string) string {
	if code == "" {
		return ""
	}
	if v, ok := m[code]; ok && v != "" {
		return v
	}
	if v, ok := builtinLabel(l.lang, code); ok {
		return v
	}
	return humanize(code)
}

// buildLabelResolver seeds code→label maps from the resolved inspection template
// (honoring any configured Label — e.g. CIE/SODECI meters), so the document's
// labels match what the agency sees in the app.
func (s *MoveEventService) buildLabelResolver(ctx context.Context, tenantID sharedDomain.ID, lang string) labelResolver {
	lr := labelResolver{
		lang:       lang,
		areas:      map[string]string{},
		items:      map[string]string{},
		conditions: map[string]string{},
		utilities:  map[string]string{},
	}
	tpl := s.ResolveInspectionTemplate(ctx, tenantID, false)
	for _, room := range tpl.Rooms {
		if room.Label != "" {
			lr.areas[room.Key] = room.Label
		}
		for _, it := range room.Items {
			if it.Label != "" {
				lr.items[it.Key] = it.Label
			}
		}
	}
	for _, c := range tpl.ConditionScale {
		if c.Label != "" {
			lr.conditions[c.Code] = c.Label
		}
	}
	for _, m := range tpl.Meters {
		if m.Label != "" {
			lr.utilities[m.Code] = m.Label
		}
	}
	return lr
}

// builtinLabel provides EN/FR labels for the platform-default inspection codes
// (the document is server-rendered and cannot reach the FE i18n catalog).
func builtinLabel(lang, code string) (string, bool) {
	fr := map[string]string{
		// areas
		"general": "Général", "entrance": "Entrée", "living": "Séjour", "kitchen": "Cuisine",
		"bedroom": "Chambre", "bathroom": "Salle de bain", "toilet": "Toilettes", "exterior": "Extérieur",
		// items
		"walls": "Murs", "floor": "Sol", "ceiling": "Plafond", "door": "Porte", "windows": "Fenêtres",
		"lighting": "Éclairage", "sink": "Évier", "cabinets": "Meubles de cuisine", "appliances": "Électroménager",
		"closet": "Placard", "shower": "Douche", "furniture": "Mobilier", "balcony": "Balcon", "parking": "Parking",
		// conditions
		"new": "Neuf", "good": "Bon", "worn": "État d'usage", "bad": "Mauvais", "na": "N/D",
		"fair": "Correct", "poor": "Médiocre", "damaged": "Endommagé",
		// utilities
		"electricity": "Électricité", "water": "Eau", "gas": "Gaz",
	}
	en := map[string]string{
		"general": "General", "entrance": "Entrance", "living": "Living room", "kitchen": "Kitchen",
		"bedroom": "Bedroom", "bathroom": "Bathroom", "toilet": "Toilet", "exterior": "Exterior",
		"walls": "Walls", "floor": "Floor", "ceiling": "Ceiling", "door": "Door", "windows": "Windows",
		"lighting": "Lighting", "sink": "Sink", "cabinets": "Cabinets", "appliances": "Appliances",
		"closet": "Closet", "shower": "Shower", "furniture": "Furniture", "balcony": "Balcony", "parking": "Parking",
		"new": "New", "good": "Good", "worn": "Worn", "bad": "Bad", "na": "N/A",
		"fair": "Fair", "poor": "Poor", "damaged": "Damaged",
		"electricity": "Electricity", "water": "Water", "gas": "Gas",
	}
	m := fr
	if lang == "en" {
		m = en
	}
	v, ok := m[code]
	return v, ok
}

// ── small helpers ─────────────────────────────────────────────────────────────

func normalizeLang(lang string) string {
	l := strings.ToLower(strings.TrimSpace(lang))
	if l == "en" {
		return "en"
	}
	return "fr"
}

// latestEvent returns the most recently scheduled/completed event of a direction.
func latestEvent(events []*domain.MoveEvent, dir domain.MoveDirection) *domain.MoveEvent {
	var best *domain.MoveEvent
	for _, e := range events {
		if e.Direction != dir {
			continue
		}
		if best == nil || eventSortTime(e).After(eventSortTime(best)) {
			best = e
		}
	}
	return best
}

func eventSortTime(e *domain.MoveEvent) time.Time {
	if e.CompletedAt != nil {
		return *e.CompletedAt
	}
	if e.ScheduledAt != nil {
		return *e.ScheduledAt
	}
	return e.CreatedAt
}

func formatEventDate(e *domain.MoveEvent) string {
	if e == nil {
		return ""
	}
	t := eventSortTime(e)
	if t.IsZero() {
		return ""
	}
	return t.Format("02/01/2006")
}

func entryEventName(e *domain.MoveEvent) string {
	if e == nil {
		return ""
	}
	return e.RenterName
}

func entryEventSalutation(e *domain.MoveEvent) string {
	if e == nil {
		return ""
	}
	return e.RenterSalutation
}

func entryEventProperty(e *domain.MoveEvent) string {
	if e == nil {
		return ""
	}
	return e.PropertyTitle
}

func fmtMeter(set bool, v float64, unit string) string {
	if !set {
		return "—"
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if unit != "" {
		return s + " " + unit
	}
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// humanize turns a snake/lower code into a Title-cased fallback label.
func humanize(code string) string {
	parts := strings.FieldsFunc(code, func(r rune) bool { return r == '_' || r == '-' })
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, " ")
}
