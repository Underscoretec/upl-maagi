package customizations

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// ─── Helper merge functions for the tests ──────────────────────────────────────

func mergeString(base, override string) string {
	if override == "" {
		return base
	}
	return override
}

type config struct {
	A string
	B int
}

func mergeConfig(base, override config) config {
	if override.A != "" {
		base.A = override.A
	}
	if override.B != 0 {
		base.B = override.B
	}
	return base
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func TestResolve_OnlyInitial_ReturnsInitial(t *testing.T) {
	ctx := context.Background()
	got, err := Resolve(ctx, Spec[string]{
		Initial: "L0",
		Merge:   mergeString,
		Name:    "test",
	})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "L0" {
		t.Errorf("Resolve: got %q, want %q", got, "L0")
	}
}

func TestResolve_OverridesApplyInOrder(t *testing.T) {
	ctx := context.Background()
	l1 := func(context.Context) (*string, error) { v := "L1"; return &v, nil }
	l2 := func(context.Context) (*string, error) { v := "L2"; return &v, nil }
	l3 := func(context.Context) (*string, error) { v := "L3"; return &v, nil }

	got, err := Resolve(ctx, Spec[string]{
		Initial: "L0",
		Layers:  []LayerFunc[string]{l1, l2, l3},
		Merge:   mergeString,
		Name:    "test",
	})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "L3" {
		t.Errorf("Resolve: got %q, want %q (L3 should win)", got, "L3")
	}
}

func TestResolve_NilLayerSkipped(t *testing.T) {
	ctx := context.Background()
	l1 := func(context.Context) (*string, error) { return nil, nil } // contributes nothing
	l2 := func(context.Context) (*string, error) { v := "L2"; return &v, nil }

	got, err := Resolve(ctx, Spec[string]{
		Initial: "L0",
		Layers:  []LayerFunc[string]{l1, l2},
		Merge:   mergeString,
		Name:    "test",
	})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "L2" {
		t.Errorf("Resolve: got %q, want %q", got, "L2")
	}
}

func TestResolve_FieldByFieldMergePreservesEarlierLayer(t *testing.T) {
	ctx := context.Background()
	l1 := func(context.Context) (*config, error) {
		return &config{A: "from-L1", B: 100}, nil
	}
	// L2 overrides A but leaves B (zero value = don't override)
	l2 := func(context.Context) (*config, error) {
		return &config{A: "from-L2"}, nil
	}

	got, err := Resolve(ctx, Spec[config]{
		Initial: config{},
		Layers:  []LayerFunc[config]{l1, l2},
		Merge:   mergeConfig,
		Name:    "test",
	})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got.A != "from-L2" {
		t.Errorf("Resolve: got A=%q, want %q", got.A, "from-L2")
	}
	if got.B != 100 {
		t.Errorf("Resolve: got B=%d, want 100 (L1 should survive L2's zero value)", got.B)
	}
}

func TestResolve_LayerErrorPropagatesAndDoesNotReturnPartial(t *testing.T) {
	ctx := context.Background()
	sentinel := errors.New("layer-blew-up")
	l1 := func(context.Context) (*string, error) { v := "L1"; return &v, nil }
	l2 := func(context.Context) (*string, error) { return nil, sentinel }
	l3 := func(context.Context) (*string, error) { v := "L3"; return &v, nil } // would have run

	got, err := Resolve(ctx, Spec[string]{
		Initial: "L0",
		Layers:  []LayerFunc[string]{l1, l2, l3},
		Merge:   mergeString,
		Name:    "test",
	})
	if err == nil {
		t.Fatal("Resolve: expected error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("Resolve: error chain does not include sentinel: %v", err)
	}
	if got != "L0" {
		t.Errorf("Resolve: got %q after error, want Initial %q (no partial)", got, "L0")
	}
	if !strings.Contains(err.Error(), "layer 1") {
		t.Errorf("Resolve: error message should identify the failing layer index, got: %v", err)
	}
}

func TestResolve_NoMergeFunc_ReturnsError(t *testing.T) {
	ctx := context.Background()
	_, err := Resolve(ctx, Spec[string]{Initial: "L0", Name: "test"})
	if err == nil {
		t.Fatal("Resolve: expected error when Merge is nil, got none")
	}
	if !strings.Contains(err.Error(), "Merge is required") {
		t.Errorf("Resolve: error should mention missing Merge, got: %v", err)
	}
}

func TestResolve_NilLayerEntryIgnored(t *testing.T) {
	// A nil slot in the Layers slice (not a layer that returns nil — an
	// actual nil func) is skipped without panicking. Defensive — callers
	// that build the layer list conditionally may end up with nil entries.
	ctx := context.Background()
	l2 := func(context.Context) (*string, error) { v := "L2"; return &v, nil }

	got, err := Resolve(ctx, Spec[string]{
		Initial: "L0",
		Layers:  []LayerFunc[string]{nil, l2, nil},
		Merge:   mergeString,
		Name:    "test",
	})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "L2" {
		t.Errorf("Resolve: got %q, want %q", got, "L2")
	}
}
