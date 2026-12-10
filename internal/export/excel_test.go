package export

import "testing"

func TestSanitizeFilename(t *testing.T) {
	got := SanitizeFilename(`(*)[采集]bad:name`)
	if got != "[采集]bad_name.xlsx" {
		t.Fatalf("got %q", got)
	}
}