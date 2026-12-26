package command_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	command "github.com/gloo-foo/cmd-diff"
)

// linesOf returns the lines of text, which are separated by spaces.
func linesOf(text string) gloo.Source[[]byte] {
	words := strings.Fields(text)
	lines := make([][]byte, len(words))
	for i, word := range words {
		lines[i] = []byte(word)
	}
	return gloo.SliceSource(lines)
}

func TestDiff(t *testing.T) {
	unified := []command.Option{command.DiffUnified}
	const ten = "1 2 3 4 5 6 7 8 9 10"
	tests := []struct {
		name, first, second string
		options             []command.Option
		want                []string
	}{
		{name: "D1 equal", first: "a b", second: "a b"},
		{name: "D1 equal, unified", first: "a b", second: "a b", options: unified},
		{name: "D1 no lines"},
		{name: "D1 an inserted line is one change", first: "a b c", second: "x a b c", want: []string{"0a1", "> x"}},
		{name: "D2 change", first: "a b c", second: "a B c", want: []string{"2c2", "< b", "---", "> B"}},
		{
			name: "D2 change of more lines", first: "a b c d", second: "a X Y Z d",
			want: []string{"2,3c2,4", "< b", "< c", "---", "> X", "> Y", "> Z"},
		},
		{name: "D2 delete", first: "a b c d", second: "a d", want: []string{"2,3d1", "< b", "< c"}},
		{name: "D2 insert after the end", first: "a", second: "a b c", want: []string{"1a2,3", "> b", "> c"}},
		{name: "D2 delete all", first: "a", want: []string{"1d0", "< a"}},
		{
			name:   "D2 two changes",
			first:  "a b c",
			second: "X b c d",
			want:   []string{"1c1", "< a", "---", "> X", "3a4", "> d"},
		},
		{
			name: "D3 context", first: ten, second: "1 2 3 4 X 6 7 8 9 10", options: unified,
			want: []string{"--- a", "+++ b", "@@ -2,7 +2,7 @@", " 2", " 3", " 4", "-5", "+X", " 6", " 7", " 8"},
		},
		{
			name: "D3 6 equal lines are in one hunk", first: ten, second: "1 X 3 4 5 6 7 8 Y 10", options: unified,
			want: []string{
				"--- a", "+++ b", "@@ -1,10 +1,10 @@",
				" 1", "-2", "+X", " 3", " 4", " 5", " 6", " 7", " 8", "-9", "+Y", " 10",
			},
		},
		{
			name: "D3 7 equal lines are in two hunks", first: ten, second: "1 X 3 4 5 6 7 8 9", options: unified,
			want: []string{
				"--- a", "+++ b",
				"@@ -1,5 +1,5 @@", " 1", "-2", "+X", " 3", " 4", " 5",
				"@@ -7,4 +7,3 @@", " 7", " 8", " 9", "-10",
			},
		},
		{
			name:    "D3 insert into nothing",
			second:  "a",
			options: unified,
			want:    []string{"--- a", "+++ b", "@@ -0,0 +1 @@", "+a"},
		},
		{
			name:    "D3 delete all",
			first:   "a b",
			options: unified,
			want:    []string{"--- a", "+++ b", "@@ -1,2 +0,0 @@", "-a", "-b"},
		},
		{
			name: "the last option counts", first: "a", second: "b",
			options: []command.Option{command.DiffUnified, command.DiffNoUnified},
			want:    []string{"1c1", "< a", "---", "> b"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, err := gloo.From(t.Context(), linesOf(tt.first), command.Diff(linesOf(tt.second), tt.options...)).
				Collect()
			var got []string
			for _, line := range lines {
				got = append(got, string(line))
			}
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

// broken is a source that fails after one line.
type broken struct{ err error }

func (b broken) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, sendErr func(error)) {
		send([]byte("x"))
		sendErr(b.err)
	})
}

// waiting is a source that waits until it stops. Then it closes stopped.
type waiting struct{ stopped chan struct{} }

func (w waiting) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(ctx context.Context, _ func([]byte) bool, _ func(error)) {
		<-ctx.Done()
		close(w.stopped)
	})
}

func TestDiff_ErrorOfAnInput(t *testing.T) {
	wrong := errors.New("wrong")
	for name, inputs := range map[string][2]gloo.Source[[]byte]{
		"first":  {broken{wrong}, linesOf("a")},
		"second": {linesOf("a"), broken{wrong}},
	} {
		t.Run(name, func(t *testing.T) {
			var got []error
			for item := range gloo.From(t.Context(), inputs[0], command.Diff(inputs[1])).Chan() {
				got = append(got, item.Error)
			}
			if len(got) != 1 || !errors.Is(got[0], wrong) {
				t.Errorf("got %v, want one error", got)
			}
		})
	}
}

func TestDiff_StopsTheSecondInput(t *testing.T) {
	tests := []struct {
		from gloo.Source[[]byte]
		name string
	}{
		{name: "after an error of the first input", from: broken{errors.New("wrong")}},
		{name: "when the consumer stops", from: linesOf("a")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			second := waiting{stopped: make(chan struct{})}
			out := gloo.From(t.Context(), tt.from, command.Diff(second))
			out.Discard()
			select {
			case <-second.stopped:
			case <-time.After(10 * time.Second):
				t.Error("the second input did not stop")
			}
		})
	}
}

func TestDiff_StopsWithTheConsumer(t *testing.T) {
	one := gloo.Pipe(command.Diff(linesOf("b")), patterns.Take[[]byte](1))
	got, err := gloo.From(t.Context(), linesOf("a"), one).Collect()
	if err != nil || len(got) != 1 || string(got[0]) != "1c1" {
		t.Errorf("got %q, %v", got, err)
	}
}
