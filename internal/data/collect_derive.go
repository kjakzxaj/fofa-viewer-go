package data

import (
	"fmt"
	"strings"
)

const MaxDeepHosts = 40

// EnsureCollectFields adds fields needed for deep expansion (icp, cert org).
func EnsureCollectFields(fields []string) []string {
	need := []string{"icp", "certs_subject_org", "certs_subject_cn"}
	seen := map[string]bool{}
	for _, f := range fields {
		seen[f] = true
	}
	out := append([]string{}, fields...)
	for _, f := range need {
		if !seen[f] {
			out = append(out, f)
			seen[f] = true
		}
	}
	return out
}

// DeriveICPOrgQueries builds icp=/org= queries from result rows.
func DeriveICPOrgQueries(rows []Row) []string {
	seen := map[string]bool{}
	var out []string
	add := func(key, q string) {
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, q)
	}
	for _, r := range rows {
		icp := strings.TrimSpace(r.ICP)
		if icp != "" {
			add("icp:"+icp, fmt.Sprintf(`icp="%s"`, escapeFOFAValue(icp)))
		}
		org := strings.TrimSpace(r.CertOrg)
		if org != "" {
			add("org:"+org, fmt.Sprintf(`org="%s"`, escapeFOFAValue(org)))
		}
	}
	return out
}

// UniqueHostsForCert returns https hosts for TLS cert serial lookup.
func UniqueHostsForCert(rows []Row, limit int) []string {
	return uniqueHosts(rows, limit, func(r Row) bool {
		p := strings.ToLower(r.Protocol)
		return p == "https" || p == "tls" || strings.HasPrefix(strings.ToLower(r.Host), "https://")
	})
}

// UniqueHostsForFavicon returns web hosts for favicon hash lookup.
func UniqueHostsForFavicon(rows []Row, limit int) []string {
	return uniqueHosts(rows, limit, func(r Row) bool {
		p := strings.ToLower(r.Protocol)
		return p == "http" || p == "https" || p == "tls" || strings.Contains(r.Host, ".")
	})
}

func uniqueHosts(rows []Row, limit int, keep func(Row) bool) []string {
	if limit <= 0 {
		limit = MaxDeepHosts
	}
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		if !keep(r) {
			continue
		}
		h := strings.TrimSpace(r.Host)
		if h == "" || seen[h] {
			continue
		}
		seen[h] = true
		out = append(out, h)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func escapeFOFAValue(s string) string {
	return strings.ReplaceAll(s, `"`, `\"`)
}