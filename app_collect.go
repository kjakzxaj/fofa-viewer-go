package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	certutil "github.com/wgpsec/fofa-viewer-go/internal/cert"
	"github.com/wgpsec/fofa-viewer-go/internal/config"
	"github.com/wgpsec/fofa-viewer-go/internal/data"
	"github.com/wgpsec/fofa-viewer-go/internal/favicon"
	"github.com/wgpsec/fofa-viewer-go/internal/fofa"
)

type RootDomainCollectRequest struct {
	DomainsText     string   `json:"domainsText"`
	CustomQuery     string   `json:"customQuery"`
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
	Phase   string `json:"phase"`
}

func (a *App) IsCollecting() bool {
	return a.collecting.Load()
}

// PreviewRootDomainCollect returns phase-1 FOFA syntax (before honeypot wrapper).
func (a *App) PreviewRootDomainCollect(domainsText string) (string, error) {
	domains := data.ParseRootDomains(domainsText)
	if len(domains) == 0 {
		return "", fmt.Errorf("请填写至少一个有效的根域名")
	}
	return data.BuildRootDomainCollectQuery(domains), nil
}

// StartRootDomainCollect fetches all FOFA pages for the given root domain(s) asynchronously.
func (a *App) StartRootDomainCollect(req RootDomainCollectRequest) error {
	if !a.collecting.CompareAndSwap(false, true) {
		return fmt.Errorf("已有采集任务在进行中，请稍候")
	}
	domains := data.ParseRootDomains(req.DomainsText)
	if len(domains) == 0 && strings.TrimSpace(req.CustomQuery) == "" {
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

	fields := data.EnsureCollectFields(req.Fields)

	baseQuery := strings.TrimSpace(req.CustomQuery)
	if baseQuery == "" {
		baseQuery = data.BuildRootDomainCollectQuery(domains)
	}
	_, apiQuery := data.BuildQuery(baseQuery, req.ExcludeHoneypot)

	tabTitle := data.RootCollectTabTitle(domains)
	if len(domains) == 0 {
		tabTitle = "[采集] 自定义"
	}
	if req.ExcludeHoneypot {
		tabTitle = "(*)" + tabTitle
	}

	client := fofa.NewClient(cfg)
	client.SetAdditionalFields(fields)

	tab := &TabState{
		ID:      fmt.Sprintf("tab-%d", time.Now().UnixNano()),
		Title:   tabTitle,
		Query:   apiQuery,
		Loading: true,
	}
	count := 0

	a.emitCollect(CollectProgress{
		Phase:   "phase1",
		Message: fmt.Sprintf("阶段 1/4：主查询（domain / cert / host）— %d 个根域", len(domains)),
	})

	if err := a.fetchAllPages(client, apiQuery, req.Full, fields, tab, &count, "阶段 1：主查询"); err != nil {
		runtime.EventsEmit(a.ctx, "collect-error", err.Error())
		return
	}

	// Phase 2: icp / org
	icpOrg := data.DeriveICPOrgQueries(tab.Rows)
	a.emitCollect(CollectProgress{Phase: "icp_org", Message: fmt.Sprintf("阶段 2/4：备案/组织 — 衍生 %d 条子查询", len(icpOrg))})
	for _, batch := range data.ChunkStrings(icpOrg, 8) {
		sub := data.OrJoin(batch)
		_, q := data.BuildQuery(sub, req.ExcludeHoneypot)
		_ = a.fetchAllPages(client, q, req.Full, fields, tab, &count, "阶段 2：icp/org")
		time.Sleep(300 * time.Millisecond)
	}

	// Phase 3: cert serial from HTTPS hosts
	certHosts := data.UniqueHostsForCert(tab.Rows, data.MaxDeepHosts)
	a.emitCollect(CollectProgress{Phase: "cert_sn", Message: fmt.Sprintf("阶段 3/4：证书序列号 — 探测 %d 个 HTTPS 主机", len(certHosts))})
	var certQueries []string
	for i, h := range certHosts {
		a.emitCollect(CollectProgress{Message: fmt.Sprintf("阶段 3：证书探测 %d/%d", i+1, len(certHosts))})
		q, err := certutil.QueryFromHost(h, cfg)
		if err == nil && q != "" {
			certQueries = append(certQueries, q)
		}
		time.Sleep(200 * time.Millisecond)
	}
	for _, batch := range data.ChunkStrings(certQueries, 8) {
		sub := data.OrJoin(batch)
		_, q := data.BuildQuery(sub, req.ExcludeHoneypot)
		_ = a.fetchAllPages(client, q, req.Full, fields, tab, &count, "阶段 3：cert")
		time.Sleep(300 * time.Millisecond)
	}

	// Phase 4: favicon hash
	favHosts := data.UniqueHostsForFavicon(tab.Rows, data.MaxDeepHosts)
	a.emitCollect(CollectProgress{Phase: "icon", Message: fmt.Sprintf("阶段 4/4：Favicon — 探测 %d 个站点", len(favHosts))})
	var iconQueries []string
	for i, h := range favHosts {
		a.emitCollect(CollectProgress{Message: fmt.Sprintf("阶段 4：Favicon %d/%d", i+1, len(favHosts))})
		q, err := favicon.QueryFromURL(h, cfg)
		if err == nil && q != "" {
			iconQueries = append(iconQueries, q)
		}
		time.Sleep(200 * time.Millisecond)
	}
	for _, batch := range data.ChunkStrings(iconQueries, 8) {
		sub := data.OrJoin(batch)
		_, q := data.BuildQuery(sub, req.ExcludeHoneypot)
		_ = a.fetchAllPages(client, q, req.Full, fields, tab, &count, "阶段 4：icon_hash")
		time.Sleep(300 * time.Millisecond)
	}

	tab.HasMore = false
	tab.Loading = false
	tab.Loaded = len(tab.Rows)
	tab.RowCount = count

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
		Message: fmt.Sprintf("采集完成：合并去重后共 %d 条", tab.Loaded),
	})
}

func (a *App) fetchAllPages(client *fofa.Client, apiQuery string, full bool, fields []string, tab *TabState, count *int, label string) error {
	next := ""
	page := 0
	a.mu.Lock()
	pageSize := a.cfg.MaxSize
	a.mu.Unlock()
	if pageSize <= 0 {
		pageSize = 100
	}
	for {
		page++
		url := client.SearchURL(apiQuery, full, next)
		code, body, err := client.Get(url)
		if err != nil && code != 200 {
			if page == 1 {
				return fmt.Errorf("%s: %v", label, err)
			}
			time.Sleep(time.Second)
			code, body, err = client.Get(url)
			if err != nil && code != 200 {
				return nil
			}
		}
		if code != 200 {
			if page == 1 {
				return fmt.Errorf("%s: %s", label, body)
			}
			return nil
		}

		rows, err := data.ParseResponse(body, fields, count, false, nil, nil, &tab.Rows)
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		tab.Rows = rows

		var resp data.APIResponse
		_ = json.Unmarshal([]byte(body), &resp)
		if resp.Error {
			return fmt.Errorf("%s: %s", label, resp.ErrMsg)
		}
		if resp.Size > tab.Total {
			tab.Total = resp.Size
		}
		tab.Loaded = len(tab.Rows)
		tab.RowCount = *count
		tab.Next = resp.Next
		tab.Page += 1

		pages := int(math.Ceil(float64(resp.Size) / float64(pageSize)))
		if pages < 1 {
			pages = 1
		}
		a.emitCollect(CollectProgress{
			Loaded:  tab.Loaded,
			Total:   tab.Total,
			Page:    page,
			Pages:   pages,
			Message: fmt.Sprintf("%s — 本段第 %d/%d 页，合并后 %d 条", label, page, pages, tab.Loaded),
		})

		if resp.Next == "" || page*pageSize >= resp.Size {
			break
		}
		next = resp.Next
		time.Sleep(300 * time.Millisecond)
	}
	return nil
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