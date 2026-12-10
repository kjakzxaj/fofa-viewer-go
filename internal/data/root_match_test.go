package data

import "testing"

func TestHostnameUnderRoot_rejectsSubstringFalsePositives(t *testing.T) {
	root := "ztgame.com"
	bad := []string{
		"beacon.ztgame.com.video",
		"pay.ztgame.com.ztinfoga.com",
		"zt2mobilemini01.ztgame.com.cn.f5fec485.cdnhwcoem01.com",
		"myztgame.com",
	}
	for _, h := range bad {
		if HostnameUnderRoot(h, root) {
			t.Fatalf("should reject %q under %q", h, root)
		}
	}
	good := []string{"ztgame.com", "www.ztgame.com", "pay.ztgame.com", "api.mobile.ztgame.com"}
	for _, h := range good {
		if !HostnameUnderRoot(h, root) {
			t.Fatalf("should accept %q under %q", h, root)
		}
	}
}

func TestAssetBelongsToAnyRoot_domainField(t *testing.T) {
	roots := []string{"ztgame.com"}
	if AssetBelongsToAnyRoot("beacon.ztgame.com.video", "com.video", roots) {
		t.Fatal("expected reject from screenshot row")
	}
	if !AssetBelongsToAnyRoot("www.ztgame.com", "ztgame.com", roots) {
		t.Fatal("expected official subdomain")
	}
}