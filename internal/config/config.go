package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Settings mirrors config.properties beside the executable (Java fofa_viewer keys).
type Settings struct {
	Email        string `json:"email"`
	Key          string `json:"key"`
	API          string `json:"api"`
	MaxSize      int    `json:"maxSize"`
	CheckStatus  bool   `json:"checkStatus"`
	ProxyStatus  bool   `json:"proxyStatus"`
	ProxyType    string `json:"proxyType"`
	ProxyIP      string `json:"proxyIp"`
	ProxyPort    string `json:"proxyPort"`
	ProxyUser    string `json:"proxyUser"`
	ProxyPassword string `json:"proxyPassword"`
	QuakeToken    string `json:"quakeToken"`
	QuakeAPI      string `json:"quakeApi"`
}

func Default() Settings {
	return Settings{
		Email:   "xxxx",
		Key:     "xxxxx",
		API:     "https://fofa.info",
		MaxSize: 100,
		ProxyType: "HTTP",
	}
}

func ConfigPath(baseDir string) string {
	return filepath.Join(baseDir, "config.properties")
}

// Load reads config.properties; missing keys get defaults. Supports maxSize and max_size.
func Load(baseDir string) (Settings, error) {
	s := Default()
	path := ConfigPath(baseDir)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}
	defer f.Close()

	kv := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, "="); i >= 0 {
			kv[strings.TrimSpace(line[:i])] = strings.TrimSpace(line[i+1:])
		}
	}
	if v := kv["email"]; v != "" {
		s.Email = v
	}
	if v := kv["key"]; v != "" {
		s.Key = v
	}
	if v := kv["api"]; v != "" {
		s.API = strings.TrimRight(v, "/")
	}
	if v := firstNonEmpty(kv["maxSize"], kv["max_size"]); v != "" {
		if n, e := strconv.Atoi(v); e == nil && n > 0 {
			s.MaxSize = n
		}
	}
	s.CheckStatus = kv["check_status"] == "on"
	s.ProxyStatus = kv["proxy_status"] == "on"
	if v := kv["proxy_type"]; v != "" {
		s.ProxyType = v
	}
	s.ProxyIP = kv["proxy_ip"]
	s.ProxyPort = kv["proxy_port"]
	s.ProxyUser = kv["proxy_user"]
	s.ProxyPassword = kv["proxy_password"]
	s.QuakeToken = kv["quake_token"]
	if v := firstNonEmpty(kv["quake_api"], kv["quakeApi"]); v != "" {
		s.QuakeAPI = strings.TrimRight(v, "/")
	} else {
		s.QuakeAPI = "https://quake.360.net"
	}
	return s, sc.Err()
}

// Save writes config.properties using Java-compatible keys (max_size in file for dialog parity; also maxSize for README).
func Save(baseDir string, s Settings) error {
	if s.MaxSize <= 0 {
		s.MaxSize = 100
	}
	if s.API == "" {
		s.API = "https://fofa.info"
	}
	path := ConfigPath(baseDir)
	var b strings.Builder
	b.WriteString("# Fofa Viewer config (compatible with Java fofa_viewer)\n")
	writeKV(&b, "email", s.Email)
	writeKV(&b, "key", s.Key)
	writeKV(&b, "api", s.API)
	writeKV(&b, "maxSize", strconv.Itoa(s.MaxSize))
	writeKV(&b, "max_size", strconv.Itoa(s.MaxSize))
	check := "off"
	if s.CheckStatus {
		check = "on"
	}
	writeKV(&b, "check_status", check)
	proxy := "off"
	if s.ProxyStatus {
		proxy = "on"
	}
	writeKV(&b, "proxy_status", proxy)
	writeKV(&b, "proxy_type", s.ProxyType)
	writeKV(&b, "proxy_ip", s.ProxyIP)
	writeKV(&b, "proxy_port", s.ProxyPort)
	writeKV(&b, "proxy_user", s.ProxyUser)
	writeKV(&b, "proxy_password", s.ProxyPassword)
	writeKV(&b, "quake_token", s.QuakeToken)
	if s.QuakeAPI == "" {
		s.QuakeAPI = "https://quake.360.net"
	}
	writeKV(&b, "quake_api", s.QuakeAPI)
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

func writeKV(b *strings.Builder, k, v string) {
	b.WriteString(k)
	b.WriteByte('=')
	b.WriteString(v)
	b.WriteByte('\n')
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}