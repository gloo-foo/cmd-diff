package alias_test

import (
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/testable"

	diff "github.com/gloo-foo/cmd-diff/alias"
)

// The alias package gives the names of the command package without their
// prefix. A wrong name compiles, so the test checks the output of each name.
func TestAlias(t *testing.T) {
	tests := []struct {
		name, want string
		options    []diff.Option
	}{
		{name: "default", want: "1c1"},
		{name: "Unified", want: "--- a", options: []diff.Option{diff.Unified}},
		{name: "NoUnified", want: "1c1", options: []diff.Option{diff.Unified, diff.NoUnified}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			second := gloo.SliceSource([][]byte{[]byte("y")})
			got, err := testable.TestLines(diff.Diff(second, tt.options...), "x\n")
			if err != nil || len(got) == 0 || got[0] != tt.want {
				t.Errorf("got %q, %v, want the first line %q", got, err, tt.want)
			}
		})
	}
}
