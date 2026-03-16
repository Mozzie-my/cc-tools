package browser

import (
	"cc-tool/internal/database"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

type Browser struct {
	browser      *rod.Browser
	launcher     *launcher.Launcher
	timeout      time.Duration
	browserType  string // "local" or "bitbrowser"
	bitProfileID string // BitBrowser profile ID for cleanup
	localUA      string // random UA for local Chrome
	proxyExtDir  string // temp proxy auth extension dir (cleanup on close)
}

// randomUA returns a random Chrome user agent string (different each call).
func randomUA() string {
	uas := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36",
	}
	return uas[rand.Intn(len(uas))]
}

type Options struct {
	BrowserPath string
	Headless    bool
	UserAgent   string
	ProxyURL    string
	BrowserType string // "local" or "bitbrowser"
}

// LoadOptionsFromSettings reads browser config from the database.
func LoadOptionsFromSettings() Options {
	opts := Options{Headless: true, BrowserType: "local"}
	opts.BrowserPath, _ = database.GetSetting("browser_path")
	headless, _ := database.GetSetting("browser_headless")
	opts.Headless = headless != "false"
	opts.UserAgent, _ = database.GetSetting("browser_user_agent")
	browserType, _ := database.GetSetting("browser_type")
	if browserType != "" {
		opts.BrowserType = browserType
	}
	return opts
}

// Launch creates a browser instance based on the configured type.
func Launch(opts Options) (*Browser, error) {
	if opts.BrowserType == "bitbrowser" {
		return launchBitBrowser(opts)
	}
	return launchLocal(opts)
}

// launchLocal launches a local Chrome instance.
func launchLocal(opts Options) (*Browser, error) {
	l := launcher.New()
	if opts.BrowserPath != "" {
		l = l.Bin(opts.BrowserPath)
	}
	if opts.Headless {
		l = l.Headless(true)
	} else {
		l = l.Headless(false)
	}

	// Parse proxy
	proxyUser := ""
	proxyPass := ""
	extDir := ""
	if opts.ProxyURL != "" {
		fmt.Printf("[Chrome] 原始代理URL: %s\n", opts.ProxyURL)
		proxyStr := opts.ProxyURL
		scheme := "http"
		if strings.HasPrefix(proxyStr, "socks5://") {
			scheme = "socks5"
			proxyStr = strings.TrimPrefix(proxyStr, "socks5://")
		} else if strings.HasPrefix(proxyStr, "http://") {
			proxyStr = strings.TrimPrefix(proxyStr, "http://")
		} else if strings.HasPrefix(proxyStr, "https://") {
			proxyStr = strings.TrimPrefix(proxyStr, "https://")
		}

		hostPort := proxyStr
		if strings.Contains(proxyStr, "@") {
			atIdx := strings.LastIndex(proxyStr, "@")
			authPart := proxyStr[:atIdx]
			hostPort = proxyStr[atIdx+1:]
			authParts := strings.SplitN(authPart, ":", 2)
			if len(authParts) == 2 {
				proxyUser = authParts[0]
				proxyPass = authParts[1]
			}
		}
		proxyURL := scheme + "://" + hostPort
		fmt.Printf("[Chrome] 解析后: proxy=%s user=%s pass=%s\n", proxyURL, proxyUser, proxyPass)
		l = l.Proxy(proxyURL)

		// For authenticated proxy: create a temp Chrome extension
		if proxyUser != "" {
			dir, err := createProxyAuthExtension(proxyUser, proxyPass)
			if err == nil {
				extDir = dir
				l = l.Set("load-extension", dir)
			}
		}
	}

	u, err := l.Launch()
	if err != nil {
		return nil, fmt.Errorf("failed to launch browser: %w", err)
	}

	b := rod.New().ControlURL(u)
	if err := b.Connect(); err != nil {
		return nil, fmt.Errorf("failed to connect browser: %w", err)
	}

	// Set random UA for local Chrome
	ua := opts.UserAgent
	if ua == "" {
		ua = randomUA()
	}

	return &Browser{browser: b, launcher: nil, browserType: "local", localUA: ua, proxyExtDir: extDir}, nil
}

// createProxyAuthExtension creates a temporary Chrome extension that
// auto-fills proxy authentication credentials.
func createProxyAuthExtension(user, pass string) (string, error) {
	dir, err := os.MkdirTemp("", "proxy-auth-ext-")
	if err != nil {
		return "", err
	}

	manifest := `{
  "version": "1.0.0",
  "manifest_version": 2,
  "name": "Proxy Auth",
  "permissions": ["proxy", "tabs", "unlimitedStorage", "storage", "webRequest", "webRequestBlocking", "<all_urls>"],
  "background": {"scripts": ["background.js"]},
  "minimum_chrome_version": "22.0.0"
}`

	background := fmt.Sprintf(`chrome.webRequest.onAuthRequired.addListener(
  function(details) {
    return {authCredentials: {username: "%s", password: "%s"}};
  },
  {urls: ["<all_urls>"]},
  ["blocking"]
);`, user, pass)

	if err := os.WriteFile(dir+"/manifest.json", []byte(manifest), 0644); err != nil {
		return "", err
	}
	if err := os.WriteFile(dir+"/background.js", []byte(background), 0644); err != nil {
		return "", err
	}
	return dir, nil
}

// ── BitBrowser integration ──────────────────────────────────

const bitBrowserAPI = "http://127.0.0.1:54345"

type bitOpenResponse struct {
	Success bool   `json:"success"`
	Data    struct {
		WS string `json:"ws"`
	} `json:"data"`
	Msg string `json:"msg"`
}

type bitCreateResponse struct {
	Success bool   `json:"success"`
	Data    struct {
		ID string `json:"id"`
	} `json:"data"`
	Msg string `json:"msg"`
}

// launchBitBrowser creates a new profile in BitBrowser and connects via CDP.
func launchBitBrowser(opts Options) (*Browser, error) {
	// Step 1: Create a temporary browser profile
	profileID, err := bitCreateProfile(opts)
	if err != nil {
		return nil, fmt.Errorf("BitBrowser创建配置失败: %w", err)
	}

	// Step 2: Open the browser profile
	wsURL, err := bitOpenProfile(profileID)
	if err != nil {
		return nil, fmt.Errorf("BitBrowser启动失败: %w", err)
	}

	// Step 3: Connect rod to the BitBrowser CDP endpoint
	b := rod.New().ControlURL(wsURL)
	if err := b.Connect(); err != nil {
		return nil, fmt.Errorf("BitBrowser CDP连接失败: %w", err)
	}

	return &Browser{
		browser:      b,
		browserType:  "bitbrowser",
		bitProfileID: profileID,
	}, nil
}

// bitCreateProfile creates a new browser profile via BitBrowser API.
// Each call generates a unique fingerprint — leave fields empty for BitBrowser to randomize.
func bitCreateProfile(opts Options) (string, error) {
	// Only set essential fingerprint fields; empty values = BitBrowser auto-randomizes
	// This ensures every window has a different fingerprint (UA, canvas, webGL, fonts, etc.)
	browserFingerPrint := map[string]interface{}{
		"coreVersion": "130",
		"ostype":      "PC",
		"os":          "Win32",
		"osVersion":   "11,10",
		// All other fields left empty → BitBrowser generates random values:
		// userAgent, canvas, webGL, webGLMeta, audioContext, fonts,
		// hardwareConcurrency, deviceMemory, clientRects, etc.
	}

	payload := map[string]interface{}{
		"name":               fmt.Sprintf("cc-tool-%d", time.Now().UnixMilli()),
		"remark":             "auto created by cc-tool",
		"proxyMethod":        2,
		"browserFingerPrint": browserFingerPrint,
		"workbench":          "disable",
	}

	if opts.ProxyURL != "" {
		// Parse proxy URL: supports multiple formats
		// Format 1: scheme://user:pass@host:port (from Proxy.URL())
		// Format 2: host:port:user:pass (raw)
		// Format 3: host:port
		proxyStr := opts.ProxyURL
		proxyType := "http"
		host := ""
		port := 0
		user := ""
		pass := ""

		// Extract scheme
		if strings.HasPrefix(proxyStr, "socks5://") {
			proxyType = "socks5"
			proxyStr = strings.TrimPrefix(proxyStr, "socks5://")
		} else if strings.HasPrefix(proxyStr, "https://") {
			proxyType = "https"
			proxyStr = strings.TrimPrefix(proxyStr, "https://")
		} else if strings.HasPrefix(proxyStr, "http://") {
			proxyType = "http"
			proxyStr = strings.TrimPrefix(proxyStr, "http://")
		}

		if strings.Contains(proxyStr, "@") {
			// Format: user:pass@host:port
			atIdx := strings.LastIndex(proxyStr, "@")
			authPart := proxyStr[:atIdx]
			hostPart := proxyStr[atIdx+1:]

			authParts := strings.SplitN(authPart, ":", 2)
			if len(authParts) == 2 {
				user = authParts[0]
				pass = authParts[1]
			}
			hostParts := strings.SplitN(hostPart, ":", 2)
			if len(hostParts) >= 1 {
				host = hostParts[0]
			}
			if len(hostParts) >= 2 {
				fmt.Sscanf(hostParts[1], "%d", &port)
			}
		} else {
			// Format: host:port or host:port:user:pass
			parts := strings.SplitN(proxyStr, ":", 4)
			if len(parts) >= 1 {
				host = parts[0]
			}
			if len(parts) >= 2 {
				fmt.Sscanf(parts[1], "%d", &port)
			}
			if len(parts) >= 4 {
				user = parts[2]
				pass = parts[3]
			}
		}

		payload["proxyType"] = proxyType
		payload["host"] = host
		payload["port"] = port
		if user != "" {
			payload["proxyUserName"] = user
			payload["proxyPassword"] = pass
		}
	} else {
		payload["proxyType"] = "noproxy"
	}

	jsonData, _ := json.Marshal(payload)
	fmt.Printf("[BitBrowser] 创建窗口请求: %s\n", string(jsonData))
	resp, err := http.Post(bitBrowserAPI+"/browser/update", "application/json",
		strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result bitCreateResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %s", string(body))
	}
	if !result.Success {
		return "", fmt.Errorf("创建失败: %s", result.Msg)
	}
	return result.Data.ID, nil
}

// bitOpenProfile opens a BitBrowser profile and returns the CDP WebSocket URL.
func bitOpenProfile(profileID string) (string, error) {
	payload := map[string]interface{}{
		"id": profileID,
	}
	jsonData, _ := json.Marshal(payload)
	resp, err := http.Post(bitBrowserAPI+"/browser/open", "application/json",
		strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result bitOpenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %s", string(body))
	}
	if !result.Success {
		return "", fmt.Errorf("启动失败: %s", result.Msg)
	}
	if result.Data.WS == "" {
		return "", fmt.Errorf("未获取到WebSocket地址")
	}
	return result.Data.WS, nil
}

// bitCloseProfile closes a BitBrowser profile.
func bitCloseProfile(profileID string) {
	payload := map[string]interface{}{
		"id": profileID,
	}
	jsonData, _ := json.Marshal(payload)
	http.Post(bitBrowserAPI+"/browser/close", "application/json",
		strings.NewReader(string(jsonData)))
}

// BitCleanAllProfiles lists all cc-tool profiles in BitBrowser and deletes them.
func BitCleanAllProfiles() (int, error) {
	// List all profiles, page by page (page starts from 0)
	var allIDs []string
	page := 0
	for {
		payload := map[string]interface{}{
			"page":     page,
			"pageSize": 100,
		}
		jsonData, _ := json.Marshal(payload)
		resp, err := http.Post(bitBrowserAPI+"/browser/list", "application/json",
			strings.NewReader(string(jsonData)))
		if err != nil {
			return 0, fmt.Errorf("查询失败: %w", err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var result struct {
			Success bool `json:"success"`
			Data    struct {
				List []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"list"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return 0, fmt.Errorf("解析失败: %s", string(body))
		}
		if !result.Success || len(result.Data.List) == 0 {
			break
		}
		for _, p := range result.Data.List {
			// Only delete profiles created by cc-tool
			if strings.HasPrefix(p.Name, "cc-tool-") {
				allIDs = append(allIDs, p.ID)
			}
		}
		if len(result.Data.List) < 100 {
			break
		}
		page++
	}

	if len(allIDs) == 0 {
		return 0, nil
	}

	// Close all windows first via /browser/close/all
	http.Post(bitBrowserAPI+"/browser/close/all", "application/json",
		strings.NewReader("{}"))
	// Wait 5s as docs recommend after close
	time.Sleep(5 * time.Second)

	// Batch delete via /browser/delete/ids (max 100 per call)
	for i := 0; i < len(allIDs); i += 100 {
		end := i + 100
		if end > len(allIDs) {
			end = len(allIDs)
		}
		batch := allIDs[i:end]
		payload := map[string]interface{}{
			"ids": batch,
		}
		jsonData, _ := json.Marshal(payload)
		http.Post(bitBrowserAPI+"/browser/delete/ids", "application/json",
			strings.NewReader(string(jsonData)))
	}

	return len(allIDs), nil
}

// bitDeleteProfile deletes a single BitBrowser profile.
func bitDeleteProfile(profileID string) {
	payload := map[string]interface{}{
		"id": profileID,
	}
	jsonData, _ := json.Marshal(payload)
	http.Post(bitBrowserAPI+"/browser/delete", "application/json",
		strings.NewReader(string(jsonData)))
}

func (b *Browser) Close() {
	// For BitBrowser: close and delete the profile first, before closing rod
	if b.browserType == "bitbrowser" && b.bitProfileID != "" {
		bitCloseProfile(b.bitProfileID)
		// Wait 5s for process to fully exit (as per BitBrowser docs)
		time.Sleep(5 * time.Second)
		bitDeleteProfile(b.bitProfileID)
		b.bitProfileID = "" // prevent double-delete
	}
	if b.browser != nil {
		// Recover from potential panic (BitBrowser CDP may already be gone)
		func() {
			defer func() { recover() }()
			b.browser.MustClose()
		}()
		b.browser = nil
	}
	// Clean up temp proxy auth extension
	if b.proxyExtDir != "" {
		os.RemoveAll(b.proxyExtDir)
		b.proxyExtDir = ""
	}
}

func (b *Browser) NewPage(url string, ua string, timeout time.Duration) (*rod.Page, error) {
	b.timeout = timeout

	if b.browserType == "bitbrowser" {
		// BitBrowser: get the existing first page instead of creating a new one
		pages, err := b.browser.Pages()
		if err != nil {
			return nil, fmt.Errorf("获取BitBrowser页面失败: %w", err)
		}
		var page *rod.Page
		if len(pages) > 0 {
			page = pages[0]
		} else {
			page, err = b.browser.Page(proto.TargetCreateTarget{URL: url})
			if err != nil {
				return nil, err
			}
		}
		// Initialize rod's JS context so native methods (Element, Click, etc.) work
		page.MustWaitLoad()
		_, _ = page.Evaluate(rod.Eval("1+1"))
		return page, nil
	}

	// Local browser: create new page as before
	page, err := b.browser.Page(proto.TargetCreateTarget{URL: url})
	if err != nil {
		return nil, err
	}
	// Apply UA: prefer passed-in ua, fallback to random localUA
	effectiveUA := ua
	if effectiveUA == "" {
		effectiveUA = b.localUA
	}
	if effectiveUA != "" {
		page.MustSetUserAgent(&proto.NetworkSetUserAgentOverride{UserAgent: effectiveUA})
	}
	return page, nil
}

func (b *Browser) opTimeout(page *rod.Page) *rod.Page {
	if b.timeout > 0 {
		return page.Timeout(b.timeout)
	}
	return page
}

func (b *Browser) Navigate(page *rod.Page, url string) error {
	return b.opTimeout(page).Navigate(url)
}

func (b *Browser) WaitLoad(page *rod.Page) error {
	return b.opTimeout(page).WaitLoad()
}

func (b *Browser) WaitSelector(page *rod.Page, selector string, timeout time.Duration) error {
	t := timeout
	if t <= 0 {
		t = b.timeout
	}
	p := page
	if t > 0 {
		p = page.Timeout(t)
	}
	_, err := p.Element(selector)
	return err
}

func (b *Browser) Click(page *rod.Page, selector string) error {
	el, err := b.opTimeout(page).Element(selector)
	if err != nil {
		return err
	}
	return el.Click(proto.InputMouseButtonLeft, 1)
}

func (b *Browser) Fill(page *rod.Page, selector, value string) error {
	el, err := b.opTimeout(page).Element(selector)
	if err != nil {
		return err
	}
	return el.Input(value)
}

func (b *Browser) GetText(page *rod.Page, selector string) (string, error) {
	el, err := b.opTimeout(page).Element(selector)
	if err != nil {
		return "", err
	}
	return el.Text()
}

func (b *Browser) Screenshot(page *rod.Page) (string, error) {
	data, err := page.Screenshot(true, nil)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// FillIframe finds an iframe inside the container selector, switches into it,
// and types the value into the input element inside that iframe.
func (b *Browser) FillIframe(page *rod.Page, containerSelector, value string) error {
	// BitBrowser: rod's Frame() causes nil pointer panic, use CDP Input method
	if b.browserType == "bitbrowser" {
		return b.fillIframeByFrameTree(page, containerSelector, value)
	}
	// Local browser: use rod's native Frame() method
	iframeEl, err := b.opTimeout(page).Element(containerSelector + " iframe")
	if err != nil {
		return fmt.Errorf("找不到iframe(%s): %w", containerSelector, err)
	}
	frame, err := iframeEl.Frame()
	if err != nil {
		return fmt.Errorf("无法进入iframe(%s): %w", containerSelector, err)
	}
	input, err := frame.Timeout(b.timeout).Element("input")
	if err != nil {
		return fmt.Errorf("iframe内找不到input(%s): %w", containerSelector, err)
	}
	return input.Input(value)
}

// fillIframeByFrameTree scrolls the iframe into view, clicks it via CDP mouse events,
// then types the value using Input.insertText.
func (b *Browser) fillIframeByFrameTree(page *rod.Page, containerSelector, value string) error {
	// Retry up to 3 times (iframe may not be ready on first attempt)
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			fmt.Printf("[fillIframe] %s 第%d次重试...\n", containerSelector, attempt+1)
			time.Sleep(1 * time.Second)
		}

		// Step 1: Scroll iframe into view and get its viewport coordinates
		clickJS := fmt.Sprintf(`(function(){
			var container = document.querySelector('%s');
			if(!container) return 'container not found';
			var iframe = container.querySelector('iframe');
			if(!iframe) return 'iframe not found';
			iframe.scrollIntoView({block: 'center'});
			var rect = iframe.getBoundingClientRect();
			return JSON.stringify({x: rect.x + rect.width/2, y: rect.y + rect.height/2});
		})()`, containerSelector)

		evalResult, err := proto.RuntimeEvaluate{
			Expression:    clickJS,
			ReturnByValue: true,
		}.Call(page)
		if err != nil {
			return fmt.Errorf("获取iframe位置失败: %w", err)
		}
		resultStr := ""
		if evalResult.Result.Value.Raw() != nil {
			resultStr = evalResult.Result.Value.Str()
		}
		if strings.Contains(resultStr, "not found") {
			if attempt < 2 {
				continue
			}
			return fmt.Errorf("找不到iframe(%s): %s", containerSelector, resultStr)
		}

		var pos struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}
		if err := json.Unmarshal([]byte(resultStr), &pos); err != nil {
			return fmt.Errorf("解析iframe位置失败: %s", resultStr)
		}

		time.Sleep(500 * time.Millisecond)

		// Step 2: Click to focus the iframe input field
		_ = proto.InputDispatchMouseEvent{
			Type:       proto.InputDispatchMouseEventTypeMousePressed,
			X:          pos.X,
			Y:          pos.Y,
			Button:     proto.InputMouseButtonLeft,
			ClickCount: 1,
		}.Call(page)
		time.Sleep(80 * time.Millisecond)
		_ = proto.InputDispatchMouseEvent{
			Type:       proto.InputDispatchMouseEventTypeMouseReleased,
			X:          pos.X,
			Y:          pos.Y,
			Button:     proto.InputMouseButtonLeft,
			ClickCount: 1,
		}.Call(page)

		time.Sleep(800 * time.Millisecond)

		// Step 3: Type each character individually (more reliable than insertText for some iframes)
		for _, ch := range value {
			char := string(ch)
			_ = proto.InputDispatchKeyEvent{
				Type: proto.InputDispatchKeyEventTypeKeyDown,
				Key:  char, Text: char,
			}.Call(page)
			_ = proto.InputDispatchKeyEvent{
				Type: proto.InputDispatchKeyEventTypeKeyUp,
				Key:  char,
			}.Call(page)
			time.Sleep(time.Duration(30+rand.Intn(60)) * time.Millisecond)
		}

		time.Sleep(300 * time.Millisecond)

		// Step 4: Press Tab to trigger blur/validation
		_ = proto.InputDispatchKeyEvent{
			Type:                  proto.InputDispatchKeyEventTypeKeyDown,
			Key:                   "Tab",
			Code:                  "Tab",
			WindowsVirtualKeyCode: 9,
			NativeVirtualKeyCode:  9,
		}.Call(page)
		_ = proto.InputDispatchKeyEvent{
			Type:                  proto.InputDispatchKeyEventTypeKeyUp,
			Key:                   "Tab",
			Code:                  "Tab",
			WindowsVirtualKeyCode: 9,
			NativeVirtualKeyCode:  9,
		}.Call(page)

		time.Sleep(300 * time.Millisecond)
		return nil
	}
	return fmt.Errorf("fillIframeByFrameTree 重试耗尽: %s", containerSelector)
}

// TypeField clicks on an input field then types each character with CDP keyboard events.
// This generates real keyboard events that reCAPTCHA can see.
func (b *Browser) TypeField(page *rod.Page, selector, value string) error {
	// Get field position via JS
	js := fmt.Sprintf(`(function(){
		var el = document.querySelector('%s');
		if(!el) return 'not found';
		el.scrollIntoView({block: 'center'});
		var rect = el.getBoundingClientRect();
		return JSON.stringify({x: rect.x + rect.width/2, y: rect.y + rect.height/2});
	})()`, selector)

	evalResult, err := proto.RuntimeEvaluate{
		Expression:    js,
		ReturnByValue: true,
	}.Call(page)
	if err != nil {
		return fmt.Errorf("获取字段位置失败: %w", err)
	}
	resultStr := ""
	if evalResult.Result.Value.Raw() != nil {
		resultStr = evalResult.Result.Value.Str()
	}
	if resultStr == "not found" {
		return fmt.Errorf("找不到字段: %s", selector)
	}

	var pos struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	if err := json.Unmarshal([]byte(resultStr), &pos); err != nil {
		return fmt.Errorf("解析位置失败: %s", resultStr)
	}

	time.Sleep(time.Duration(200+rand.Intn(300)) * time.Millisecond)

	// Click to focus
	_ = proto.InputDispatchMouseEvent{
		Type: proto.InputDispatchMouseEventTypeMousePressed,
		X: pos.X, Y: pos.Y,
		Button: proto.InputMouseButtonLeft, ClickCount: 1,
	}.Call(page)
	time.Sleep(50 * time.Millisecond)
	_ = proto.InputDispatchMouseEvent{
		Type: proto.InputDispatchMouseEventTypeMouseReleased,
		X: pos.X, Y: pos.Y,
		Button: proto.InputMouseButtonLeft, ClickCount: 1,
	}.Call(page)

	time.Sleep(time.Duration(200+rand.Intn(300)) * time.Millisecond)

	// Clear existing value with Ctrl+A then Backspace
	_ = proto.InputDispatchKeyEvent{
		Type: proto.InputDispatchKeyEventTypeKeyDown,
		Key: "a", Code: "KeyA",
		Modifiers: 2, // Ctrl
	}.Call(page)
	_ = proto.InputDispatchKeyEvent{
		Type: proto.InputDispatchKeyEventTypeKeyUp,
		Key: "a", Code: "KeyA",
	}.Call(page)
	_ = proto.InputDispatchKeyEvent{
		Type: proto.InputDispatchKeyEventTypeKeyDown,
		Key: "Backspace", Code: "Backspace",
		WindowsVirtualKeyCode: 8,
	}.Call(page)
	_ = proto.InputDispatchKeyEvent{
		Type: proto.InputDispatchKeyEventTypeKeyUp,
		Key: "Backspace", Code: "Backspace",
	}.Call(page)

	time.Sleep(100 * time.Millisecond)

	// Type each character with random delays
	for _, ch := range value {
		char := string(ch)
		_ = proto.InputDispatchKeyEvent{
			Type: proto.InputDispatchKeyEventTypeKeyDown,
			Key: char, Text: char,
		}.Call(page)
		_ = proto.InputDispatchKeyEvent{
			Type: proto.InputDispatchKeyEventTypeKeyUp,
			Key: char,
		}.Call(page)
		// Random typing speed: 30-120ms per character
		time.Sleep(time.Duration(30+rand.Intn(90)) * time.Millisecond)
	}

	time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
	return nil
}

// HumanMove generates random mouse movements across the page to look human.
func (b *Browser) HumanMove(page *rod.Page) {
	moves := 3 + rand.Intn(5)
	x := 300.0 + float64(rand.Intn(400))
	y := 200.0 + float64(rand.Intn(300))

	for i := 0; i < moves; i++ {
		targetX := 100.0 + float64(rand.Intn(800))
		targetY := 100.0 + float64(rand.Intn(500))
		steps := 5 + rand.Intn(10)

		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			t = t * t * (3 - 2*t) // ease-in-out
			curX := x + (targetX-x)*t
			curY := y + (targetY-y)*t

			_ = proto.InputDispatchMouseEvent{
				Type: proto.InputDispatchMouseEventTypeMouseMoved,
				X: curX, Y: curY,
			}.Call(page)
			time.Sleep(time.Duration(10+rand.Intn(20)) * time.Millisecond)
		}
		x = targetX
		y = targetY
		time.Sleep(time.Duration(100+rand.Intn(500)) * time.Millisecond)
	}
}

// ClickElement simulates a real mouse move + click on an element.
// Uses multiple selectors as fallback: selector, button[type=submit], button containing text.
func (b *Browser) ClickElement(page *rod.Page, selector string) error {
	// Get element position via JS
	js := fmt.Sprintf(`(function(){
		var btn = document.querySelector('%s');
		if(!btn) btn = document.querySelector('button[type="submit"]');
		if(!btn){
			var bs = document.querySelectorAll('button');
			for(var i=0;i<bs.length;i++){
				if(bs[i].textContent.trim().toUpperCase()==='SUBSCRIBE'){btn=bs[i];break;}
			}
		}
		if(!btn) return 'not found';
		btn.scrollIntoView({block: 'center'});
		var rect = btn.getBoundingClientRect();
		return JSON.stringify({x: rect.x + rect.width/2, y: rect.y + rect.height/2});
	})()`, selector)

	evalResult, err := proto.RuntimeEvaluate{
		Expression:    js,
		ReturnByValue: true,
	}.Call(page)
	if err != nil {
		return fmt.Errorf("获取按钮位置失败: %w", err)
	}
	resultStr := ""
	if evalResult.Result.Value.Raw() != nil {
		resultStr = evalResult.Result.Value.Str()
	}
	if resultStr == "not found" {
		return fmt.Errorf("找不到按钮: %s", selector)
	}

	var pos struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	if err := json.Unmarshal([]byte(resultStr), &pos); err != nil {
		return fmt.Errorf("解析位置失败: %s", resultStr)
	}

	// Simulate mouse movement from a random starting point to the button
	startX := pos.X - 100 - float64(time.Now().UnixNano()%100)
	startY := pos.Y - 50 - float64(time.Now().UnixNano()%50)
	steps := 10 + int(time.Now().UnixNano()%10)

	for i := 0; i <= steps; i++ {
		progress := float64(i) / float64(steps)
		// Ease-in-out curve
		t := progress * progress * (3 - 2*progress)
		curX := startX + (pos.X-startX)*t
		curY := startY + (pos.Y-startY)*t

		_ = proto.InputDispatchMouseEvent{
			Type: proto.InputDispatchMouseEventTypeMouseMoved,
			X:    curX,
			Y:    curY,
		}.Call(page)
		time.Sleep(time.Duration(15+time.Now().UnixNano()%20) * time.Millisecond)
	}

	// Small pause before clicking (human-like hesitation)
	time.Sleep(time.Duration(100+time.Now().UnixNano()%200) * time.Millisecond)

	// Mouse down
	_ = proto.InputDispatchMouseEvent{
		Type:       proto.InputDispatchMouseEventTypeMousePressed,
		X:          pos.X,
		Y:          pos.Y,
		Button:     proto.InputMouseButtonLeft,
		ClickCount: 1,
	}.Call(page)

	// Small delay between press and release (human-like)
	time.Sleep(time.Duration(50+time.Now().UnixNano()%100) * time.Millisecond)

	// Mouse up
	_ = proto.InputDispatchMouseEvent{
		Type:       proto.InputDispatchMouseEventTypeMouseReleased,
		X:          pos.X,
		Y:          pos.Y,
		Button:     proto.InputMouseButtonLeft,
		ClickCount: 1,
	}.Call(page)

	return nil
}

func (b *Browser) Eval(page *rod.Page, js string) (string, error) {
	// Use CDP Runtime.evaluate directly to run raw JS without Rod's function wrapping.
	evalResult, err := proto.RuntimeEvaluate{
		Expression:    js,
		ReturnByValue: true,
		AwaitPromise:  true,
	}.Call(page)
	if err != nil {
		return "", err
	}
	if evalResult.ExceptionDetails != nil {
		return "", fmt.Errorf("eval js error: %s", evalResult.ExceptionDetails.Text)
	}
	val := evalResult.Result.Value
	if val.Raw() == nil {
		return "", nil
	}
	return val.String(), nil
}

// HookXHR injects JS to intercept both XHR and fetch responses matching a URL pattern.
// Must be called BEFORE the request is made. Results are stored in window.__xhrResults.
func (b *Browser) HookXHR(page *rod.Page, urlPattern string) error {
	js := fmt.Sprintf(`(function(){
		window.__xhrResults = [];
		var pattern = '%s';

		// Hook XMLHttpRequest
		var origOpen = XMLHttpRequest.prototype.open;
		var origSend = XMLHttpRequest.prototype.send;
		XMLHttpRequest.prototype.open = function(method, url){
			this.__url = url;
			return origOpen.apply(this, arguments);
		};
		XMLHttpRequest.prototype.send = function(){
			var xhr = this;
			xhr.addEventListener('load', function(){
				if(xhr.__url && xhr.__url.indexOf(pattern) !== -1){
					window.__xhrResults.push({
						type: 'xhr',
						url: xhr.__url,
						status: xhr.status,
						body: xhr.responseText
					});
					console.log('[hook] XHR captured: ' + xhr.__url);
				}
			});
			return origSend.apply(this, arguments);
		};

		// Hook fetch
		var origFetch = window.fetch;
		window.fetch = function(input, init){
			var url = (typeof input === 'string') ? input : (input.url || '');
			return origFetch.apply(this, arguments).then(function(response){
				if(url.indexOf(pattern) !== -1){
					var cloned = response.clone();
					cloned.text().then(function(body){
						window.__xhrResults.push({
							type: 'fetch',
							url: url,
							status: response.status,
							body: body
						});
						console.log('[hook] Fetch captured: ' + url);
					});
				}
				return response;
			});
		};

		return 'xhr+fetch hook installed for: ' + pattern;
	})()`, urlPattern)

	_, err := proto.RuntimeEvaluate{
		Expression:    js,
		ReturnByValue: true,
	}.Call(page)
	return err
}

// GetXHRResult retrieves captured XHR responses. Returns the last one.
func (b *Browser) GetXHRResult(page *rod.Page) (string, error) {
	js := `(function(){
		if(!window.__xhrResults || window.__xhrResults.length === 0) return '';
		var last = window.__xhrResults[window.__xhrResults.length - 1];
		return last.body || '';
	})()`

	evalResult, err := proto.RuntimeEvaluate{
		Expression:    js,
		ReturnByValue: true,
	}.Call(page)
	if err != nil {
		return "", err
	}
	if evalResult.Result.Value.Raw() == nil {
		return "", nil
	}
	return evalResult.Result.Value.Str(), nil
}

// EnableNetwork enables CDP Network domain for monitoring (no JS modification).
func (b *Browser) EnableNetwork(page *rod.Page) error {
	return proto.NetworkEnable{}.Call(page)
}

// WaitCDPResponse uses CDP Network events to wait for a response matching urlPattern.
// This does NOT modify any page JavaScript - purely passive monitoring via CDP.
func (b *Browser) WaitCDPResponse(page *rod.Page, urlPattern string, timeout time.Duration) (string, error) {
	type requestInfo struct {
		url       string
		requestID proto.NetworkRequestID
	}

	ch := make(chan string, 1)
	requests := make(map[proto.NetworkRequestID]string)

	go func() {
		page.EachEvent(
			func(e *proto.NetworkRequestWillBeSent) {
				if strings.Contains(e.Request.URL, urlPattern) {
					requests[e.RequestID] = e.Request.URL
				}
			},
			func(e *proto.NetworkLoadingFinished) bool {
				if _, ok := requests[e.RequestID]; ok {
					body, err := proto.NetworkGetResponseBody{
						RequestID: e.RequestID,
					}.Call(page)
					if err == nil {
						select {
						case ch <- body.Body:
						default:
						}
						return true
					}
				}
				return false
			},
		)()
	}()

	select {
	case body := <-ch:
		return body, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("等待响应超时")
	}
}
