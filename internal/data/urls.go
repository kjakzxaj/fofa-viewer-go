package data

import (
	"fmt"
	"sort"
	"strings"
)

// LinkForRow returns FOFA link when present, otherwise a best-effort URL from host/protocol/port.
func LinkForRow(r Row) string {
	if u := strings.TrimSpace(r.Link); u != "" {
		return u
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		return ""
	}
	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		return host
	}
	proto := strings.ToLower(strings.TrimSpace(r.Protocol))
	if proto != "http" && proto != "https" {
		if r.Port == 443 {
			proto = "https"
		} else {
			proto = "http"
		}
	}
	if r.Port > 0 && r.Port != 80 && r.Port != 443 && !strings.Contains(host, ":") {
		return fmt.Sprintf("%s://%s:%d", proto, host, r.Port)
	}
	return fmt.Sprintf("%s://%s", proto, host)
}

// URLsFromRows collects deduplicated link URLs for the urls sheet.
func URLsFromRows(rows []Row) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, r := range rows {
		u := LinkForRow(r)
		if u == "" {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}
	sort.Strings(out)
	return out
}