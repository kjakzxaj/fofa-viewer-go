package data

import (
	"net/url"
	"strings"
)

// HostnameUnderRoot reports whether name is root or a subdomain of root (suffix algorithm, not substring).
func HostnameUnderRoot(name, root string) bool {
	name = normalizeHostname(name)
	root = normalizeHostname(root)
	if name == "" || root == "" {
		return false
	}
	if name == root {
		return true
	}
	return strings.HasSuffix(name, "."+root)
}

// AssetBelongsToAnyRoot checks FOFA host / domain fields against allowed roots.
func AssetBelongsToAnyRoot(host, domainField string, roots []string) bool {
	if len(roots) == 0 {
		return true
	}
	h := hostnameFromHostPort(host)
	d := normalizeHostname(domainField)
	for _, r := range roots {
		r = normalizeHostname(r)
		if r == "" {
			continue
		}
		if h != "" && HostnameUnderRoot(h, r) {
			return true
		}
		if d != "" && HostnameUnderRoot(d, r) {
			return true
		}
	}
	return false
}

func normalizeHostname(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return ""
	}
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			s = u.Hostname()
		}
	}
	s = strings.TrimPrefix(s, "//")
	if i := strings.Index(s, "/"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSuffix(s, ".")
	if h, _, ok := strings.Cut(s, ":"); ok {
		s = h
	}
	return s
}

func hostnameFromHostPort(host string) string {
	h := normalizeHostname(host)
	if i := strings.Index(h, "/"); i >= 0 {
		h = h[:i]
	}
	return h
}