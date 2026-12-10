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
	DeepExpand      bool     `json:"deepExpand"`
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
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# 将按顺序逐个查询 %d 个根域，结果合并到同一张表，可直接导出。\n", len(domains)))
	b.WriteString("# 每个根域单独 1 次 GET（避免 URL 过长）。根域列表：\n")
	for i, d := range domains {
		b.WriteString(fmt.Sprintf("#   %d. %s\n", i+1, d))
	}
	b.WriteString("# 单域语法模板（仅 1 个根域时可编辑；多根域时每个根域自动套用此结构）：\n\n")
	b.WriteString(tpl)
	return b.String(), nil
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

	custom := stripPreviewComments(strings.TrimSpace(req.CustomQuery))

	client := fofa.NewClient(cfg)
	client.SetAdditionalFields(fields)

	tabTitle := data.RootCollectTabTitle(domains)
	if len(domains) == 0 {
		tabTitle = "[采集] 自定义"
	}
	if req.ExcludeHoneypot {
		tabTitle = "(*)" + tabTitle
	}

	tab := &TabState{
		ID:      fmt.Sprintf("tab-%d", time.Now().UnixNano()),
		Title:   tabTitle,
		Query:   "",
		Loading: true,
	}
	count := 0

	a.emitCollect(CollectProgress{
		Phase:   "roots",
		Message: fmt.Sprintf("按根域采集：共 %d 个，合并为一张表", len(domains)),
	})

	if err := a.collectEachRootDomain(client, domains, custom, req, fields, tab, &count); err != nil {
		runtime.EventsEmit(a.ctx, "collect-error", err.Error())
		return
	}
	tab.Query = tabTitle

	if !req.DeepExpand {
		tab.HasMore = false
		tab.Loading = false
		tab.Loaded = len(tab.Rows)
		a.finishCollectTab(tab, count, cfg)
		return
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

	a.finishCollectTab(tab, count, cfg)
}

func stripPreviewComments(s string) string {
	if s == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	var kept []string
	for _, ln := range lines {
		if strings.HasPrefix(strings.TrimSpace(ln), "#") {
			continue
		}
		kept = append(kept, ln)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func (a *App) collectEachRootDomain(client *fofa.Client, domains []string, custom string, req RootDomainCollectRequest, fields []string, tab *TabState, count *int) error {
	if len(domains) == 0 {
		if custom == "" {
			return fmt.Errorf("无有效根域或查询语句")
		}
		_, q := data.BuildQuery(custom, req.ExcludeHoneypot)
		tab.Query = q
		return a.fetchAllPages(client, q, req.Full, fields, tab, count, "自定义查询")
	}
	for i, d := range domains {
		q0 := data.RootDomainCollectClauses(d)
		if len(domains) == 1 && custom != "" {
			q0 = custom
		}
		_, q := data.BuildQuery(q0, req.ExcludeHoneypot)
		if tab.Query == "" {
			tab.Query = q
		}
		label := fmt.Sprintf("根域 %d/%d [%s]", i+1, len(domains), d)
		a.emitCollect(CollectProgress{Phase: "root", Message: label})
		if err := a.fetchAllPages(client, q, req.Full, fields, tab, count, label); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) finishCollectTab(tab *TabState, count int, cfg config.Settings) {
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
		Message: fmt.Sprintf("采集完成：一张表共 %d 条（已去重），可点导出", tab.Loaded),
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