package edit_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gloo-foo/cmd-diff/internal/edit"
)

// lettersOf returns each letter of text as a line.
func lettersOf(text string) [][]byte { return bytes.Split([]byte(text), nil) }

// show writes changes as "start-end/start-end".
func show(changes []edit.Change) string {
	out := make([]string, len(changes))
	for i, c := range changes {
		out[i] = fmt.Sprintf("%d-%d/%d-%d", c.Delete.Start, c.Delete.End, c.Insert.Start, c.Insert.End)
	}
	return strings.Join(out, " ")
}

func TestChanges(t *testing.T) {
	tests := []struct{ name, first, second, want string }{
		{name: "no lines"},
		{name: "equal", first: "abc", second: "abc"},
		{name: "all inserted", second: "ab", want: "0-0/0-2"},
		{name: "all deleted", first: "ab", want: "0-2/0-0"},
		{name: "nothing in common", first: "ab", second: "xyz", want: "0-2/0-3"},
		{name: "insert at the start", first: "bcd", second: "abcd", want: "0-0/0-1"},
		{name: "insert in the middle", first: "acd", second: "abcd", want: "1-1/1-2"},
		{name: "insert at the end", first: "abc", second: "abcd", want: "3-3/3-4"},
		{name: "delete in the middle", first: "abcd", second: "acd", want: "1-2/1-1"},
		{name: "replace", first: "abc", second: "axc", want: "1-2/1-2"},
		{name: "two changes", first: "abcde", second: "axcdy", want: "1-2/1-2 4-5/4-5"},
		{name: "a moved line", first: "abc", second: "bca", want: "0-1/0-0 3-3/2-3"},
		{name: "E2 the example of Myers", first: "abcabba", second: "cbabac", want: "0-1/0-1 2-3/2-2 5-6/4-4 7-7/5-6"},
		{name: "one line of many", first: "aaaaaDaaaa", second: "aD", want: "1-5/1-1 6-10/2-2"},
		{name: "E4 the last place", first: "xaay", second: "xay", want: "2-3/2-2"},
		{name: "E4 the last place of 2 lines", first: "xababy", second: "xaby", want: "3-5/3-3"},
		{name: "E4 the last place of an insert", first: "xay", second: "xaaay", want: "2-2/2-4"},
		{name: "E4 the last of 2 other changes", first: "paaq", second: "pXaYq", want: "1-1/1-2 2-3/3-4"},
		{name: "E4 next to the other change", first: "paaq", second: "pXaq", want: "1-2/1-2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := show(edit.Changes(lettersOf(tt.first), lettersOf(tt.second))); got != tt.want {
				t.Errorf("Changes(%q, %q) = %q, want %q", tt.first, tt.second, got, tt.want)
			}
		})
	}
}

// longestCommon returns the length of a longest common subsequence, computed
// from the definition.
func longestCommon(first, second [][]byte) int {
	above := make([]int, len(second)+1)
	for _, line := range first {
		row := make([]int, len(second)+1)
		for j, other := range second {
			row[j+1] = max(row[j], above[j+1])
			if bytes.Equal(line, other) {
				row[j+1] = above[j] + 1
			}
		}
		above = row
	}
	return above[len(second)]
}

// check reports each rule that changes breaks.
func check(t *testing.T, first, second [][]byte, changes []edit.Change) {
	t.Helper()
	var result [][]byte
	at, kept := 0, 0
	for i, c := range changes {
		if c.Delete.Len()+c.Insert.Len() == 0 || i > 0 && c.Delete.Start <= at {
			t.Errorf("E3: change %d of %q is empty or not separate", i, show(changes))
		}
		kept += c.Delete.Start - at
		result = slices.Concat(result, first[at:c.Delete.Start], second[c.Insert.Start:c.Insert.End])
		at = c.Delete.End
	}
	kept += len(first) - at
	result = append(result, first[at:]...)
	if !slices.EqualFunc(result, second, bytes.Equal) {
		t.Errorf("E1: %q change %q into %q, want %q", show(changes), first, result, second)
	}
	if want := longestCommon(first, second); kept != want {
		t.Errorf("E2: %d lines stay between %q and %q, want %d", kept, first, second, want)
	}
}

// TestChanges_EachShortList checks the rules for each two lists of up to 5
// lines out of 3.
func TestChanges_EachShortList(t *testing.T) {
	texts := []string{""}
	for start := 0; len(texts[start]) < 5; start++ {
		for _, letter := range "abc" {
			texts = append(texts, texts[start]+string(letter))
		}
	}
	for _, first := range texts {
		for _, second := range texts {
			a, b := lettersOf(first), lettersOf(second)
			changes := edit.Changes(a, b)
			check(t, a, b, changes)
			swapped := swap(changes)
			checkPlace(t, b, swapped)
			if !slices.ContainsFunc(swapped, hasDeleted) {
				checkPlace(t, a, changes) // no insert moved after the deletes
			}
		}
	}
}

// swap returns the changes from the second list to the first one.
func swap(changes []edit.Change) []edit.Change {
	out := make([]edit.Change, len(changes))
	for i, c := range changes {
		out[i] = edit.Change{Delete: c.Insert, Insert: c.Delete}
	}
	return out
}

func hasDeleted(c edit.Change) bool { return c.Delete.Len() > 0 }

// checkPlace reports a change of only one list that breaks rule E4: it can move
// down, or it can move up to a change of the other list.
func checkPlace(t *testing.T, lines [][]byte, changes []edit.Change) {
	t.Helper()
	for i, c := range changes {
		if c.Insert.Len() > 0 {
			continue
		}
		at := c.Delete
		if at.End < len(lines) && bytes.Equal(lines[at.Start], lines[at.End]) {
			t.Errorf("E4: change %d of %q in %q can move down", i, show(changes), lines)
		}
		for at.Start > 0 && bytes.Equal(lines[at.Start-1], lines[at.End-1]) {
			at = edit.Range{Start: at.Start - 1, End: at.End - 1}
			if i > 0 && at.Start == changes[i-1].Delete.End && changes[i-1].Insert.Len() > 0 {
				t.Errorf("E4: change %d of %q in %q can move up to change %d", i, show(changes), lines, i-1)
			}
			if i > 0 && at.Start <= changes[i-1].Delete.End {
				break
			}
		}
	}
}

func FuzzChanges(f *testing.F) {
	f.Add([]byte("abcabba"), []byte("cbabac"))
	f.Fuzz(func(t *testing.T, first, second []byte) {
		if len(first)+len(second) > 2000 {
			t.Skip("the reference needs too much time")
		}
		a, b := bytes.Split(first, nil), bytes.Split(second, nil)
		check(t, a, b, edit.Changes(a, b))
	})
}
