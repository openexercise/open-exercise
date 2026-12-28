package openexercise_test

import (
	"testing"

	openexercise "github.com/openexercise/open-exercise"
)

func TestEmbeddedValidatorAndCatalogue(t *testing.T) {
	v, err := openexercise.NewValidator()
	if err != nil {
		t.Fatalf("NewValidator: %v", err)
	}
	if len(v.Vocabs) == 0 {
		t.Fatal("expected controlled vocabularies to load")
	}
	cat, err := openexercise.LoadCatalogue()
	if err != nil {
		t.Fatalf("LoadCatalogue: %v", err)
	}
	if len(cat) < 500 {
		t.Fatalf("expected >500 catalogue exercises, got %d", len(cat))
	}
	raw, err := openexercise.Catalogue.ReadFile("catalogue/exercises/barbell-bench-press.json")
	if err != nil {
		t.Fatalf("read barbell-bench-press.json: %v", err)
	}
	if problems := v.Validate(raw); len(problems) > 0 {
		t.Errorf("barbell-bench-press.json failed validation: %v", problems)
	}
}

func TestNormalize(t *testing.T) {
	if got := openexercise.Normalize("  Barbell Bench-Press (Flat)! "); got != "barbell bench press flat" {
		t.Errorf("Normalize = %q, want %q", got, "barbell bench press flat")
	}
}
