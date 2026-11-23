package scheduling

import "testing"

func TestGenerationScheduleValid(t *testing.T) {
	cases := []struct {
		name string
		in   GenerationSchedule
		ok   bool
	}{
		{"absolute day 25", GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 25}, true},
		{"absolute day 1", GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 1}, true},
		{"absolute day 28", GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 28}, true},
		{"absolute day 0", GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 0}, false},
		{"absolute day 29", GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 29}, false},
		{"relative 14", GenerationSchedule{Mode: GenerationModeRelative, LeadDays: 14}, true},
		{"relative 0", GenerationSchedule{Mode: GenerationModeRelative, LeadDays: 0}, true},
		{"relative 90", GenerationSchedule{Mode: GenerationModeRelative, LeadDays: 90}, true},
		{"relative 91", GenerationSchedule{Mode: GenerationModeRelative, LeadDays: 91}, false},
		{"relative -1", GenerationSchedule{Mode: GenerationModeRelative, LeadDays: -1}, false},
		{"empty mode", GenerationSchedule{}, false},
		{"bogus mode", GenerationSchedule{Mode: "weekly", AbsoluteDay: 3}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.in.Valid()
			if c.ok && err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
			if !c.ok && err == nil {
				t.Fatalf("expected invalid, got nil")
			}
		})
	}
}

func TestGenerationScheduleIsZero(t *testing.T) {
	if !(GenerationSchedule{}).IsZero() {
		t.Fatal("zero value should be IsZero")
	}
	if (GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 25}).IsZero() {
		t.Fatal("set value should not be IsZero")
	}
}

func TestGenerationScheduleToCron(t *testing.T) {
	if c, ok := (GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 25}).ToCron(); !ok || c != "0 8 25 * *" {
		t.Fatalf("absolute 25: want (\"0 8 25 * *\", true), got (%q, %v)", c, ok)
	}
	if c, ok := (GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 28}).ToCron(); !ok || c != "0 8 28 * *" {
		t.Fatalf("absolute 28: want (\"0 8 28 * *\", true), got (%q, %v)", c, ok)
	}
	// Relative mode has no fixed calendar day → not cron-expressible.
	if _, ok := (GenerationSchedule{Mode: GenerationModeRelative, LeadDays: 14}).ToCron(); ok {
		t.Fatal("relative mode should not be cron-expressible")
	}
	// Out-of-range absolute day → not expressible.
	if _, ok := (GenerationSchedule{Mode: GenerationModeAbsolute, AbsoluteDay: 0}).ToCron(); ok {
		t.Fatal("absolute day 0 should not be cron-expressible")
	}
	// The owner default (day 28) renders to its cron.
	if c, ok := DefaultOwnerGenerationSchedule().ToCron(); !ok || c != "0 8 28 * *" {
		t.Fatalf("owner default cron: want \"0 8 28 * *\", got (%q, %v)", c, ok)
	}
}

// Defaults encode the locked axis-F decisions (D2/D4) — guard against drift.
func TestGenerationScheduleDefaults(t *testing.T) {
	r := DefaultRenterGenerationSchedule()
	if r.Mode != GenerationModeAbsolute || r.AbsoluteDay != 25 {
		t.Fatalf("renter default want {absolute,25}, got %+v", r)
	}
	o := DefaultOwnerGenerationSchedule()
	if o.Mode != GenerationModeAbsolute || o.AbsoluteDay != 28 {
		t.Fatalf("owner default want {absolute,28}, got %+v", o)
	}
	if err := r.Valid(); err != nil {
		t.Fatalf("renter default invalid: %v", err)
	}
	if err := o.Valid(); err != nil {
		t.Fatalf("owner default invalid: %v", err)
	}
}
