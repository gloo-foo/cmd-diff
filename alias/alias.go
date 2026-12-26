// Package alias provides unprefixed names for the diff command and its flags.
//
//	import diff "github.com/gloo-foo/cmd-diff/alias"
//	diff.Diff(second, diff.Unified)
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-diff"
)

// Option is one setting of [Diff].
type Option = command.Option

// Diff shows the lines that change one input into another one; see the command
// package.
func Diff(second gloo.Source[[]byte], options ...Option) gloo.Command[[]byte, []byte] {
	return command.Diff(second, options...)
}

// -u flag: unified format
const Unified = command.DiffUnified

// default: normal format
const NoUnified = command.DiffNoUnified
