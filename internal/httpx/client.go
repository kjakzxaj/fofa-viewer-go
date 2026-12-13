package httpx

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/wgpsec/fofa-viewer-go/internal/config"
	"golang.org/x/net/proxy"
)

var userAgents = []string{
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.0 Safari/605.1.15",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:65.0) Gecko/20100101 Firefox/65.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/88.0.4324.41 Safari/537.36 Edg/88.0.705.22",
}

type Client struct {
	http *http.Client
}

func New(cfg config.Settings) *Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}
	if cfg.ProxyStatus && cfg.ProxyIP != "" && cfg.ProxyPort != "" {
		proxyAddr := net.JoinHostPort(cfg.ProxyIP, cfg.ProxyPort)
		if strings.EqualFold(cfg.ProxyType, "SOCKS5") {
			var auth *proxy.Auth
			if cfg.ProxyUser != "" {
				auth = &proxy.Auth{User: cfg.ProxyUser, Password: cfg.ProxyPassword}
			}
			d, err := proxy.SOCKS5("tcp", proxyAddr, auth, proxy.Direct)
			if err == nil {
				tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
					if cd, ok := d.(proxy.ContextDialer); ok {
						return cd.DialContext(ctx, network, addr)
					}
					return d.Dial(network, addr)
				}
			}
		} else {
			proxyURL, err := url.Parse("http://" + proxyAddr)
			if err == nil {
				if cfg.ProxyUser != "" {
					proxyURL.User = url.UserPassword(cfg.ProxyUser, cfg.ProxyPassword)
				}
				tr.Proxy = http.ProxyURL(proxyURL)
			}
		}
	}
	return &Client{http: &http.Client{Transport: tr, Timeout: 120 * time.Second}}
}

func (c *Client) Get(urlStr string) (int, string, error) {
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("User-Agent", userAgents[time.Now().UnixNano()%int64(len(userAgents))])
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, "", err
	}
	body := string(b)
	if resp.StatusCode == 200 {
		return 200, body, nil
	}
	msg := body
	if resp.StatusCode == 401 {
		msg = "请求错误状态码401，可能是没有在config中配置有效的key，或者您的账号权限不足无法使用api进行查询。"
	} else if resp.StatusCode == 502 {
		msg = "请求错误状态码502，可能是账号限制了每次请求的最大数量，建议尝试修改config中的maxSize为100"
	} else if len(msg) > 200 {
		msg = fmt.Sprintf("请求响应错误,状态码%d", resp.StatusCode)
	}
	return resp.StatusCode, msg, fmt.Errorf("%s", msg)
}

func (c *Client) GetBytes(urlStr string) (int, []byte, error) {
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", userAgents[0])
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, b, err
}