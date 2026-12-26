package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Diff].
type Option = gloo.Option[Settings]

// diffUnifiedFlag selects the unified format (-u).
type diffUnifiedFlag bool

const (
	DiffUnified   diffUnifiedFlag = true
	DiffNoUnified diffUnifiedFlag = false
)

// Settings is what the options of one [Diff] call select.
type Settings struct {
	isUnified diffUnifiedFlag
}

// Configure returns the settings with v in effect.
func (v diffUnifiedFlag) Configure(s Settings) Settings { s.isUnified = v; return s }
