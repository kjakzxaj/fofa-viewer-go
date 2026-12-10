package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/wgpsec/fofa-viewer-go/internal/config"
	"github.com/wgpsec/fofa-viewer-go/internal/data"
	"github.com/wgpsec/fofa-viewer-go/internal/quakeapi"
)

func (a *App) collectQuakeDomains(cfg config.Settings, domains []string, scope string, tab *TabState, count *int, mergeCap int) error {
	if strings.TrimSpace(cfg.QuakeToken) == "" {
		return fmt.Errorf("未配置 Quake API Token，请在「配置 → Quake」中填写")
	}
	client := quakeapi.New(cfg.QuakeAPI)
	ctx := context.Background()
	pageSize := quakeapi.MaxPageSize

	for i, d := range domains {
		if mergeCap > 0 && len(tab.Rows) >= mergeCap {
			a.emitCollect(CollectProgress{Message: fmt.Sprintf("已达合并上限 %d 条，跳过剩余 Quake 根域", mergeCap)})
			break
		}
		queries := data.QuakePhase1Queries(d, scope)
		rootLabel := fmt.Sprintf("Quake 根域 %d/%d [%s]", i+1, len(domains), d)
		for seg, q := range queries {
			if mergeCap > 0 && len(tab.Rows) >= mergeCap {
				break
			}
			label := rootLabel
			if len(queries) > 1 {
				label = fmt.Sprintf("%s — 第 %d/%d 段", rootLabel, seg+1, len(queries))
			}
			start := 0
			for {
				if mergeCap > 0 && len(tab.Rows) >= mergeCap {
					break
				}
				left := pageSize
				if mergeCap > 0 {
					if rem := mergeCap - len(tab.Rows); rem < left {
						left = rem
					}
				}
				if left <= 0 {
					break
				}
				res, err := client.Search(ctx, cfg.QuakeToken, quakeapi.SearchRequest{
					Type:  "service",
					Query: q,
					Start: start,
					Size:  left,
				})
				if err != nil {
					return fmt.Errorf("%s: %w", label, err)
				}
				added := 0
				roots := []string{d}
				for _, qr := range res.Rows {
					row := data.RowFromQuake(qr)
					if !data.AssetBelongsToAnyRoot(row.Host, row.Domain, roots) {
						continue
					}
					before := len(tab.Rows)
					tab.Rows = data.AppendRow(tab.Rows, row, count)
					if len(tab.Rows) > before {
						added++
					}
					if mergeCap > 0 && len(tab.Rows) >= mergeCap {
						break
					}
				}
				a.emitCollect(CollectProgress{
					Phase:   "quake",
					Loaded:  len(tab.Rows),
					Message: fmt.Sprintf("%s — 本页 +%d，合并后 %d 条", label, added, len(tab.Rows)),
				})
				if len(res.Rows) == 0 || len(res.Rows) < left {
					break
				}
				start += len(res.Rows)
			}
		}
	}
	return nil
}