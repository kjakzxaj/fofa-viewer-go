package favicon

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/spaolacci/murmur3"
	"github.com/wgpsec/fofa-viewer-go/internal/config"
	"github.com/wgpsec/fofa-viewer-go/internal/httpx"
)

func IconHashFromBase64(encoded string) string {
	s := strings.ReplaceAll(encoded, "\r", "") + "\n"
	h32 := murmur3.Sum32([]byte(s))
	return fmt.Sprintf("%d", int32(h32))
}

func QueryFromFile(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jpg", ".png", ".ico", ".svg":
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		enc := base64.StdEncoding.EncodeToString(b)
		return `icon_hash="` + IconHashFromBase64(enc) + `"`, nil
	default:
		return "", fmt.Errorf("文件格式错误或文件不存在！")
	}
}

func QueryFromURL(rawURL string, cfg config.Settings) (string, error) {
	client := httpx.New(cfg)
	link := rawURL
	if !strings.HasPrefix(link, "http") {
		link = "http://" + link
	}
	iconURL := fetchLinkIcon(link, client)
	if iconURL == "" {
		u, _ := url.Parse(link)
		iconURL = strings.TrimRight(u.Scheme+"://"+u.Host, "/") + "/favicon.ico"
	}
	code, body, err := client.GetBytes(iconURL)
	if err != nil || code != 200 || len(body) == 0 {
		return "", fmt.Errorf("该网站未提供favicon")
	}
	enc := base64.StdEncoding.EncodeToString(body)
	return `icon_hash="` + IconHashFromBase64(enc) + `"`, nil
}

func fetchLinkIcon(pageURL string, client *httpx.Client) string {
	code, html, err := client.Get(pageURL)
	if err != nil || code != 200 {
		return ""
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}
	var href string
	doc.Find("link").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		rel, _ := s.Attr("rel")
		if rel == "icon" || rel == "shortcut icon" {
			href, _ = s.Attr("href")
			return false
		}
		return true
	})
	if href == "" {
		return ""
	}
	if strings.HasPrefix(href, "http") {
		return href
	}
	if strings.HasPrefix(href, "/") {
		u, err := url.Parse(pageURL)
		if err != nil {
			return ""
		}
		return u.Scheme + "://" + u.Host + href
	}
	return ""
}