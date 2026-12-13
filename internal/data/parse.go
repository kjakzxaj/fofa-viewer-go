package data

import (
	"encoding/json"
	"fmt"
	"strings"
)

type APIResponse struct {
	Error   bool            `json:"error"`
	ErrMsg  string          `json:"errmsg"`
	Size    int             `json:"size"`
	Next    string          `json:"next"`
	Results [][]interface{} `json:"results"`
}

// ParseResponse merges API rows into existing. rootFilter non-empty drops assets not under those roots (collect).
func ParseResponse(body string, additionalFields []string, count *int, export bool, excel *[]ExportRow, urlSet map[string]struct{}, existing *[]Row, rootFilter []string) ([]Row, error) {
	var resp APIResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		return nil, err
	}
	if resp.Error {
		return nil, fmt.Errorf("%s", resp.ErrMsg)
	}
	var out []Row
	if existing != nil {
		out = *existing
	}
	for _, arr := range resp.Results {
		if len(arr) < 8 {
			continue
		}
		host := str(arr[0])
		title := str(arr[1])
		ip := str(arr[2])
		domain := str(arr[3])
		port := intFrom(arr[4])
		protocol := str(arr[5])
		server := str(arr[6])
		link := str(arr[7])

		if port != 443 && port != 80 && (protocol == "http" || protocol == "https") && !strings.Contains(host, fmt.Sprintf(":%d", port)) {
			continue
		}
		if len(rootFilter) > 0 && !AssetBelongsToAnyRoot(host, domain, rootFilter) {
			continue
		}

		extra := map[string]string{
			"fid": "", "os": "", "icp": "", "product": "",
			"certs_subject_cn": "", "certs_subject_org": "", "lastupdatetime": "",
		}
		for i, f := range additionalFields {
			if 8+i < len(arr) {
				extra[f] = str(arr[8+i])
			}
		}

		if export && excel != nil {
			er := ExportRow{
				Host: host, Title: truncateTitle(title), IP: ip, Domain: domain,
				Port: port, Protocol: protocol, Server: server,
				Fid: extra["fid"], OS: extra["os"], ICP: extra["icp"], Product: extra["product"],
				CertCN: extra["certs_subject_cn"], CertOrg: extra["certs_subject_org"],
				LastUpdateTime: extra["lastupdatetime"],
			}
			dedupExport(excel, er)
			if link != "" && urlSet != nil {
				urlSet[link] = struct{}{}
			}
			continue
		}

		row := Row{
			Host: host, Title: title, IP: ip, Domain: domain, Port: port,
			Protocol: protocol, Server: server, Link: link,
			Fid: extra["fid"], OS: extra["os"], ICP: extra["icp"], Product: extra["product"],
			CertCN: extra["certs_subject_cn"], CertOrg: extra["certs_subject_org"],
			LastUpdateTime: extra["lastupdatetime"],
		}
		out = dedupTable(out, row, count)
		if link != "" && urlSet != nil {
			urlSet[link] = struct{}{}
		}
	}
	if existing != nil {
		*existing = out
	}
	return out, nil
}

func str(v interface{}) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%.0f", t)
	default:
		return fmt.Sprint(v)
	}
}

func intFrom(v interface{}) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case string:
		var n int
		fmt.Sscanf(t, "%d", &n)
		return n
	default:
		return 0
	}
}

func truncateTitle(title string) string {
	if len(title) > 32767 {
		return title[:200] + "......(标题长度超出限额，截断处理)"
	}
	return title
}