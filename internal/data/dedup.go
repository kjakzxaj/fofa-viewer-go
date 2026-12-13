package data

import (
	"fmt"
	"strings"
)

func mergeSourceLabels(a, b string) string {
	m := map[string]struct{}{}
	for _, part := range strings.Split(a+"+"+b, "+") {
		part = strings.TrimSpace(part)
		if part != "" {
			m[part] = struct{}{}
		}
	}
	if len(m) == 0 {
		return ""
	}
	if _, f := m["FOFA"]; f {
		if _, q := m["Quake"]; q {
			return "FOFA+Quake"
		}
		return "FOFA"
	}
	if _, q := m["Quake"]; q {
		return "Quake"
	}
	for k := range m {
		return k
	}
	return ""
}

func dedupTable(list []Row, b Row, count *int) []Row {
	if strings.TrimSpace(b.Sources) == "" {
		b.Sources = "FOFA"
	}
	for i, b2 := range list {
		if sameAsset(b2, b) {
			list[i].Sources = mergeSourceLabels(b2.Sources, b.Sources)
			if b.Port == 443 || b.Port == 80 {
				if strings.Contains(b2.Host, fmt.Sprintf(":%d", b.Port)) {
					b.Num = b2.Num
					list = append(list[:i], list[i+1:]...)
					break
				}
				if strings.Contains(b.Host, fmt.Sprintf(":%d", b.Port)) {
					return list
				}
			}
			if b2.Host == b.Host {
				if b.Title != "" && list[i].Title == "" {
					list[i].Title = b.Title
				}
				return list
			}
			return list
		}
	}
	if b.Num == 0 && count != nil {
		*count++
		b.Num = *count
	}
	return append(list, b)
}

func sameAsset(a, b Row) bool {
	if a.IP != b.IP || a.Port != b.Port {
		return false
	}
	hostMatch := a.Host == b.Host
	if a.Port == 443 && (strings.Contains(a.Host, ":443") || strings.Contains(b.Host, ":443")) {
		hostMatch = true
	}
	if a.Port == 80 && (strings.Contains(a.Host, ":80") || strings.Contains(b.Host, ":80")) {
		hostMatch = true
	}
	return hostMatch
}

type ExportRow struct {
	Host, Title, IP, Domain, Protocol, Server, Sources string
	Port                                                 int
	Fid, OS, ICP, Product, CertCN, CertOrg, LastUpdateTime string
}

func exportKey(e ExportRow) string {
	return fmt.Sprintf("%s|%d|%s", e.IP, e.Port, e.Host)
}

func dedupExport(list *[]ExportRow, d ExportRow) {
	for i, d2 := range *list {
		if d2.IP == d.IP && d2.Port == d.Port && hostsMatch(d2, d) {
			if d.Port == 443 || d.Port == 80 {
				if strings.Contains(d2.Host, fmt.Sprintf(":%d", d.Port)) {
					(*list) = append((*list)[:i], (*list)[i+1:]...)
					break
				}
				if strings.Contains(d.Host, fmt.Sprintf(":%d", d.Port)) {
					return
				}
				if d2.Host == d.Host {
					(*list) = append((*list)[:i], (*list)[i+1:]...)
					break
				}
			}
			if d2.Host == d.Host {
				if d2.Title != "" {
					return
				}
				(*list) = append((*list)[:i], (*list)[i+1:]...)
				break
			}
		}
	}
	*list = append(*list, d)
}

func AppendExport(list *[]ExportRow, er ExportRow) {
	dedupExport(list, er)
}

func hostsMatch(a, b ExportRow) bool {
	if a.Host == b.Host {
		return true
	}
	if a.Port == 443 && (strings.Contains(a.Host, ":443") || strings.Contains(b.Host, ":443")) {
		return true
	}
	if a.Port == 80 && (strings.Contains(a.Host, ":80") || strings.Contains(b.Host, ":80")) {
		return true
	}
	return false
}