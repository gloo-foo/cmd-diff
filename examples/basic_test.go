package diff_test

import (
	"context"
	"os"

	gloo "github.com/gloo-foo/framework"
	"github.com/spf13/afero"

	diff "github.com/gloo-foo/cmd-diff/alias"
)

// diffFiles writes the output of diff for the two files of testdata.
func diffFiles(options ...diff.Option) {
	disk := afero.NewOsFs()
	first := gloo.ByteFileSource(disk, []gloo.File{"testdata/file1.txt"})
	second := gloo.ByteFileSource(disk, []gloo.File{"testdata/file2.txt"})
	_, err := gloo.Into(context.Background(), first, diff.Diff(second, options...), gloo.ByteWriteTo(os.Stdout))
	if err != nil {
		panic(err)
	}
}

func ExampleDiff() {
	// diff file1.txt file2.txt
	diffFiles()
	// Output:
	// 2c2
	// < beta
	// ---
	// > BETA
}

func ExampleDiff_unified() {
	// diff -u file1.txt file2.txt
	diffFiles(diff.Unified)
	// Output:
	// --- a
	// +++ b
	// @@ -1,3 +1,3 @@
	//  alpha
	// -beta
	// +BETA
	//  gamma
}
