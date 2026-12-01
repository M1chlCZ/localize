package store

import (
	"fmt"
	"slices"
	"strings"

	"github.com/m1chlcz/localize/workbook"
)

// ChangeKind classifies one translation change between a stored snapshot and
// an incoming workbook.
type ChangeKind string

const (
	// ChangeAdded marks a translation that the store did not have.
	ChangeAdded ChangeKind = "added"
	// ChangeChanged marks a translation whose value changed.
	ChangeChanged ChangeKind = "changed"
	// ChangeDeleted marks a translation that the workbook deletes.
	ChangeDeleted ChangeKind = "deleted"
)

// Change is one translation difference.
type Change struct {
	Kind   ChangeKind `json:"kind"`
	Key    string     `json:"key"`
	Locale string     `json:"locale"`
	Old    string     `json:"old"`
	New    string     `json:"new"`
}

// Diff is the result of comparing a stored snapshot with a workbook.
type Diff struct {
	Added   int      `json:"added"`
	Changed int      `json:"changed"`
	Deleted int      `json:"deleted"`
	Changes []Change `json:"changes"`
}

// Compare reports the translation changes that applying incoming would make
// to current. It validates the workbook, rejects a stale revision, and
// requires the same key and locale sets as Merge. Missing cells and unchanged
// translations produce no change; a delete cell produces a deletion only when
// the store holds a value.
func Compare(current, incoming workbook.Workbook) (Diff, error) {
	if err := workbook.Validate(incoming); err != nil {
		return Diff{}, err
	}
	if incoming.Revision != current.Revision {
		return Diff{}, fmt.Errorf("%w: workbook=%d store=%d", ErrStale, incoming.Revision, current.Revision)
	}
	if !sameKeys(current.Keys, incoming.Keys) {
		return Diff{}, fmt.Errorf("workbook keys do not match the store")
	}
	if !sameLocaleCodes(current.Locales, incoming.Locales) {
		return Diff{}, fmt.Errorf("workbook locales do not match the store")
	}
	stored := storedTranslations(current)
	result := Diff{Changes: []Change{}}
	for _, translation := range incoming.Translations {
		old := stored[translation.Locale][translation.Key]
		switch translation.Status {
		case workbook.StatusTranslated:
			if old == translation.Translation {
				continue
			}
			kind := ChangeChanged
			if old == "" {
				kind = ChangeAdded
			}
			result.Changes = append(result.Changes, Change{
				Kind: kind, Key: translation.Key, Locale: translation.Locale,
				Old: old, New: translation.Translation,
			})
		case workbook.StatusDelete:
			if old == "" {
				continue
			}
			result.Changes = append(result.Changes, Change{
				Kind: ChangeDeleted, Key: translation.Key, Locale: translation.Locale, Old: old,
			})
		}
	}
	slices.SortFunc(result.Changes, func(left, right Change) int {
		if order := strings.Compare(left.Key, right.Key); order != 0 {
			return order
		}
		return strings.Compare(left.Locale, right.Locale)
	})
	for _, change := range result.Changes {
		switch change.Kind {
		case ChangeAdded:
			result.Added++
		case ChangeChanged:
			result.Changed++
		case ChangeDeleted:
			result.Deleted++
		}
	}
	return result, nil
}

func storedTranslations(item workbook.Workbook) map[string]map[string]string {
	values := make(map[string]map[string]string)
	for _, translation := range item.Translations {
		if translation.Status != workbook.StatusTranslated || translation.Translation == "" {
			continue
		}
		if values[translation.Locale] == nil {
			values[translation.Locale] = make(map[string]string)
		}
		values[translation.Locale][translation.Key] = translation.Translation
	}
	return values
}

func sameLocaleCodes(left, right []workbook.Locale) bool {
	leftCodes := make([]string, 0, len(left))
	for _, locale := range left {
		leftCodes = append(leftCodes, locale.Code)
	}
	rightCodes := make([]string, 0, len(right))
	for _, locale := range right {
		rightCodes = append(rightCodes, locale.Code)
	}
	slices.Sort(leftCodes)
	slices.Sort(rightCodes)
	return slices.Equal(leftCodes, rightCodes)
}

// LocaleCoverage reports translation coverage for one locale.
type LocaleCoverage struct {
	Locale          string `json:"locale"`
	Total           int    `json:"total"`
	Translated      int    `json:"translated"`
	Missing         int    `json:"missing"`
	RequiredMissing int    `json:"required_missing"`
	Complete        bool   `json:"complete"`
}

// Coverage reports per-locale coverage for every locale in the snapshot. A
// key counts as translated when it has a non-empty translated value.
func Coverage(item workbook.Workbook) []LocaleCoverage {
	required := make(map[string]bool, len(item.Keys))
	for _, key := range item.Keys {
		required[key.Name] = key.Required
	}
	values := storedTranslations(item)
	result := make([]LocaleCoverage, 0, len(item.Locales))
	for _, locale := range item.Locales {
		coverage := LocaleCoverage{Locale: locale.Code, Total: len(item.Keys)}
		for _, key := range item.Keys {
			if values[locale.Code][key.Name] == "" {
				coverage.Missing++
				if required[key.Name] {
					coverage.RequiredMissing++
				}
				continue
			}
			coverage.Translated++
		}
		coverage.Complete = coverage.Missing == 0
		result = append(result, coverage)
	}
	return result
}
