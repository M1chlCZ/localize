package store_test

import (
	"errors"
	"testing"

	"github.com/m1chlcz/localize/store"
	"github.com/m1chlcz/localize/workbook"
)

func TestCompareReportsAddedChangedAndDeletedTranslations(t *testing.T) {
	t.Parallel()
	current := store.Snapshot(testState())
	incoming := store.Snapshot(testState())
	setTranslation(&incoming, "de-DE", "page.title", "Guten Tag")
	setStatus(&incoming, "en-GB", "page.subtitle", workbook.StatusDelete, "")
	setStatus(&current, "de-DE", "page.subtitle", workbook.StatusMissing, "")

	diff, err := store.Compare(current, incoming)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if diff.Added != 1 || diff.Changed != 1 || diff.Deleted != 1 {
		t.Fatalf("diff = %#v", diff)
	}
	want := []store.Change{
		{Kind: store.ChangeAdded, Key: "page.subtitle", Locale: "de-DE", New: "Ein Beispiel"},
		{Kind: store.ChangeDeleted, Key: "page.subtitle", Locale: "en-GB", Old: "An example"},
		{Kind: store.ChangeChanged, Key: "page.title", Locale: "de-DE", Old: "Willkommen", New: "Guten Tag"},
	}
	if len(diff.Changes) != len(want) {
		t.Fatalf("changes = %#v", diff.Changes)
	}
	for index := range want {
		if diff.Changes[index] != want[index] {
			t.Fatalf("change %d = %#v, want %#v", index, diff.Changes[index], want[index])
		}
	}
}

func TestCompareIgnoresUnchangedAndMissingCells(t *testing.T) {
	t.Parallel()
	current := store.Snapshot(testState())
	incoming := store.Snapshot(testState())
	setStatus(&incoming, "de-DE", "page.subtitle", workbook.StatusMissing, "")

	diff, err := store.Compare(current, incoming)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if len(diff.Changes) != 0 {
		t.Fatalf("changes = %#v", diff.Changes)
	}
}

func TestCompareRejectsStaleOrMismatchedWorkbooks(t *testing.T) {
	t.Parallel()
	current := store.Snapshot(testState())
	stale := store.Snapshot(testState())
	stale.Revision++
	if _, err := store.Compare(current, stale); !errors.Is(err, store.ErrStale) {
		t.Fatalf("stale error = %v", err)
	}
	stale = store.Snapshot(testState())
	stale.Keys[0].Context = "Other"
	if _, err := store.Compare(current, stale); err == nil {
		t.Fatal("a changed key set was accepted")
	}
	stale = store.Snapshot(testState())
	stale.Locales = stale.Locales[:1]
	if _, err := store.Compare(current, stale); err == nil {
		t.Fatal("a changed locale set was accepted")
	}
}

func TestCoverageReportsMissingRequiredKeys(t *testing.T) {
	t.Parallel()
	state := testState()
	delete(state.Translations["de-DE"], "page.title")
	coverage := store.Coverage(store.Snapshot(state))
	if len(coverage) != 2 {
		t.Fatalf("coverage = %#v", coverage)
	}
	if coverage[0].Locale != "en-GB" || !coverage[0].Complete || coverage[0].Missing != 0 {
		t.Fatalf("en-GB coverage = %#v", coverage[0])
	}
	if coverage[1].Locale != "de-DE" || coverage[1].Missing != 1 ||
		coverage[1].RequiredMissing != 1 || coverage[1].Complete {
		t.Fatalf("de-DE coverage = %#v", coverage[1])
	}
}

func setStatus(item *workbook.Workbook, locale, key, status, value string) {
	for index := range item.Translations {
		if item.Translations[index].Locale == locale && item.Translations[index].Key == key {
			item.Translations[index].Status = status
			item.Translations[index].Translation = value
			return
		}
	}
}
