package data

import (
	"strconv"
	"strings"

	"github.com/wgpsec/fofa-viewer-go/internal/quakeapi"
)

// RowFromQuake maps a Quake service row into the unified table model.
func RowFromQuake(q quakeapi.Row) Row {
	port, _ := strconv.Atoi(strings.TrimSpace(q.Port))
	host := strings.TrimSpace(q.Hostname)
	if host == "" {
		host = strings.TrimSpace(q.IP)
	}
	title := strings.TrimSpace(q.Title)
	return Row{
		Host:           host,
		Title:          title,
		IP:             strings.TrimSpace(q.IP),
		Domain:         hostnameRootHint(host),
		Port:           port,
		Protocol:       strings.TrimSpace(q.Protocol),
		LastUpdateTime: strings.TrimSpace(q.Time),
		Sources:        "Quake",
	}
}

func hostnameRootHint(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return ""
	}
	return host
}