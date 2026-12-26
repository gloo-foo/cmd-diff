// Package edit finds the shortest way to change one list of lines into another
// one.
package edit

// Range is adjacent lines of a list: the lines from Start up to End, without
// End. The first line is 0.
type Range struct{ Start, End int }

// Len returns the number of lines.
func (r Range) Len() int { return r.End - r.Start }

// Change is lines of the first list to delete, and lines of the second list to
// insert in their place. At most one of the two is empty.
type Change struct{ Delete, Insert Range }

// Changes returns the changes that make first equal to second.
//
//   - E1: The lines between the changes are equal in both lists.
//   - E2: No other changes have fewer lines.
//   - E3: At least one equal line is between two changes.
//   - E4: If equal lines let a change fit at more than one place, it moves to
//     the last place where the other list changes too, or else to the last place
//     of all. All lines to delete move first, and then all lines to insert.
func Changes(first, second [][]byte) []Change {
	a, b := number(first, second)
	keptA, keptB := common(a, b)
	slide(a, keptA, keptB)
	slide(b, keptB, keptA)
	return changesOf(keptA, keptB)
}

// number gives each different line a number, so that lines compare fast.
func number(first, second [][]byte) (a, b []int) {
	numbers := map[string]int{}
	of := func(lines [][]byte) []int {
		out := make([]int, len(lines))
		for i, line := range lines {
			n, isKnown := numbers[string(line)]
			if !isKnown {
				n = len(numbers)
				numbers[string(line)] = n
			}
			out[i] = n
		}
		return out
	}
	return of(first), of(second)
}

// changesOf returns the changes between two lists of which the kept lines are
// equal.
func changesOf(keptA, keptB []bool) []Change {
	var out []Change
	var at Change
	for {
		at = Change{Delete: dropped(keptA, position(at.Delete.End)), Insert: dropped(keptB, position(at.Insert.End))}
		if at.Delete.Len()+at.Insert.Len() > 0 {
			out = append(out, at)
		}
		if at.Delete.End == len(keptA) {
			return out
		}
		at.Delete.End++
		at.Insert.End++
	}
}

// dropped returns the range from start up to the next kept line.
func dropped(kept []bool, start position) Range {
	end := int(start)
	for end < len(kept) && !kept[end] {
		end++
	}
	return Range{Start: int(start), End: end}
}

// around returns the range of lines that are not kept, and that end at the line
// end or start there.
func around(kept []bool, end position) Range {
	start := int(end)
	for start > 0 && !kept[start-1] {
		start--
	}
	return Range{Start: start, End: dropped(kept, end).End}
}

// slide moves the changes of one list, as rule E4 says.
func slide(lines []int, kept, other []bool) {
	s := slider{lines: lines, kept: kept, other: other}
	at := Change{}
	for {
		at = Change{Delete: dropped(kept, position(at.Delete.End)), Insert: dropped(other, position(at.Insert.End))}
		at = s.place(at)
		if at.Delete.End == len(lines) {
			return
		}
		at.Delete.End++
		at.Insert.End++
	}
}

// slider moves changes of a list. The Delete of a change is in this list, and
// its Insert is in the other one. A change can move down by one line if its
// first line is equal to the line after it: then its first line is kept, and
// the line after it is not. It can move up in the same way. A change that
// reaches another one takes it in.
type slider struct {
	lines       []int
	kept, other []bool
}

// place moves a change to the place of rule E4, and returns that place. A change
// that took another one in fits at other places, so it moves again.
func (s slider) place(at Change) Change {
	for length := 0; at.Delete.Len() > length; {
		length = at.Delete.Len()
		at = s.settle(s.up(at))
	}
	return at
}

// up moves a change up as far as possible, and returns its new place.
func (s slider) up(at Change) Change {
	for at.Delete.Start > 0 && s.lines[at.Delete.Start-1] == s.lines[at.Delete.End-1] {
		at = s.raise(at)
	}
	return at
}

// raise moves a change up by one line.
func (s slider) raise(at Change) Change {
	s.kept[at.Delete.Start-1], s.kept[at.Delete.End-1] = false, true
	return Change{
		Delete: around(s.kept, position(at.Delete.End-1)),
		Insert: around(s.other, position(at.Insert.Start-1)),
	}
}

// settle moves a change down from its first place to the last one where the
// other list changes too, or else to the last one of all. It stops where it
// takes another change in.
func (s slider) settle(at Change) Change {
	best := at
	for s.isMovable(at) {
		at = s.lower(at)
		switch {
		case at.Delete.Len() > best.Delete.Len():
			return at
		case at.Insert.Len() > 0 || best.Insert.Len() == 0:
			best = at
		}
	}
	for at.Delete.End > best.Delete.End {
		at = s.raise(at)
	}
	return best
}

// isMovable reports whether a change can move down.
func (s slider) isMovable(at Change) bool {
	return at.Delete.End < len(s.lines) && s.lines[at.Delete.Start] == s.lines[at.Delete.End]
}

// lower moves a change down by one line.
func (s slider) lower(at Change) Change {
	s.kept[at.Delete.Start], s.kept[at.Delete.End] = true, false
	return Change{
		Delete: around(s.kept, position(at.Delete.End)),
		Insert: around(s.other, position(at.Insert.End+1)),
	}
}
