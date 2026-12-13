package data

import "strings"

// BuildQuery applies honeypot wrapper like the Java client.
func BuildQuery(display string, excludeHoneypot bool) (tabTitle, apiQuery string) {
	tabTitle = strings.TrimSpace(display)
	apiQuery = tabTitle
	if strings.HasPrefix(tabTitle, "(*)") {
		inner := tabTitle[3:]
		tabTitle = "(*)" + inner
		apiQuery = "(" + inner + ") && (is_honeypot=false && is_fraud=false)"
		return
	}
	if excludeHoneypot && !strings.Contains(apiQuery, "(is_honeypot=false && is_fraud=false)") {
		tabTitle = "(*)" + apiQuery
		apiQuery = "(" + apiQuery + ") && (is_honeypot=false && is_fraud=false)"
	}
	return
}

func TabQueryForAPI(tabTitle string) string {
	if strings.HasPrefix(tabTitle, "(*)") {
		inner := tabTitle[3:]
		return "(" + inner + ") && (is_honeypot=false && is_fraud=false)"
	}
	return tabTitle
}