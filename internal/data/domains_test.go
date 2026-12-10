package data

import "testing"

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

func TestBuildRootDomainQuery(t *testing.T) {
	q := BuildRootDomainQuery([]string{"a.com", "b.com"})
	if q != `(domain="a.com" || domain="b.com")` {
		t.Fatalf("unexpected query: %s", q)
	}
}