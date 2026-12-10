package fofa

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"

	"github.com/wgpsec/fofa-viewer-go/internal/config"
	httpx "github.com/wgpsec/fofa-viewer-go/internal/httpx"
)

const searchPath = "/api/v1/search/next"

var baseFields = []string{"host", "title", "ip", "domain", "port", "protocol", "server", "link"}

type Client struct {
	cfg    config.Settings
	http   *httpx.Client
	fields []string
}

func NewClient(cfg config.Settings) *Client {
	return &Client{
		cfg:  cfg,
		http: httpx.New(cfg),
	}
}

func (c *Client) SetAdditionalFields(f []string) {
	c.fields = append([]string{}, f...)
}

func (c *Client) SearchURL(query string, full bool, next string) string {
	fields := strings.Join(append(baseFields, c.fields...), ",")
	q := base64.StdEncoding.EncodeToString([]byte(query))
	v := url.Values{}
	v.Set("key", c.cfg.Key)
	v.Set("size", fmt.Sprintf("%d", c.cfg.MaxSize))
	v.Set("fields", fields)
	v.Set("qbase64", q)
	if full {
		v.Set("full", "true")
	}
	if next != "" {
		v.Set("next", next)
	}
	return c.cfg.API + searchPath + "?" + v.Encode()
}

func (c *Client) Get(urlStr string) (int, string, error) {
	return c.http.Get(urlStr)
}

func (c *Client) QuotaInfo() (string, error) {
	infoURL := fmt.Sprintf("%s/api/v1/info/my?key=%s", c.cfg.API, url.QueryEscape(c.cfg.Key))
	code, body, err := c.http.Get(infoURL)
	if err != nil {
		return "", err
	}
	if code != 200 {
		return "", fmt.Errorf("状态码 %d", code)
	}
	return body, nil
}

func EncodeQ(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}