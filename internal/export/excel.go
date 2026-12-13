package export

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
	"github.com/wgpsec/fofa-viewer-go/internal/data"
)

var invalidFilename = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

// SanitizeFilename makes a safe .xlsx filename from user or tab title input.
func SanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, "(*)", "")
	name = invalidFilename.ReplaceAllString(name, "_")
	name = strings.Trim(name, ". ")
	if name == "" {
		name = "fofa导出结果"
	}
	if utf8.RuneCountInString(name) > 80 {
		name = string([]rune(name)[:80])
	}
	if !strings.HasSuffix(strings.ToLower(name), ".xlsx") {
		name += ".xlsx"
	}
	return name
}

// DefaultFilename suggests a name from the query tab title.
func DefaultFilename(tabTitle string) string {
	return SanitizeFilename(tabTitle)
}

// PartPath inserts _partN before .xlsx for multi-volume export (part 1 keeps the original name).
func PartPath(outPath string, part int) string {
	if part <= 1 {
		return outPath
	}
	outPath = filepath.Clean(outPath)
	ext := filepath.Ext(outPath)
	base := strings.TrimSuffix(filepath.Base(outPath), ext)
	dir := filepath.Dir(outPath)
	return filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, part, ext))
}

func WritePath(outPath, tabTitle string, rows []data.ExportRow, urls []string, extraFields []string, errPages string) (string, error) {
	f := excelize.NewFile()
	defer f.Close()
	sheet := "查询结果"
	idx, _ := f.NewSheet(sheet)
	f.SetActiveSheet(idx)
	f.DeleteSheet("Sheet1")

	headers := []string{"HOST", "标题", "域名", "IP", "端口", "协议", "server指纹"}
	hasSource := false
	for _, row := range rows {
		if strings.TrimSpace(row.Sources) != "" {
			hasSource = true
			break
		}
	}
	if hasSource {
		headers = append([]string{"来源"}, headers...)
	}
	fieldMap := map[string]string{
		"lastupdatetime": "最近更新时间", "os": "操作系统", "icp": "ICP",
		"product": "产品指纹", "fid": "fid",
		"certs_subject_cn": "证书域名", "certs_subject_org": "证书持有者组织",
	}
	for _, ef := range extraFields {
		if h, ok := fieldMap[ef]; ok {
			headers = append(headers, h)
		}
	}
	mergeEnd := colName(len(headers) - 1)
	_ = f.MergeCell(sheet, "A1", mergeEnd+"1")
	_ = f.SetCellValue(sheet, "A1", tabTitle)
	for i, h := range headers {
		cell := fmt.Sprintf("%s2", colName(i))
		_ = f.SetCellValue(sheet, cell, h)
	}
	for ri, row := range rows {
		r := ri + 3
		vals := []interface{}{row.Host, row.Title, row.Domain, row.IP, row.Port, row.Protocol, row.Server}
		if hasSource {
			vals = append([]interface{}{row.Sources}, vals...)
		}
		for _, ef := range extraFields {
			switch ef {
			case "lastupdatetime":
				vals = append(vals, row.LastUpdateTime)
			case "os":
				vals = append(vals, row.OS)
			case "icp":
				vals = append(vals, row.ICP)
			case "product":
				vals = append(vals, row.Product)
			case "fid":
				vals = append(vals, row.Fid)
			case "certs_subject_cn":
				vals = append(vals, row.CertCN)
			case "certs_subject_org":
				vals = append(vals, row.CertOrg)
			}
		}
		for ci, v := range vals {
			_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", colName(ci), r), v)
		}
	}
	urlSheet := "urls"
	_, _ = f.NewSheet(urlSheet)
	for i, u := range urls {
		_ = f.SetCellValue(urlSheet, fmt.Sprintf("A%d", i+1), u)
	}

	out := filepath.Clean(outPath)
	if !strings.HasSuffix(strings.ToLower(out), ".xlsx") {
		out += ".xlsx"
	}
	if err := f.SaveAs(out); err != nil {
		return "", err
	}
	_ = errPages
	return out, nil
}

func colName(i int) string {
	s := ""
	for i >= 0 {
		s = string(rune('A'+i%26)) + s
		i = i/26 - 1
	}
	return s
}

func CollectURLs(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for u := range m {
		out = append(out, u)
	}
	return out
}

func ParseQuotaJSON(body string) string {
	// simple extract for display
	if strings.Contains(body, "remain_api_query") {
		return body
	}
	return body
}