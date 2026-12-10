package main

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/wgpsec/fofa-viewer-go/internal/config"
	"github.com/wgpsec/fofa-viewer-go/internal/data"
	"github.com/wgpsec/fofa-viewer-go/internal/fofa"
)

type RootDomainCollectRequest struct {
	DomainsText     string   `json:"domainsText"`
	ExcludeHoneypot bool     `json:"excludeHoneypot"`
	Full            bool     `json:"full"`
	Fields          []string `json:"fields"`
}

type CollectProgress struct {
	Loaded  int    `json:"loaded"`
	Total   int    `json:"total"`
	Page    int    `json:"page"`
	Pages   int    `json:"pages"`
	Message string `json:"message"`
}

func (a *App) IsCollecting() bool {
	return a.collecting.Load()
}

// StartRootDomainCollect fetches all FOFA pages for the given root domain(s) asynchronously.
func (a *App) StartRootDomainCollect(req RootDomainCollectRequest) error {
	if !a.collecting.CompareAndSwap(false, true) {
		return fmt.Errorf("已有采集任务在进行中，请稍候")
	}
	domains := data.ParseRootDomains(req.DomainsText)
	if len(domains) == 0 {
		a.collecting.Store(false)
		return fmt.Errorf("请填写至少一个有效的根域名")
	}
	go a.runRootDomainCollect(domains, req)
	return nil
}

func (a *App) runRootDomainCollect(domains []string, req RootDomainCollectRequest) {
	defer a.collecting.Store(false)

	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()

	domainQuery := data.BuildRootDomainQuery(domains)
	_, apiQuery := data.BuildQuery(domainQuery, req.ExcludeHoneypot)
	tabTitle := data.RootCollectTabTitle(domains)
	if req.ExcludeHoneypot {
		tabTitle = "(*)" + tabTitle
	}

	client := fofa.NewClient(cfg)
	client.SetAdditionalFields(req.Fields)

	tab := &TabState{
		ID:      fmt.Sprintf("tab-%d", time.Now().UnixNano()),
		Title:   tabTitle,
		Query:   apiQuery,
		Loading: true,
	}
	a.emitCollect(CollectProgress{Message: fmt.Sprintf("开始采集 %d 个根域资产…", len(domains))})

	next := ""
	page := 0
	count := 0

	for {
		page++
		url := client.SearchURL(apiQuery, req.Full, next)
		code, body, err := client.Get(url)
		if err != nil && code != 200 {
			if page == 1 {
				runtime.EventsEmit(a.ctx, "collect-error", err.Error())
				return
			}
			time.Sleep(time.Second)
			code, body, err = client.Get(url)
			if err != nil && code != 200 {
				break
			}
		}
		if code != 200 {
			if page == 1 {
				runtime.EventsEmit(a.ctx, "collect-error", body)
				return
			}
			break
		}

		rows, err := data.ParseResponse(body, req.Fields, &count, false, nil, nil, &tab.Rows)
		if err != nil {
			runtime.EventsEmit(a.ctx, "collect-error", err.Error())
			return
		}
		tab.Rows = rows

		var resp data.APIResponse
		_ = json.Unmarshal([]byte(body), &resp)
		if resp.Error {
			runtime.EventsEmit(a.ctx, "collect-error", resp.ErrMsg)
			return
		}
		total := resp.Size
		tab.Total = total
		tab.Loaded = len(tab.Rows)
		tab.RowCount = count
		tab.Next = resp.Next

		pageSize := cfg.MaxSize
		if pageSize <= 0 {
			pageSize = 100
		}
		pages := int(math.Ceil(float64(total) / float64(pageSize)))
		if pages < 1 {
			pages = 1
		}
		a.emitCollect(CollectProgress{
			Loaded:  tab.Loaded,
			Total:   total,
			Page:    page,
			Pages:   pages,
			Message: fmt.Sprintf("采集中：已加载 %d / %d 条（第 %d / %d 页）", tab.Loaded, total, page, pages),
		})

		if resp.Next == "" || page*pageSize >= total {
			break
		}
		next = resp.Next
		time.Sleep(300 * time.Millisecond)
	}

	tab.Page = page
	tab.HasMore = false
	tab.Loading = false

	a.mu.Lock()
	a.tabs[tab.ID] = tab
	a.history = appendUnique(a.history, tab.Title)
	a.mu.Unlock()

	if cfg.CheckStatus {
		go a.emitQuota()
	}

	runtime.EventsEmit(a.ctx, "collect-done", tab)
	a.emitCollect(CollectProgress{
		Loaded:  tab.Loaded,
		Total:   tab.Total,
		Page:    page,
		Pages:   page,
		Message: fmt.Sprintf("采集完成：FOFA 报告 %d 条，去重后 %d 条", tab.Total, tab.Loaded),
	})
}

func (a *App) emitCollect(p CollectProgress) {
	runtime.EventsEmit(a.ctx, "collect-progress", p)
}

// ReloadConfig refreshes in-memory settings from config.properties.
func (a *App) ReloadConfig() error {
	cfg, err := config.Load(a.baseDir)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.cfg = cfg
	a.mu.Unlock()
	return nil
}