package data

import "testing"

func TestURLsFromRows_usesLinkAndDedup(t *testing.T) {
	rows := []Row{
		{Link: "https://a.com/"},
		{Host: "b.com", Protocol: "https", Port: 443},
		{Link: "https://a.com/"},
	}
	got := URLsFromRows(rows)
	if len(got) != 2 {
		t.Fatalf("want 2 urls, got %v", got)
	}
}

func TestLinkForRow_hostWithScheme(t *testing.T) {
	u := LinkForRow(Row{Host: "https://x.com:8443/foo"})
	if u != "https://x.com:8443/foo" {
		t.Fatal(u)
	}
}