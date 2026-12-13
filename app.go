package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/wgpsec/fofa-viewer-go/internal/config"
	"github.com/wgpsec/fofa-viewer-go/internal/data"
	"github.com/wgpsec/fofa-viewer-go/internal/export"
	"github.com/wgpsec/fofa-viewer-go/internal/favicon"
	"github.com/wgpsec/fofa-viewer-go/internal/fofa"
	"github.com/wgpsec/fofa-viewer-go/internal/rules"
)

type App struct {
	ctx        context.Context
	baseDir    string
	mu         sync.Mutex
	cfg        config.Settings
	tabs       map[string]*TabState
	history    []string
	collecting atomic.Bool
}

type TabState struct {
	ID       string     `json:"id"`
	Title    string     `json:"title"`
	Query    string     `json:"query"`
	Rows     []data.Row `json:"rows"`
	Total    int        `json:"total"`
	Loaded   int        `json:"loaded"`
	Next     string     `json:"next"`
	Page     int        `json:"page"`
	HasMore  bool       `json:"hasMore"`
	Loading  bool       `json:"loading"`
	Error    string     `json:"error"`
	URLs     []string   `json:"-"`
	RowCount int        `json:"-"`
}

type SearchRequest struct {
	Query           string   `json:"query"`
	ExcludeHoneypot bool     `json:"excludeHoneypot"`
	Full            bool     `json:"full"`
	Fields          []string `json:"fields"`
}

type ExportRequest struct {
	TabID      string   `json:"tabId"`
	OutputPath string   `json:"outputPath"`
	Directory  string   `json:"directory"` // deprecated: use OutputPath
	MaxPages   int      `json:"maxPages"`
	Full       bool     `json:"full"`
	Fields     []string `json:"fields"`
}

type HintItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

func NewApp() *App {
	return &App{tabs: map[string]*TabState{}}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.baseDir = exeDir()
	_ = rules.Init(a.baseDir)
	cfg, err := config.Load(a.baseDir)
	if err != nil || cfg.Key == "" || cfg.Key == "xxxxx" {
		cfg, _ = config.Load(a.baseDir)
	}
	a.cfg = cfg
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		wd, _ := os.Getwd()
		return wd
	}
	return filepath.Dir(exe)
}

func (a *App) GetBaseDir() string { return a.baseDir }

func (a *App) GetConfig() config.Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

func (a *App) SaveConfig(s config.Settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s.ProxyStatus && (s.ProxyIP == "" || s.ProxyPort == "") {
		return fmt.Errorf("IP地址或端口不能为空")
	}
	s = normalizeConfigInput(s)
	if err := config.Save(a.baseDir, s); err != nil {
		return err
	}
	a.cfg = s
	return nil
}

func (a *App) GetHistory() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string{}, a.history...)
}

func (a *App) QueryHints(q string) []HintItem {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	client := fofa.NewClient(a.cfg)
	ruleMap, _ := rules.Match(a.baseDir, q)
	tipMap, _ := client.SearchTips(q)
	var out []HintItem
	seen := map[string]bool{}
	add := func(label, value string) {
		if seen[label] {
			return
		}
		seen[label] = true
		out = append(out, HintItem{Label: label, Value: value})
	}
	for k, v := range ruleMap {
		add(k, v)
	}
	for k, v := range tipMap {
		add(k, v)
	}
	return out
}

func (a *App) Search(req SearchRequest) (*TabState, error) {
	tabTitle, apiQuery := data.BuildQuery(req.Query, req.ExcludeHoneypot)
	if apiQuery == "" {
		return nil, fmt.Errorf("查询条件为空")
	}
	a.mu.Lock()
	for _, t := range a.tabs {
		if t.Title == tabTitle {
			a.mu.Unlock()
			return t, nil
		}
	}
	a.mu.Unlock()

	client := fofa.NewClient(a.cfg)
	client.SetAdditionalFields(req.Fields)
	url := client.SearchURL(apiQuery, req.Full, "")
	code, body, err := client.Get(url)
	if err != nil && code != 200 {
		return nil, fmt.Errorf("%v", err)
	}
	if code != 200 {
		return nil, fmt.Errorf("%s", body)
	}

	tab := &TabState{
		ID:    fmt.Sprintf("tab-%d", time.Now().UnixNano()),
		Title: tabTitle,
		Query: apiQuery,
		Page:  1,
	}
	count := 0
	rows, err := data.ParseResponse(body, req.Fields, &count, false, nil, nil, nil, nil)
	if err != nil {
		return nil, err
	}
	var resp data.APIResponse
	_ = json.Unmarshal([]byte(body), &resp)
	tab.Rows = rows
	tab.Total = resp.Size
	tab.Next = resp.Next
	tab.Loaded = len(rows)
	tab.HasMore = tab.Next != "" && tab.Page* a.cfg.MaxSize < tab.Total
	tab.RowCount = count

	a.mu.Lock()
	a.tabs[tab.ID] = tab
	a.history = appendUnique(a.history, tabTitle)
	a.mu.Unlock()
	if a.cfg.CheckStatus {
		go a.emitQuota()
	}
	return tab, nil
}

func (a *App) LoadMore(tabID string, full bool, fields []string) (*TabState, error) {
	a.mu.Lock()
	tab, ok := a.tabs[tabID]
	if !ok || !tab.HasMore || tab.Loading {
		a.mu.Unlock()
		return tab, nil
	}
	tab.Loading = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		tab.Loading = false
		a.mu.Unlock()
	}()

	client := fofa.NewClient(a.cfg)
	client.SetAdditionalFields(fields)
	q := data.TabQueryForAPI(tab.Title)
	url := client.SearchURL(q, full, tab.Next)
	_, body, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	count := tab.RowCount
	a.mu.Unlock()
	rows, err := data.ParseResponse(body, fields, &count, false, nil, nil, &tab.Rows, nil)
	if err != nil {
		return nil, err
	}
	var resp data.APIResponse
	_ = json.Unmarshal([]byte(body), &resp)
	a.mu.Lock()
	tab.Rows = rows
	tab.Next = resp.Next
	tab.Page++
	tab.Loaded = len(tab.Rows)
	tab.RowCount = count
	if tab.Page*a.cfg.MaxSize >= tab.Total || tab.Next == "" {
		tab.HasMore = false
	}
	a.mu.Unlock()
	if a.cfg.CheckStatus {
		go a.emitQuota()
	}
	return tab, nil
}

func (a *App) GetTab(tabID string) *TabState {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.tabs[tabID]
}

func (a *App) ListTabs() []*TabState {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*TabState, 0, len(a.tabs))
	for _, t := range a.tabs {
		out = append(out, t)
	}
	return out
}

func (a *App) CloseTab(tabID string) {
	a.mu.Lock()
	delete(a.tabs, tabID)
	a.mu.Unlock()
}

func (a *App) GetCurrentQueryURL(tabID string, full bool, fields []string) string {
	a.mu.Lock()
	tab, ok := a.tabs[tabID]
	cfg := a.cfg
	a.mu.Unlock()
	if !ok {
		return ""
	}
	client := fofa.NewClient(cfg)
	client.SetAdditionalFields(fields)
	return client.SearchURL(tab.Query, full, "")
}

func (a *App) CalcCertSerial(hexSerial string) string {
	hexSerial = strings.ReplaceAll(strings.TrimSpace(hexSerial), " ", "")
	if hexSerial == "" {
		return ""
	}
	i := new(big.Int)
	if _, ok := i.SetString(hexSerial, 16); !ok {
		return ""
	}
	return fmt.Sprintf(`cert="%s"`, i.String())
}

func (a *App) CalcFavicon(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", nil
	}
	if strings.HasPrefix(input, "http") {
		return favicon.QueryFromURL(input, a.cfg)
	}
	if _, err := os.Stat(input); err == nil {
		return favicon.QueryFromFile(input)
	}
	return favicon.QueryFromURL(input, a.cfg)
}

func (a *App) PickDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择导出结果到目录...",
	})
}

func (a *App) DefaultExportFilename(tabID string) string {
	a.mu.Lock()
	tab, ok := a.tabs[tabID]
	a.mu.Unlock()
	if !ok {
		return export.DefaultFilename("fofa导出结果")
	}
	return export.DefaultFilename(tab.Title)
}

func (a *App) PickExportFile(defaultName string) (string, error) {
	name := export.SanitizeFilename(defaultName)
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出 Excel",
		DefaultFilename: name,
		Filters: []runtime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
}

func (a *App) PickOpenFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要打开的文件...",
		Filters: []runtime.FileFilter{{DisplayName: "文本", Pattern: "*.txt;*.fofa;*"}},
	})
}

func (a *App) PickSaveFile(defaultName string) (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "保存项目",
		DefaultFilename: defaultName,
		Filters:         []runtime.FileFilter{{DisplayName: "文本", Pattern: "*.txt"}},
	})
}

func (a *App) OpenProject(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func (a *App) SaveProject(path string, queries []string) error {
	var b strings.Builder
	for _, q := range queries {
		b.WriteString(q)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func (a *App) SaveRule(name, queryText, desc string) error {
	return rules.Insert(a.baseDir, name, queryText, desc)
}

func (a *App) Export(req ExportRequest) (string, error) {
	a.mu.Lock()
	tab, ok := a.tabs[req.TabID]
	cfg := a.cfg
	a.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("标签不存在")
	}
	outPath := strings.TrimSpace(req.OutputPath)
	if outPath == "" && req.Directory != "" {
		outPath = filepath.Join(req.Directory, export.DefaultFilename(tab.Title))
	}
	if outPath == "" {
		var err error
		outPath, err = a.PickExportFile(tab.Title)
		if err != nil || outPath == "" {
			return "", err
		}
	}
	outPath = filepath.Clean(outPath)
	outPath = filepath.Join(filepath.Dir(outPath), export.SanitizeFilename(filepath.Base(outPath)))

	var excel []data.ExportRow
	urlSet := map[string]struct{}{}
	client := fofa.NewClient(cfg)
	client.SetAdditionalFields(req.Fields)
	q := tab.Query
	total := tab.Total
	pageSize := cfg.MaxSize
	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	pages := totalPages
	if req.MaxPages > 0 && req.MaxPages < pages {
		pages = req.MaxPages
	}

	next := ""
	if tab.HasMore || len(tab.Rows) < tab.Total {
		for i := 1; i <= pages; i++ {
			url := client.SearchURL(q, req.Full, next)
			code, body, err := client.Get(url)
			if err != nil || code != 200 {
				time.Sleep(time.Second)
				code, body, err = client.Get(url)
				if err != nil || code != 200 {
					continue
				}
			}
			_, _ = data.ParseResponse(body, req.Fields, nil, true, &excel, urlSet, nil, nil)
			var resp data.APIResponse
			_ = json.Unmarshal([]byte(body), &resp)
			next = resp.Next
			runtime.EventsEmit(a.ctx, "export-progress", i, pages)
		}
	} else {
		return a.exportRowsInVolumes(outPath, tab.Title, tab.Rows, req.Fields)
	}
	return a.exportExcelInVolumes(outPath, tab.Title, excel, export.CollectURLs(urlSet), req.Fields, "")
}

func rowsToExport(list []data.Row) []data.ExportRow {
	out := make([]data.ExportRow, 0, len(list))
	for _, r := range list {
		out = append(out, data.ExportRow{
			Host: r.Host, Title: r.Title, IP: r.IP, Domain: r.Domain, Port: r.Port,
			Protocol: r.Protocol, Server: r.Server, Sources: r.Sources,
			Fid: r.Fid, OS: r.OS, ICP: r.ICP,
			Product: r.Product, CertCN: r.CertCN, CertOrg: r.CertOrg, LastUpdateTime: r.LastUpdateTime,
		})
	}
	return out
}

func (a *App) exportRowsInVolumes(outPath, title string, rows []data.Row, extraFields []string) (string, error) {
	urls := data.URLsFromRows(rows)
	max := data.FOFAExportMaxRows
	if len(rows) <= max {
		return export.WritePath(outPath, title, rowsToExport(rows), urls, extraFields, "")
	}
	var paths []string
	parts := int(math.Ceil(float64(len(rows)) / float64(max)))
	for part := 1; part <= parts; part++ {
		off := (part - 1) * max
		end := off + max
		if end > len(rows) {
			end = len(rows)
		}
		subTitle := fmt.Sprintf("%s（第 %d/%d 卷，共 %d 条）", title, part, parts, end-off)
		p, err := export.WritePath(export.PartPath(outPath, part), subTitle, rowsToExport(rows[off:end]), urls, extraFields, "")
		if err != nil {
			return "", err
		}
		paths = append(paths, p)
		runtime.EventsEmit(a.ctx, "export-progress", part, parts)
	}
	return strings.Join(paths, "\n"), nil
}

func (a *App) exportExcelInVolumes(outPath, title string, excel []data.ExportRow, urls []string, extraFields []string, errPages string) (string, error) {
	max := data.FOFAExportMaxRows
	if len(excel) <= max {
		return export.WritePath(outPath, title, excel, urls, extraFields, errPages)
	}
	var paths []string
	parts := int(math.Ceil(float64(len(excel)) / float64(max)))
	for part := 1; part <= parts; part++ {
		off := (part - 1) * max
		end := off + max
		if end > len(excel) {
			end = len(excel)
		}
		subTitle := fmt.Sprintf("%s（第 %d/%d 卷）", title, part, parts)
		p, err := export.WritePath(export.PartPath(outPath, part), subTitle, excel[off:end], urls, extraFields, errPages)
		if err != nil {
			return "", err
		}
		paths = append(paths, p)
		runtime.EventsEmit(a.ctx, "export-progress", part, parts)
	}
	return strings.Join(paths, "\n"), nil
}

func (a *App) emitQuota() {
	client := fofa.NewClient(a.cfg)
	body, err := client.QuotaInfo()
	if err != nil {
		return
	}
	var obj map[string]interface{}
	if json.Unmarshal([]byte(body), &obj) == nil {
		q, _ := obj["remain_api_query"].(float64)
		d, _ := obj["remain_api_data"].(float64)
		msg := fmt.Sprintf("剩余API查询: %.0f  剩余API数据: %.0f", q, d)
		runtime.EventsEmit(a.ctx, "quota", msg)
	}
}

func (a *App) OpenBrowser(u string) {
	runtime.BrowserOpenURL(a.ctx, u)
}

func appendUnique(list []string, v string) []string {
	for _, x := range list {
		if x == v {
			return list
		}
	}
	return append(list, v)
}