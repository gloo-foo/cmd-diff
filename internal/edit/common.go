package edit

import "math"

// common returns which lines of a and b are a part of a longest common
// subsequence. The kept lines of a are equal to the kept lines of b.
func common(a, b []int) (keptA, keptB []bool) {
	keptA, keptB = make([]bool, len(a)), make([]bool, len(b))
	box{a: shared(a, b), b: shared(b, a)}.keep(func(x, y position) {
		keptA[x], keptB[y] = true, true
	})
	return keptA, keptB
}

// position is the index of a line in its list.
type position int

// line is a line of a list, and its position there.
type line struct {
	number int
	at     position
}

// shared returns the lines that are in other too. Each other line is no part of
// a common subsequence, so the search does not need it.
func shared(lines, other []int) []line {
	known := map[int]bool{}
	for _, number := range other {
		known[number] = true
	}
	var out []line
	for i, number := range lines {
		if known[number] {
			out = append(out, line{number: number, at: position(i)})
		}
	}
	return out
}

// box is a part of the search: some adjacent lines of each list. The search is
// the one of E. Myers, "An O(ND) Difference Algorithm and Its Variations"
// (1986), in linear space. A point (x, y) of the box is a place after x lines
// of a and y lines of b. A path goes from (0, 0) to the opposite corner. A
// step along one list is an edit, and a diagonal step over two equal lines is
// free.
type box struct{ a, b []line }

// keep calls found for each pair of lines on a path with the fewest edits.
func (b box) keep(found func(x, y position)) {
	b = b.trim(found)
	if len(b.a) == 0 || len(b.b) == 0 {
		return
	}
	x, y := b.middle()
	box{a: b.a[:x], b: b.b[:y]}.keep(found)
	box{a: b.a[x:], b: b.b[y:]}.keep(found)
}

// trim calls found for the equal lines at the start and at the end, and returns
// the box between them.
func (b box) trim(found func(x, y position)) box {
	for len(b.a) > 0 && len(b.b) > 0 && b.a[0].number == b.b[0].number {
		found(b.a[0].at, b.b[0].at)
		b = box{a: b.a[1:], b: b.b[1:]}
	}
	for x, y := len(b.a)-1, len(b.b)-1; x >= 0 && y >= 0 && b.a[x].number == b.b[y].number; x, y = x-1, y-1 {
		found(b.a[x].at, b.b[y].at)
		b = box{a: b.a[:x], b: b.b[:y]}
	}
	return b
}

// middle returns a point near the middle of a path with the fewest edits. The
// box has no equal lines at its start and its end, and no empty side, so the
// path has 2 edits or more, and the point is not a corner.
func (b box) middle() (x, y int) {
	width, height := len(b.a), len(b.b)
	forward := newFrontier(b, func(x, y int) bool { return b.a[x].number == b.b[y].number })
	backward := newFrontier(b, func(x, y int) bool {
		return b.a[width-1-x].number == b.b[height-1-y].number
	})
	for edits := 0; ; edits++ {
		if x, y, isMet := forward.advance(edits, backward); isMet {
			return x, y
		}
		if x, y, isMet := backward.advance(edits, forward); isMet {
			return width - x, height - y
		}
	}
}

// unreachable is the reach of a diagonal that no path is on.
const unreachable = math.MinInt / 2

// frontier is the farthest points that paths with a number of edits reach from
// one corner of a box. A point (x, y) is on the diagonal x-y.
type frontier struct {
	isEqual       func(x, y int) bool
	reach         []int // the x of the farthest point, for each diagonal
	width, height int
}

// newFrontier returns the frontier of a box before the first path. Its one
// point is a step above the corner, so the first path starts in the corner.
func newFrontier(b box, isEqual func(x, y int) bool) frontier {
	width, height := len(b.a), len(b.b)
	f := frontier{isEqual: isEqual, reach: make([]int, width+height+3), width: width, height: height}
	for i := range f.reach {
		f.reach[i] = unreachable
	}
	*f.at(1) = 0
	return f
}

// at returns the place of a diagonal in reach. The diagonals of the box are
// -height to width, and there is one more on each side.
func (f frontier) at(diagonal int) *int { return &f.reach[diagonal+f.height+1] }

// advance adds one edit to each path. If a path meets a path of opposite, which
// starts at the other corner, advance returns the point.
func (f frontier) advance(edits int, opposite frontier) (x, y int, isMet bool) {
	lowest := -edits + 2*max(0, edits-f.height)
	highest := edits - 2*max(0, edits-f.width)
	for diagonal := lowest; diagonal <= highest; diagonal += 2 {
		x := f.extend(diagonal)
		*f.at(diagonal) = x
		if x+*opposite.at(f.width - f.height - diagonal) >= f.width {
			return x, x - diagonal, true
		}
	}
	return 0, 0, false
}

// extend returns the farthest point on a diagonal after one more edit and the
// equal lines behind it. The point can be outside of the box. Then the path has
// met the opposite frontier before, or the opposite one does not come to this
// diagonal.
func (f frontier) extend(diagonal int) int {
	x := max(*f.at(diagonal - 1)+1, *f.at(diagonal + 1))
	for x < f.width && x-diagonal < f.height && f.isEqual(x, x-diagonal) {
		x++
	}
	return x
}
