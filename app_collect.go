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

// PreviewRootDomainCollect returns phase-1 FOFA syntax hint (before honeypot wrapper).
func (a *App) PreviewRootDomainCollect(domainsText string) (string, error) {
	domains := data.ParseRootDomains(domainsText)
	if len(domains) == 0 {
		return "", fmt.Errorf("请填写至少一个有效的根域名")
	}
	if len(domains) == 1 {
		return data.RootDomainCollectClauses(domains[0]), nil
	}
	tpl := data.RootDomainCollectClauses(domains[0])
	return fmt.Sprintf(
		"# 共 %d 个根域：阶段①将分别发起 %d 次 GET 请求（每域一条，避免 qbase64 URL 过长）\n"+
			"# FOFA 为 GET，整段 OR 合成一条时易出现 414/502。\n"+
			"# 下方为单域模板；多域时程序会对每个根域各执行一次相同结构（可编辑单域模板）。\n\n%s",
		len(domains), len(domains), tpl,
	), nil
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

	custom := strings.TrimSpace(req.CustomQuery)
	// Strip preview comments if user left them in
	if strings.HasPrefix(custom, "#") {
		lines := strings.Split(custom, "\n")
		var kept []string
		for _, ln := range lines {
			if strings.HasPrefix(strings.TrimSpace(ln), "#") {
				continue
			}
			kept = append(kept, ln)
		}
		custom = strings.TrimSpace(strings.Join(kept, "\n"))
	}

	client := fofa.NewClient(cfg)
	client.SetAdditionalFields(fields)
	urlLen := func(q string) int { return client.GETLength(q, req.Full) }

	phase1 := data.Phase1Queries(domains, custom, urlLen)
	if len(phase1) == 0 {
		runtime.EventsEmit(a.ctx, "collect-error", "无有效查询语句")
		return
	}

	tabTitle := data.RootCollectTabTitle(domains)
	if len(domains) == 0 {
		tabTitle = "[采集] 自定义"
	}
	if req.ExcludeHoneypot {
		tabTitle = "(*)" + tabTitle
	}

	_, apiQuery0 := data.BuildQuery(phase1[0], req.ExcludeHoneypot)
	tab := &TabState{
		ID:      fmt.Sprintf("tab-%d", time.Now().UnixNano()),
		Title:   tabTitle,
		Query:   apiQuery0,
		Loading: true,
	}
	count := 0

	a.emitCollect(CollectProgress{
		Phase:   "phase1",
		Message: fmt.Sprintf("全面采集 ①：主查询 — %d 个根域，%d 次 GET", len(domains), len(phase1)),
	})

	for i, q0 := range phase1 {
		_, q := data.BuildQuery(q0, req.ExcludeHoneypot)
		label := fmt.Sprintf("① 主查询 %d/%d", i+1, len(phase1))
		if err := a.fetchAllPages(client, q, req.Full, fields, tab, &count, label); err != nil {
			runtime.EventsEmit(a.ctx, "collect-error", err.Error())
			return
		}
	}

	discovered := data.DeriveDiscoveredDomainQueries(tab.Rows, domains)
	a.emitCollect(CollectProgress{Message: fmt.Sprintf("全面采集 ②：从结果反推子域 — %d 条", len(discovered))})
	a.runORQueries(client, discovered, req, fields, tab, &count, "② 结果子域")

	for round := 1; round <= 2; round++ {
		icpOrg := data.DeriveICPOrgQueries(tab.Rows)
		a.emitCollect(CollectProgress{Message: fmt.Sprintf("全面采集 ③ 备案/组织（第 %d 轮）— %d 条", round, len(icpOrg))})
		a.runORQueries(client, icpOrg, req, fields, tab, &count, fmt.Sprintf("③ icp/org R%d", round))
	}

	certCN := data.DeriveCertSubjectCNQueries(tab.Rows)
	a.emitCollect(CollectProgress{Message: fmt.Sprintf("全面采集 ④：结果证书 CN — %d 条", len(certCN))})
	a.runORQueries(client, certCN, req, fields, tab, &count, "④ cert.subject(CN)")

	cseg := data.DeriveCSegmentQueries(tab.Rows, data.MaxCSegment)
	a.emitCollect(CollectProgress{Message: fmt.Sprintf("全面采集 ⑤：C 段扩展 — %d 条（可能含关联 IP 资产）", len(cseg))})
	a.runORQueries(client, cseg, req, fields, tab, &count, "⑤ C段")

	certHosts := data.UniqueHostsForCert(tab.Rows, data.MaxDeepHosts)
	a.emitCollect(CollectProgress{Message: fmt.Sprintf("全面采集 ⑥：证书序列号探测 — %d 个 HTTPS 主机", len(certHosts))})
	var certQueries []string
	for i, h := range certHosts {
		a.emitCollect(CollectProgress{Message: fmt.Sprintf("⑥ 证书探测 %d/%d", i+1, len(certHosts))})
		q, err := certutil.QueryFromHost(h, cfg)
		if err == nil && q != "" {
			certQueries = append(certQueries, q)
		}
		time.Sleep(150 * time.Millisecond)
	}
	a.runORQueries(client, certQueries, req, fields, tab, &count, "⑥ cert序列号")

	favHosts := data.UniqueHostsForFavicon(tab.Rows, data.MaxDeepHosts)
	a.emitCollect(CollectProgress{Message: fmt.Sprintf("全面采集 ⑦：Favicon — %d 个站点", len(favHosts))})
	var iconQueries []string
	for i, h := range favHosts {
		a.emitCollect(CollectProgress{Message: fmt.Sprintf("⑦ Favicon %d/%d", i+1, len(favHosts))})
		q, err := favicon.QueryFromURL(h, cfg)
		if err == nil && q != "" {
			iconQueries = append(iconQueries, q)
		}
		time.Sleep(150 * time.Millisecond)
	}
	a.runORQueries(client, iconQueries, req, fields, tab, &count, "⑦ icon_hash")

	// Final sweep: new rows from above may yield more icp/org/subdomains
	moreDisc := data.DeriveDiscoveredDomainQueries(tab.Rows, domains)
	a.runORQueries(client, moreDisc, req, fields, tab, &count, "⑧ 子域补采")
	finalICP := data.DeriveICPOrgQueries(tab.Rows)
	a.runORQueries(client, finalICP, req, fields, tab, &count, "⑧ icp/org补采")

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

func (a *App) runORQueries(client *fofa.Client, queries []string, req RootDomainCollectRequest, fields []string, tab *TabState, count *int, label string) {
	for _, batch := range data.ChunkStrings(queries, data.MaxORBatch) {
		sub := data.OrJoin(batch)
		if sub == "" {
			continue
		}
		_, q := data.BuildQuery(sub, req.ExcludeHoneypot)
		_ = a.fetchAllPages(client, q, req.Full, fields, tab, count, label)
		time.Sleep(250 * time.Millisecond)
	}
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