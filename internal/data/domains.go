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

// BuildRootDomainCollectQuery builds phase-1 FOFA query: domain, cert.subject, cert.domain, host.
func BuildRootDomainCollectQuery(domains []string) string {
	var groups []string
	for _, d := range domains {
		parts := []string{
			fmt.Sprintf(`domain="%s"`, d),
			fmt.Sprintf(`cert.subject="%s"`, d),
			fmt.Sprintf(`cert.domain="%s"`, d),
			fmt.Sprintf(`host="%s"`, d),
			fmt.Sprintf(`host=".%s"`, d),
		}
		groups = append(groups, "("+strings.Join(parts, " || ")+")")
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