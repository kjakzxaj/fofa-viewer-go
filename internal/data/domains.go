package data

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var domainLineSplit = regexp.MustCompile(`[\s,;，；]+`)

// ParseRootDomains extracts root domains from multiline or comma-separated input.
func ParseRootDomains(text string) []string {
	seen := map[string]bool{}
	var out []string
	for _, line := range strings.Split(text, "\n") {
		for _, part := range domainLineSplit.Split(strings.TrimSpace(line), -1) {
			d := normalizeRootDomain(part)
			if d == "" || seen[d] {
				continue
			}
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

func normalizeRootDomain(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	raw = strings.ToLower(raw)
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err == nil && u.Hostname() != "" {
			raw = u.Hostname()
		}
	}
	raw = strings.TrimPrefix(raw, "//")
	if i := strings.Index(raw, "/"); i >= 0 {
		raw = raw[:i]
	}
	raw = strings.TrimSuffix(raw, ".")
	raw = strings.TrimPrefix(raw, "www.")
	if raw == "" || !strings.Contains(raw, ".") {
		return ""
	}
	return raw
}

// BuildRootDomainQuery is the legacy single-syntax query (domain= only).
func BuildRootDomainQuery(domains []string) string {
	return buildOR(domains, func(d string) string {
		return fmt.Sprintf(`domain="%s"`, d)
	})
}

// RootDomainCollectClauses is the legacy «全面» single OR (5 clauses); prefer RootDomainPhase1Queries.
func RootDomainCollectClauses(domain string) string {
	// Legacy «全面» OR; host= removed — use RootDomainPhase1Queries + AssetBelongsToAnyRoot instead.
	parts := []string{
		fmt.Sprintf(`domain="%s"`, domain),
		fmt.Sprintf(`cert.subject="%s"`, domain),
		fmt.Sprintf(`cert.domain="%s"`, domain),
	}
	return "(" + strings.Join(parts, " || ") + ")"
}

// Phase1Queries returns one or more phase-1 queries. Multiple roots are split per root to keep GET URLs short.
func Phase1Queries(domains []string, customQuery string, urlLen func(query string) int) []string {
	customQuery = strings.TrimSpace(customQuery)
	if len(domains) == 0 {
		if customQuery != "" {
			return []string{customQuery}
		}
		return nil
	}
	if len(domains) == 1 {
		if customQuery != "" {
			if urlLen != nil && urlLen(customQuery) > MaxPhase1GETLen {
				return []string{RootDomainCollectClauses(domains[0])}
			}
			return []string{customQuery}
		}
		return []string{RootDomainCollectClauses(domains[0])}
	}
	// 多根域：FOFA 为 GET，禁止把全部 OR 塞进一条 qbase64。
	_ = urlLen
	out := make([]string, 0, len(domains))
	for _, d := range domains {
		out = append(out, RootDomainCollectClauses(d))
	}
	return out
}

// MaxPhase1GETLen — FOFA 使用 GET + qbase64，URL 过长易 414/502。
const MaxPhase1GETLen = 6000

// BuildRootDomainCollectQuery builds phase-1 FOFA query: domain, cert.subject, cert.domain, host.
func BuildRootDomainCollectQuery(domains []string) string {
	var groups []string
	for _, d := range domains {
		groups = append(groups, RootDomainCollectClauses(d))
	}
	if len(groups) == 1 {
		return groups[0]
	}
	return "(" + strings.Join(groups, " || ") + ")"
}

func buildOR(domains []string, clause func(string) string) string {
	if len(domains) == 0 {
		return ""
	}
	parts := make([]string, len(domains))
	for i, d := range domains {
		parts[i] = clause(d)
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return "(" + strings.Join(parts, " || ") + ")"
}

// RootCollectTabTitle is display title for merged collect tab.
func RootCollectTabTitle(domains []string) string {
	if len(domains) == 0 {
		return "[采集] 根域"
	}
	if len(domains) == 1 {
		return "[采集] " + domains[0]
	}
	if len(domains) <= 3 {
		return "[采集] " + strings.Join(domains, ", ")
	}
	return fmt.Sprintf("[采集] %s 等 %d 个根域", strings.Join(domains[:2], ", "), len(domains))
}

// OrJoin combines FOFA sub-queries with ||.
func OrJoin(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return "(" + strings.Join(parts, " || ") + ")"
}

// ChunkStrings splits slice into batches.
func ChunkStrings(in []string, size int) [][]string {
	if size <= 0 {
		size = 10
	}
	var out [][]string
	for i := 0; i < len(in); i += size {
		end := i + size
		if end > len(in) {
			end = len(in)
		}
		out = append(out, in[i:end])
	}
	return out
}