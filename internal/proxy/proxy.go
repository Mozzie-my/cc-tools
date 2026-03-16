package proxy

import (
	"cc-tool/internal/database"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Proxy struct {
	Type     string // HTTP, SOCKS5
	Host     string
	Port     string
	Username string
	Password string
}

func (p Proxy) URL() string {
	scheme := "http"
	if strings.EqualFold(p.Type, "SOCKS5") {
		scheme = "socks5"
	}
	if p.Username != "" {
		return fmt.Sprintf("%s://%s:%s@%s:%s", scheme, p.Username, p.Password, p.Host, p.Port)
	}
	return fmt.Sprintf("%s://%s:%s", scheme, p.Host, p.Port)
}

func (p Proxy) String() string {
	if p.Host == "" {
		return ""
	}
	if p.Username != "" {
		return fmt.Sprintf("%s:%s:%s:%s", p.Host, p.Port, p.Username, p.Password)
	}
	return fmt.Sprintf("%s:%s", p.Host, p.Port)
}

type Manager struct {
	mu      sync.Mutex
	proxies []Proxy
	index   int
	ptype   string
}

func NewManager() *Manager {
	return &Manager{}
}

// LoadFromSettings reads proxy config from database settings.
func (m *Manager) LoadFromSettings() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ptype, _ := database.GetSetting("proxy_type")
	addr, _ := database.GetSetting("proxy_address")
	apiURL, _ := database.GetSetting("proxy_api")

	if ptype == "" {
		ptype = "HTTP"
	}
	m.ptype = ptype
	m.proxies = nil
	m.index = 0

	// Parse static proxies (one per line)
	if addr != "" {
		for _, line := range strings.Split(addr, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			p := parseProxy(line, ptype)
			if p.Host != "" {
				m.proxies = append(m.proxies, p)
			}
		}
	}

	// Fetch from API if configured
	if apiURL != "" {
		fetched, err := fetchFromAPI(apiURL, ptype)
		if err == nil {
			m.proxies = append(m.proxies, fetched...)
		}
	}

	return nil
}

func (m *Manager) GetProxy() *Proxy {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.proxies) == 0 {
		return nil
	}
	p := m.proxies[m.index%len(m.proxies)]
	return &p
}

func (m *Manager) Rotate() *Proxy {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.proxies) == 0 {
		return nil
	}
	m.index = (m.index + 1) % len(m.proxies)
	p := m.proxies[m.index]
	return &p
}

func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.proxies)
}

func (m *Manager) AddProxies(lines []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		p := parseProxy(line, m.ptype)
		if p.Host != "" {
			m.proxies = append(m.proxies, p)
		}
	}
}

func parseProxy(s string, ptype string) Proxy {
	s = strings.TrimSpace(s)
	// Remove protocol prefix if present
	for _, prefix := range []string{"http://", "https://", "socks5://", "socks4://"} {
		if strings.HasPrefix(strings.ToLower(s), prefix) {
			s = s[len(prefix):]
			break
		}
	}

	p := Proxy{Type: ptype}
	parts := strings.Split(s, ":")
	switch len(parts) {
	case 2: // host:port
		p.Host = parts[0]
		p.Port = parts[1]
	case 4: // host:port:user:pass
		p.Host = parts[0]
		p.Port = parts[1]
		p.Username = parts[2]
		p.Password = parts[3]
	default:
		// try user:pass@host:port
		if at := strings.LastIndex(s, "@"); at > 0 {
			auth := s[:at]
			hostPort := s[at+1:]
			hp := strings.SplitN(hostPort, ":", 2)
			if len(hp) == 2 {
				up := strings.SplitN(auth, ":", 2)
				p.Host = hp[0]
				p.Port = hp[1]
				if len(up) == 2 {
					p.Username = up[0]
					p.Password = up[1]
				}
			}
		}
	}
	return p
}

func fetchFromAPI(apiURL string, ptype string) ([]Proxy, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var proxies []Proxy
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		p := parseProxy(line, ptype)
		if p.Host != "" {
			proxies = append(proxies, p)
		}
	}
	return proxies, nil
}
