package tool

import (
	"path/filepath"
	"testing"
)

func FuzzValidatePathNoPanic(f *testing.F) {
	for _, seed := range []string{
		"a/b.txt",
		"../outside",
		"/etc/passwd",
		"../../../../",
		"a/./b/../c",
		"",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, p string) {
		got, err := ValidatePath("/workspace", p)
		if err != nil {
			return
		}
		if !filepath.IsAbs(got) {
			t.Fatalf("ValidatePath returned non-absolute path %q for input %q", got, p)
		}
	})
}
