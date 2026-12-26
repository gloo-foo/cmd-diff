// Package command provides diff, which shows the lines that change one input
// into another one.
package command

import (
	"context"

	gloo "github.com/gloo-foo/framework"

	"github.com/gloo-foo/cmd-diff/internal/edit"
)

// Diff compares the lines of its input, which is the first file of diff, with
// the lines of second.
//
//   - D1: The output shows the fewest lines to delete and to insert that change
//     the first input into the second one. Equal inputs have no output.
//   - D2: Without an option, the output has the normal format of diff: a line
//     such as "3,4c3", the deleted lines after "< ", and the inserted lines
//     after "> ". The line "---" is between the two.
//   - D3: DiffUnified (-u) selects the unified format with 3 lines of context.
//     The names in its first two lines are "a" and "b".
//   - D4: patch changes the first input into the second one with each format.
//   - D5: An error of an input is the only output.
//
// Diff holds both inputs in memory. Use gloo.ByteFileSource for a second input
// that is a file.
func Diff(second gloo.Source[[]byte], options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	return gloo.FuncCommand[[]byte, []byte](func(ctx context.Context, in gloo.Stream[[]byte]) gloo.Stream[[]byte] {
		return gloo.GenerateFrom(ctx, in, func(ctx context.Context, send func([]byte) bool, sendErr func(error)) {
			t, err := read(in, second.Stream(ctx))
			if err != nil {
				sendErr(err)
				return
			}
			for _, line := range s.render(t) {
				send(line)
			}
		})
	})
}

// read returns both inputs with the changes between them.
func read(first, second gloo.Stream[[]byte]) (texts, error) {
	lines, err := first.Collect()
	if err != nil {
		return texts{}, err
	}
	others, err := second.Collect()
	if err != nil {
		return texts{}, err
	}
	return texts{first: lines, second: others, changes: edit.Changes(lines, others)}, nil
}
