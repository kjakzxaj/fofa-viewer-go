package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMergeRootCollectShards_dedupAcrossRoots(t *testing.T) {
	dir := t.TempDir()
	job := "job1"
	r1, _ := SaveRootCollectShard(dir, job, "a.com", []Row{{Host: "x", IP: "1.2.3.4", Port: 80}})
	r2, _ := SaveRootCollectShard(dir, job, "b.com", []Row{{Host: "x", IP: "1.2.3.4", Port: 80}, {Host: "y", IP: "1.2.3.5", Port: 443}})
	if r1 == "" || r2 == "" {
		t.Fatal("save failed")
	}
	merged, n, err := MergeRootCollectShards(dir, job, []string{"a.com", "b.com"})
	if err != nil {
		t.Fatal(err)
	}
	if len(merged) != 2 || n != 2 {
		t.Fatalf("want 2 rows, got %d count=%d", len(merged), n)
	}
	_ = os.RemoveAll(filepath.Join(dir, "collect-stash"))
}