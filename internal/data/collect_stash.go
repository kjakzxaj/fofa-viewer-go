package data

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var stashNameSanitizer = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// CollectStashDir returns a per-job directory under the app base dir.
func CollectStashDir(baseDir, jobID string) string {
	return filepath.Join(baseDir, "collect-stash", jobID)
}

func rootShardPath(dir, root string) string {
	name := stashNameSanitizer.ReplaceAllString(strings.ToLower(strings.TrimSpace(root)), "_")
	if name == "" {
		name = "root"
	}
	return filepath.Join(dir, name+".json")
}

type rootCollectShard struct {
	Root    string    `json:"root"`
	Rows    []Row     `json:"rows"`
	SavedAt time.Time `json:"savedAt"`
}

// SaveRootCollectShard writes one root domain's rows to disk.
func SaveRootCollectShard(baseDir, jobID, root string, rows []Row) (string, error) {
	dir := CollectStashDir(baseDir, jobID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := rootShardPath(dir, root)
	shard := rootCollectShard{
		Root:    root,
		Rows:    append([]Row(nil), rows...),
		SavedAt: time.Now().UTC(),
	}
	raw, err := json.Marshal(shard)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

// MergeRootCollectShards loads all root shards and deduplicates into one table.
func MergeRootCollectShards(baseDir, jobID string, roots []string) ([]Row, int, error) {
	dir := CollectStashDir(baseDir, jobID)
	var merged []Row
	count := 0
	for _, root := range roots {
		path := rootShardPath(dir, root)
		raw, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, 0, fmt.Errorf("读取 %s 缓存失败: %w", root, err)
		}
		var shard rootCollectShard
		if err := json.Unmarshal(raw, &shard); err != nil {
			return nil, 0, fmt.Errorf("解析 %s 缓存失败: %w", root, err)
		}
		for _, row := range shard.Rows {
			merged = dedupTable(merged, row, &count)
		}
	}
	if len(merged) == 0 {
		entries, _ := os.ReadDir(dir)
		if len(entries) > 0 {
			return nil, 0, fmt.Errorf("未找到可合并的缓存文件")
		}
	}
	return merged, count, nil
}

// RemoveCollectStash removes a job's stash directory (best-effort).
func RemoveCollectStash(baseDir, jobID string) {
	_ = os.RemoveAll(CollectStashDir(baseDir, jobID))
}