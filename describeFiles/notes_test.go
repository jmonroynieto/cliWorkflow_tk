package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestSkipDescriptions(t *testing.T) {
	old := record{note: "original", tag: "keep", date: "2025-Feb-10 12:00:00"}
	for _, input := range []string{"\n\n", "   \n\t\n", ""} {
		notes := map[string]record{"first": old}
		reader := bufio.NewReader(strings.NewReader(input))
		if promptNotes(reader, []string{"first", "new"}, notes) {
			t.Errorf("input %q requested a write when all files were skipped", input)
		}
		if len(notes) != 1 || notes["first"] != old {
			t.Errorf("input %q changed the records: %#v", input, notes)
		}
	}
}

func TestSkipThenUpdateDescription(t *testing.T) {
	old := record{note: "original", tag: "keep", date: "2025-Feb-10 12:00:00"}
	notes := map[string]record{"first": old, "second": old}
	reader := bufio.NewReader(strings.NewReader("\nreplacement\nnew tag\n"))
	if !promptNotes(reader, []string{"first", "second"}, notes) {
		t.Fatal("expected an update")
	}
	if notes["first"] != old {
		t.Errorf("skipped entry changed: %#v", notes["first"])
	}
	if got := notes["second"]; got.note != "replacement" || got.tag != "new tag" || got.date == "" {
		t.Errorf("updated entry: %#v", got)
	}
}
