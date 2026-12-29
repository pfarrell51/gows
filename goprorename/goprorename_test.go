// test driver for gopro rename utility
package goprorename

import (
	"testing"
	"testing/fstest"
)

func TestProcessFile(t *testing.T) {

	fsys := fstest.MapFS{
		"file.go":                {},
		"subfolder/subfolder.go": {},
		"subfolder2/another.go":  {},
		"subfolder2/file.go":     {},
	}
	ProcessFiles(fsys, ".")

}
