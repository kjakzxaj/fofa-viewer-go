package cert

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/wgpsec/fofa-viewer-go/internal/config"
)

// QueryFromHost connects with verified TLS and returns cert="serial" FOFA syntax.
func QueryFromHost(host string, _ config.Settings) (string, error) {
	raw := strings.TrimSpace(host)
	if raw == "" {
		return "", fmt.Errorf("host 为空")
	}
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	hostname := u.Hostname()
	if hostname == "" {
		return "", fmt.Errorf("无效 host")
	}
	addr := net.JoinHostPort(hostname, "443")

	dialer := &net.Dialer{Timeout: 8 * time.Second}
	rawConn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return "", err
	}
	tlsCfg := &tls.Config{ServerName: hostname, MinVersion: tls.VersionTLS12}
	conn := tls.Client(rawConn, tlsCfg)
	if err := conn.Handshake(); err != nil {
		rawConn.Close()
		return "", err
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return "", fmt.Errorf("未获取到证书")
	}
	serial := state.PeerCertificates[0].SerialNumber.String()
	return fmt.Sprintf(`cert="%s"`, serial), nil
}