package data

import (
	"strings"
	"testing"
)

func TestParseRootDomains(t *testing.T) {
	in := "example.com\nhttps://www.foo.bar/path\n baz.com,qux.cn "
	got := ParseRootDomains(in)
	want := []string{"example.com", "foo.bar", "baz.com", "qux.cn"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestBuildRootDomainCollectQuery(t *testing.T) {
	q := BuildRootDomainCollectQuery([]string{"a.com"})
	if !strings.Contains(q, `domain="a.com"`) {
		t.Fatalf("missing clause: %s", q)
	}
	multi := BuildRootDomainCollectQuery([]string{"a.com", "b.com"})
	if multi == q {
		t.Fatalf("expected combined groups: %s", multi)
	}
}

func TestPhase1QueriesSplitsManyRoots(t *testing.T) {
	domains := make([]string, 25)
	for i := range domains {
		domains[i] = "example.com"
		domains[i] = strings.ReplaceAll(domains[i], "example", "ex"+string(rune('a'+i)))
	}
	got := Phase1Queries(domains, "", nil)
	if len(got) != 25 {
		t.Fatalf("want 25 requests, got %d", len(got))
	}
}