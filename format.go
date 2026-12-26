package command

import (
	"fmt"
	"slices"

	"github.com/gloo-foo/cmd-diff/internal/edit"
)

// contextSize is the number of equal lines around a change in the unified
// format.
const contextSize = 3

// texts is both inputs with the changes between them.
type texts struct {
	first, second [][]byte
	changes       []edit.Change
}

// render returns the output lines of the selected format.
func (s Settings) render(t texts) [][]byte {
	switch {
	case len(t.changes) == 0:
		return nil
	case bool(s.isUnified):
		return t.unified()
	default:
		return t.normal()
	}
}

// mark is what the output has in front of a line.
type mark string

// marked returns lines with a mark in front of each.
func marked(m mark, lines [][]byte) [][]byte {
	out := make([][]byte, len(lines))
	for i, line := range lines {
		out[i] = append([]byte(m), line...)
	}
	return out
}

// normal returns the changes in the normal format.
func (t texts) normal() [][]byte {
	out := make([][]byte, 0, 2*len(t.changes))
	for _, c := range t.changes {
		deleted := marked("< ", t.first[c.Delete.Start:c.Delete.End])
		inserted := marked("> ", t.second[c.Insert.Start:c.Insert.End])
		letter, middle := "c", [][]byte{[]byte("---")}
		switch {
		case len(deleted) == 0:
			letter, middle = "a", nil
		case len(inserted) == 0:
			letter, middle = "d", nil
		}
		header := []byte(lineNumbers(c.Delete) + letter + lineNumbers(c.Insert))
		out = append(out, slices.Concat([][]byte{header}, deleted, middle, inserted)...)
	}
	return out
}

// lineNumbers writes a range as "first,last", or as one number. An empty range
// is the number of the line before it.
func lineNumbers(r edit.Range) string {
	if r.Len() < 2 {
		return fmt.Sprint(r.Start + r.Len())
	}
	return fmt.Sprintf("%d,%d", r.Start+1, r.End)
}

// unified returns the changes in the unified format.
func (t texts) unified() [][]byte {
	together := hunks(t.changes)
	parts := make([][][]byte, 0, len(together)+1)
	parts = append(parts, [][]byte{[]byte("--- a"), []byte("+++ b")})
	for _, changes := range together {
		parts = append(parts, t.hunk(changes))
	}
	return slices.Concat(parts...)
}

// hunks puts changes together that have at most 2 contexts of equal lines
// between them.
func hunks(changes []edit.Change) [][]edit.Change {
	var out [][]edit.Change
	start := 0
	for i := 1; i < len(changes); i++ {
		if changes[i].Delete.Start-changes[i-1].Delete.End > 2*contextSize {
			out = append(out, changes[start:i])
			start = i
		}
	}
	return append(out, changes[start:])
}

// hunk returns the lines of changes that belong together, with their context.
func (t texts) hunk(changes []edit.Change) [][]byte {
	first, last := changes[0], changes[len(changes)-1]
	before := min(contextSize, first.Delete.Start)
	after := min(contextSize, len(t.first)-last.Delete.End)
	old := edit.Range{Start: first.Delete.Start - before, End: last.Delete.End + after}
	changed := edit.Range{Start: first.Insert.Start - before, End: last.Insert.End + after}
	out := [][]byte{fmt.Appendf(nil, "@@ -%s +%s @@", span(old), span(changed))}
	at := old.Start
	for _, c := range changes {
		out = append(out, marked(" ", t.first[at:c.Delete.Start])...)
		out = append(out, marked("-", t.first[c.Delete.Start:c.Delete.End])...)
		out = append(out, marked("+", t.second[c.Insert.Start:c.Insert.End])...)
		at = c.Delete.End
	}
	return append(out, marked(" ", t.first[at:old.End])...)
}

// span writes a range as "first,length", or as the first line if the length is
// 1. An empty range starts at the line before it.
func span(r edit.Range) string {
	switch r.Len() {
	case 0:
		return fmt.Sprintf("%d,0", r.Start)
	case 1:
		return fmt.Sprint(r.End)
	default:
		return fmt.Sprintf("%d,%d", r.Start+1, r.Len())
	}
}
