package captcha

import (
	"cc-tool/internal/database"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Solver interface {
	Solve(siteKey, pageURL, captchaType, pageAction string) (string, error)
}

// NewSolver creates a captcha solver from database settings.
func NewSolver() (Solver, error) {
	platform, _ := database.GetSetting("captcha_platform")
	apiKey, _ := database.GetSetting("captcha_api_key")
	if apiKey == "" {
		return nil, fmt.Errorf("验证码API Key未配置")
	}

	switch platform {
	case "CapSolver":
		return &capSolver{apiKey: apiKey}, nil
	case "YesCaptcha":
		return &yesCaptcha{apiKey: apiKey}, nil
	case "OhMyCaptcha":
		return &ohMyCaptcha{apiKey: apiKey}, nil
	default: // 2Captcha
		return &twoCaptcha{apiKey: apiKey}, nil
	}
}

// ── 2Captcha ────────────────────────────────────────────────

type twoCaptcha struct {
	apiKey string
}

func (t *twoCaptcha) Solve(siteKey, pageURL, captchaType, pageAction string) (string, error) {
	method := "userrecaptcha"
	if strings.Contains(strings.ToLower(captchaType), "hcaptcha") {
		method = "hcaptcha"
	}

	// Submit task
	params := url.Values{
		"key":       {t.apiKey},
		"method":    {method},
		"googlekey": {siteKey},
		"pageurl":   {pageURL},
		"json":      {"1"},
	}

	ct := strings.ToLower(captchaType)
	// reCAPTCHA v3 specific params
	if strings.Contains(ct, "v3") {
		params.Set("version", "v3")
		params.Set("min_score", "0.9")
		action := pageAction
		if action == "" {
			action = "verify"
		}
		params.Set("action", action)
	}
	// reCAPTCHA Enterprise
	if strings.Contains(ct, "enterprise") {
		params.Set("enterprise", "1")
	}

	resp, err := http.PostForm("http://2captcha.com/in.php", params)
	if err != nil {
		return "", fmt.Errorf("2captcha submit error: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Status  int    `json:"status"`
		Request string `json:"request"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("2captcha response parse error: %s", string(body))
	}
	if result.Status != 1 {
		return "", fmt.Errorf("2captcha submit failed: %s", result.Request)
	}

	taskID := result.Request

	// Poll for result
	for i := 0; i < 60; i++ {
		time.Sleep(5 * time.Second)

		pollResp, err := http.Get(fmt.Sprintf(
			"http://2captcha.com/res.php?key=%s&action=get&id=%s&json=1",
			t.apiKey, taskID,
		))
		if err != nil {
			continue
		}
		pollBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		var pollResult struct {
			Status  int    `json:"status"`
			Request string `json:"request"`
		}
		if err := json.Unmarshal(pollBody, &pollResult); err != nil {
			continue
		}
		if pollResult.Status == 1 {
			return pollResult.Request, nil
		}
		if pollResult.Request != "CAPCHA_NOT_READY" {
			return "", fmt.Errorf("2captcha error: %s", pollResult.Request)
		}
	}
	return "", fmt.Errorf("2captcha timeout after 5 minutes")
}

// ── CapSolver ───────────────────────────────────────────────

type capSolver struct {
	apiKey string
}

func (c *capSolver) Solve(siteKey, pageURL, captchaType, pageAction string) (string, error) {
	ct := strings.ToLower(captchaType)
	taskType := "ReCaptchaV2TaskProxyLess"
	if strings.Contains(ct, "hcaptcha") {
		taskType = "HCaptchaTaskProxyLess"
	} else if strings.Contains(ct, "enterprise") {
		taskType = "ReCaptchaV2EnterpriseTaskProxyLess"
		if strings.Contains(ct, "v3") {
			taskType = "ReCaptchaV3EnterpriseTaskProxyLess"
		}
	} else if strings.Contains(ct, "v3") {
		taskType = "ReCaptchaV3TaskProxyLess"
	}

	task := map[string]interface{}{
		"type":       taskType,
		"websiteKey": siteKey,
		"websiteURL": pageURL,
	}
	if strings.Contains(ct, "v3") {
		action := pageAction
		if action == "" {
			action = "verify"
		}
		task["pageAction"] = action
		task["minScore"] = 0.9
	}
	if strings.Contains(ct, "enterprise") {
		task["isEnterprise"] = true
	}

	reqBody := map[string]interface{}{
		"clientKey": c.apiKey,
		"task":      task,
	}

	jsonData, _ := json.Marshal(reqBody)
	resp, err := http.Post("https://api.capsolver.com/createTask", "application/json",
		strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("capsolver submit error: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		ErrorID int    `json:"errorId"`
		TaskID  string `json:"taskId"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("capsolver response parse error: %s", string(body))
	}
	if result.ErrorID != 0 {
		return "", fmt.Errorf("capsolver error: %s", string(body))
	}

	// Poll
	for i := 0; i < 60; i++ {
		time.Sleep(3 * time.Second)

		pollBody := map[string]interface{}{
			"clientKey": c.apiKey,
			"taskId":    result.TaskID,
		}
		pollJSON, _ := json.Marshal(pollBody)
		pollResp, err := http.Post("https://api.capsolver.com/getTaskResult", "application/json",
			strings.NewReader(string(pollJSON)))
		if err != nil {
			continue
		}
		respBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		var pollResult struct {
			Status   string `json:"status"`
			Solution struct {
				Token string `json:"gRecaptchaResponse"`
			} `json:"solution"`
		}
		if err := json.Unmarshal(respBody, &pollResult); err != nil {
			continue
		}
		if pollResult.Status == "ready" {
			return pollResult.Solution.Token, nil
		}
	}
	return "", fmt.Errorf("capsolver timeout after 3 minutes")
}

// ── YesCaptcha ──────────────────────────────────────────────

type yesCaptcha struct {
	apiKey string
}

func (y *yesCaptcha) Solve(siteKey, pageURL, captchaType, pageAction string) (string, error) {
	ct := strings.ToLower(captchaType)
	taskType := "NoCaptchaTaskProxyless"
	if strings.Contains(ct, "hcaptcha") {
		taskType = "HCaptchaTaskProxyless"
	} else if strings.Contains(ct, "v3") {
		taskType = "RecaptchaV3TaskProxyless"
	} else if strings.Contains(ct, "enterprise") {
		taskType = "RecaptchaV2EnterpriseTaskProxyless"
	}

	task := map[string]interface{}{
		"type":       taskType,
		"websiteKey": siteKey,
		"websiteURL": pageURL,
	}
	if strings.Contains(ct, "v3") {
		action := pageAction
		if action == "" {
			action = "verify"
		}
		task["pageAction"] = action
	}

	reqBody := map[string]interface{}{
		"clientKey": y.apiKey,
		"task":      task,
	}

	jsonData, _ := json.Marshal(reqBody)
	fmt.Printf("[YesCaptcha] createTask请求: %s\n", string(jsonData))

	resp, err := http.Post("https://api.yescaptcha.com/createTask", "application/json",
		strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("yescaptcha submit error: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("[YesCaptcha] createTask返回: %s\n", string(body))

	var result struct {
		ErrorID          int    `json:"errorId"`
		ErrorCode        string `json:"errorCode"`
		ErrorDescription string `json:"errorDescription"`
		TaskID           string `json:"taskId"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("yescaptcha response parse error: %s", string(body))
	}
	if result.ErrorID != 0 {
		return "", fmt.Errorf("yescaptcha error: %s - %s", result.ErrorCode, result.ErrorDescription)
	}

	fmt.Printf("[YesCaptcha] 任务已创建, taskId: %s, 开始轮询...\n", result.TaskID)

	// Poll for result
	for i := 0; i < 60; i++ {
		time.Sleep(3 * time.Second)

		pollBody := map[string]interface{}{
			"clientKey": y.apiKey,
			"taskId":    result.TaskID,
		}
		pollJSON, _ := json.Marshal(pollBody)
		pollResp, err := http.Post("https://api.yescaptcha.com/getTaskResult", "application/json",
			strings.NewReader(string(pollJSON)))
		if err != nil {
			fmt.Printf("[YesCaptcha] 轮询请求失败: %v\n", err)
			continue
		}
		respBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		var pollResult struct {
			ErrorID  int    `json:"errorId"`
			Status   string `json:"status"`
			Solution struct {
				Token string `json:"gRecaptchaResponse"`
			} `json:"solution"`
		}
		if err := json.Unmarshal(respBody, &pollResult); err != nil {
			fmt.Printf("[YesCaptcha] 轮询解析失败: %s\n", string(respBody))
			continue
		}
		if pollResult.Status == "ready" {
			tokenPreview := pollResult.Solution.Token
			if len(tokenPreview) > 60 {
				tokenPreview = tokenPreview[:60] + "..."
			}
			fmt.Printf("[YesCaptcha] 打码成功! token: %s\n", tokenPreview)
			return pollResult.Solution.Token, nil
		}
		if pollResult.ErrorID != 0 {
			fmt.Printf("[YesCaptcha] 打码失败: %s\n", string(respBody))
			return "", fmt.Errorf("yescaptcha poll error: %s", string(respBody))
		}
	}
	return "", fmt.Errorf("yescaptcha timeout after 3 minutes")
}

// ── OhMyCaptcha (本地打码平台, YesCaptcha兼容API) ──────────

type ohMyCaptcha struct {
	apiKey string
}

func (o *ohMyCaptcha) Solve(siteKey, pageURL, captchaType, pageAction string) (string, error) {
	ct := strings.ToLower(captchaType)
	taskType := "NoCaptchaTaskProxyless"
	if strings.Contains(ct, "hcaptcha") {
		taskType = "HCaptchaTaskProxyless"
	} else if strings.Contains(ct, "turnstile") {
		taskType = "TurnstileTaskProxyless"
	} else if strings.Contains(ct, "enterprise") {
		if strings.Contains(ct, "v3") {
			taskType = "RecaptchaV3EnterpriseTask"
		} else {
			taskType = "RecaptchaV2EnterpriseTaskProxyless"
		}
	} else if strings.Contains(ct, "v3") {
		taskType = "RecaptchaV3TaskProxyless"
	}

	task := map[string]interface{}{
		"type":       taskType,
		"websiteKey": siteKey,
		"websiteURL": pageURL,
	}
	if strings.Contains(ct, "v3") {
		action := pageAction
		if action == "" {
			action = "verify"
		}
		task["pageAction"] = action
	}

	reqBody := map[string]interface{}{
		"clientKey": o.apiKey,
		"task":      task,
	}

	jsonData, _ := json.Marshal(reqBody)
	fmt.Printf("[OhMyCaptcha] createTask请求: %s\n", string(jsonData))

	resp, err := http.Post("http://localhost:8000/createTask", "application/json",
		strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("OhMyCaptcha请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("[OhMyCaptcha] createTask返回: %s\n", string(body))

	var result struct {
		ErrorID          int    `json:"errorId"`
		ErrorCode        string `json:"errorCode"`
		ErrorDescription string `json:"errorDescription"`
		TaskID           string `json:"taskId"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("OhMyCaptcha解析失败: %s", string(body))
	}
	if result.ErrorID != 0 {
		return "", fmt.Errorf("OhMyCaptcha错误: %s - %s", result.ErrorCode, result.ErrorDescription)
	}

	fmt.Printf("[OhMyCaptcha] 任务已创建, taskId: %s, 开始轮询...\n", result.TaskID)

	// Poll for result
	for i := 0; i < 120; i++ {
		time.Sleep(2 * time.Second)

		pollBody := map[string]interface{}{
			"clientKey": o.apiKey,
			"taskId":    result.TaskID,
		}
		pollJSON, _ := json.Marshal(pollBody)
		pollResp, err := http.Post("http://localhost:8000/getTaskResult", "application/json",
			strings.NewReader(string(pollJSON)))
		if err != nil {
			fmt.Printf("[OhMyCaptcha] 轮询请求失败: %v\n", err)
			continue
		}
		respBody, _ := io.ReadAll(pollResp.Body)
		pollResp.Body.Close()

		var pollResult struct {
			ErrorID  int    `json:"errorId"`
			Status   string `json:"status"`
			Solution struct {
				Token string `json:"gRecaptchaResponse"`
				Text  string `json:"text"`
			} `json:"solution"`
			ErrorCode        string `json:"errorCode"`
			ErrorDescription string `json:"errorDescription"`
		}
		if err := json.Unmarshal(respBody, &pollResult); err != nil {
			fmt.Printf("[OhMyCaptcha] 轮询解析失败: %s\n", string(respBody))
			continue
		}
		if pollResult.Status == "ready" {
			token := pollResult.Solution.Token
			if token == "" {
				token = pollResult.Solution.Text
			}
			tokenPreview := token
			if len(tokenPreview) > 60 {
				tokenPreview = tokenPreview[:60] + "..."
			}
			fmt.Printf("[OhMyCaptcha] 打码成功! token: %s\n", tokenPreview)
			return token, nil
		}
		if pollResult.ErrorID != 0 {
			fmt.Printf("[OhMyCaptcha] 打码失败: %s\n", string(respBody))
			return "", fmt.Errorf("OhMyCaptcha失败: %s - %s", pollResult.ErrorCode, pollResult.ErrorDescription)
		}
	}
	return "", fmt.Errorf("OhMyCaptcha超时(4分钟)")
}
