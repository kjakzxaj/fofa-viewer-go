package data

import (
	"fmt"
	"strings"
)

// FOFA API 与常见导出场景下单次结果条数上限（合并表参考值）。
const FOFAExportMaxRows = 10000

const (
	CollectScopeCompact  = "compact"
	CollectScopeStandard = "standard"
	CollectScopeFull     = "full"
)

// NormalizeCollectScope maps UI value to a known scope; default is standard.
func NormalizeCollectScope(scope string) string {
	switch scope {
	case CollectScopeCompact, CollectScopeFull:
		return scope
	default:
		return CollectScopeStandard
	}
}

// RootDomainWebClauses uses FOFA domain= only (strict root/subdomain). Do not use host=".root" (substring false positives).
func RootDomainWebClauses(domain string) string {
	return fmt.Sprintf(`domain="%s"`, domain)
}

// RootDomainPhase1Queries returns one or more GET queries per root (全面模式拆成「站点」+「证书」两段，便于控量）。
func RootDomainPhase1Queries(domain, scope string) []string {
	scope = NormalizeCollectScope(scope)
	switch scope {
	case CollectScopeCompact:
		return []string{fmt.Sprintf(`domain="%s"`, domain)}
	case CollectScopeFull:
		return []string{
			RootDomainWebClauses(domain),
			fmt.Sprintf(`(cert.subject="%s" || cert.domain="%s")`, domain, domain),
		}
	default:
		return []string{RootDomainWebClauses(domain)}
	}
}

// QuakePhase1Queries builds Quake DSL per root (domain:"" not hostname substring).
func QuakePhase1Queries(domain, scope string) []string {
	domain = strings.ReplaceAll(domain, `"`, `\"`)
	scope = NormalizeCollectScope(scope)
	switch scope {
	case CollectScopeFull:
		return []string{
			fmt.Sprintf(`domain:"%s"`, domain),
			fmt.Sprintf(`cert:"%s"`, domain),
		}
	default:
		return []string{fmt.Sprintf(`domain:"%s"`, domain)}
	}
}

func QuakePreviewQuery(domain, scope string) string {
	qs := QuakePhase1Queries(domain, scope)
	if len(qs) == 1 {
		return qs[0]
	}
	return fmt.Sprintf("# 第 1 段\ndomain:\"%s\"\n\n# 第 2 段\ncert:\"%s\"", domain, domain)
}

// RootDomainPreviewQuery shows the primary syntax for preview / single-domain custom edit.
func RootDomainPreviewQuery(domain, scope string) string {
	qs := RootDomainPhase1Queries(domain, scope)
	if len(qs) == 1 {
		return qs[0]
	}
	var b strings.Builder
	b.WriteString("# 全面模式将对每个根域执行 2 段查询（先站点 host/domain，再证书），合并去重。\n\n")
	b.WriteString("# 第 1 段（站点）\n")
	b.WriteString(qs[0])
	b.WriteString("\n\n# 第 2 段（证书，数据量可能很大）\n")
	b.WriteString(qs[1])
	return b.String()
}