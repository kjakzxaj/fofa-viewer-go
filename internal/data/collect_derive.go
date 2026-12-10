package data

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	MaxDeepHosts = 120
	MaxCSegment  = 50
	MaxORBatch   = 12
)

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

// DeriveCertSubjectCNQueries uses certificate CN from FOFA results.
func DeriveCertSubjectCNQueries(rows []Row) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		cn := strings.TrimSpace(r.CertCN)
		if cn == "" || !strings.Contains(cn, ".") {
			continue
		}
		if seen["cn:"+cn] {
			continue
		}
		seen["cn:"+cn] = true
		out = append(out, fmt.Sprintf(`cert.subject="%s"`, escapeFOFAValue(cn)))
	}
	return out
}

// DeriveDiscoveredDomainQueries finds fqdns under the given roots from result rows.
func DeriveDiscoveredDomainQueries(rows []Row, roots []string) []string {
	if len(roots) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	underRoot := func(d string) bool {
		d = strings.ToLower(strings.TrimSpace(d))
		if d == "" {
			return false
		}
		for _, root := range roots {
			root = strings.ToLower(root)
			if d == root || strings.HasSuffix(d, "."+root) {
				return true
			}
		}
		return false
	}
	add := func(d string) {
		d = strings.ToLower(strings.TrimSpace(d))
		if !underRoot(d) || seen[d] {
			return
		}
		seen[d] = true
		out = append(out, fmt.Sprintf(`domain="%s"`, escapeFOFAValue(d)))
	}
	for _, r := range rows {
		add(r.Domain)
		add(hostnameFromAsset(r.Host))
	}
	return out
}

// DeriveCSegmentQueries expands unique /24 from result IPs (may include off-domain assets).
func DeriveCSegmentQueries(rows []Row, limit int) []string {
	if limit <= 0 {
		limit = MaxCSegment
	}
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		ip := strings.TrimSpace(r.IP)
		parts := strings.Split(ip, ".")
		if len(parts) != 4 {
			continue
		}
		q := fmt.Sprintf(`ip="%s.%s.%s.0/24"`, parts[0], parts[1], parts[2])
		if seen[q] {
			continue
		}
		seen[q] = true
		out = append(out, q)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func hostnameFromAsset(host string) string {
	h := strings.TrimSpace(host)
	if h == "" {
		return ""
	}
	if strings.Contains(h, "://") {
		u, err := url.Parse(h)
		if err == nil {
			return strings.ToLower(u.Hostname())
		}
	}
	if i := strings.Index(h, ":"); i > 0 {
		return strings.ToLower(h[:i])
	}
	return strings.ToLower(h)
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
	return uniqueHosts(rows, limit, func(_ Row) bool { return true })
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