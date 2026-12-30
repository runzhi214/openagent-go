package tool

import "testing"

// The Word tools (word_read/word_write) were removed from the submission
// branch because their DOCX library (github.com/carmel/gooxml) is AGPL-3.0.
func TestNewOfficeToolsExcludesRemovedWordTools(t *testing.T) {
	names := map[string]bool{}
	for _, tl := range NewOfficeTools(t.TempDir()) {
		names[tl.Definition().Name] = true
	}
	for _, removed := range []string{"word_read", "word_write"} {
		if names[removed] {
			t.Errorf("office tool %q must not be registered", removed)
		}
	}
	for _, want := range []string{"excel_read", "excel_write", "pptx_read", "pptx_write"} {
		if !names[want] {
			t.Errorf("office tool %q missing", want)
		}
	}
}
