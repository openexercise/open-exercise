// Package openexercise carries the embedded Open Exercise Schema, vocabularies, and public
// exercise catalogue, so Go applications can validate records and load the catalogue without a
// repository checkout or LLM dependencies.
package openexercise

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"unicode"

	"github.com/openexercise/open-exercise/oes"
)

// Schema is schema/v0/exercise.json, the JSON Schema (draft 2020-12) for an exercise record.
//
//go:embed schema/v0/exercise.json
var Schema []byte

// Vocab holds vocab/v0/*.json, the controlled vocabularies (muscles, joints, equipment, etc.).
//
//go:embed vocab/v0/*.json
var Vocab embed.FS

// Catalogue holds catalogue/exercises/*.json, the Open Exercise Catalogue records.
//
//go:embed catalogue/exercises/*.json
var Catalogue embed.FS

// Type aliases so callers only need to import github.com/openexercise/open-exercise.
type (
	Exercise   = oes.Exercise
	Vocabulary = oes.Vocabulary
	Term       = oes.Term
	Validator  = oes.Validator
)

// NewValidator compiles the embedded Open Exercise Schema and controlled vocabularies.
func NewValidator() (*Validator, error) {
	return oes.NewValidatorFS(Schema, Vocab)
}

// LoadCatalogue decodes every exercise record from the embedded catalogue, sorted by ID.
func LoadCatalogue() ([]Exercise, error) {
	paths, err := fs.Glob(Catalogue, "catalogue/exercises/*.json")
	if err != nil {
		return nil, fmt.Errorf("list catalogue: %w", err)
	}
	slices.Sort(paths)
	out := make([]Exercise, 0, len(paths))
	for _, p := range paths {
		raw, err := Catalogue.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", p, err)
		}
		var ex Exercise
		if err := json.Unmarshal(raw, &ex); err != nil {
			return nil, fmt.Errorf("decode %s: %w", p, err)
		}
		out = append(out, ex)
	}
	return out, nil
}

// Normalize applies the Open Exercise name normalization rule (GUIDE.md): lowercase, punctuation
// replaced by spaces, and runs of whitespace collapsed to a single space.
func Normalize(s string) string {
	var b strings.Builder
	space := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
		} else if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}
