package data

import (
	"strings"
	"testing"
)

func TestRootDomainPhase1Queries_standard(t *testing.T) {
	got := RootDomainPhase1Queries("ztgame.com", CollectScopeStandard)
	if len(got) != 1 {
		t.Fatalf("want 1 query, got %d", len(got))
	}
	if strings.Contains(got[0], "cert.subject") {
		t.Fatalf("standard should omit cert: %s", got[0])
	}
	if got[0] != `domain="ztgame.com"` {
		t.Fatalf("unexpected: %s", got[0])
	}
	if strings.Contains(got[0], "host=") {
		t.Fatalf("must not use host match: %s", got[0])
	}
}

func TestRootDomainPhase1Queries_fullSplit(t *testing.T) {
	got := RootDomainPhase1Queries("a.com", CollectScopeFull)
	if len(got) != 2 {
		t.Fatalf("want 2 segments, got %d", len(got))
	}
	if strings.Contains(got[0], "cert.") {
		t.Fatalf("segment1 should be web only: %s", got[0])
	}
	if !strings.Contains(got[1], "cert.subject") {
		t.Fatalf("segment2 cert: %s", got[1])
	}
}