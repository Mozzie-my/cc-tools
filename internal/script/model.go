package script

import "time"

type Script struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	SiteURL   string     `json:"siteUrl"`
	Steps     []Step     `json:"steps"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

type Step struct {
	Action   string `json:"action"`   // navigate, click, fill, wait, captcha, eval, check, screenshot
	Selector string `json:"selector"` // CSS selector (for click/fill/wait/check/getText)
	Value    string `json:"value"`    // URL for navigate, text for fill, JS for eval, wait ms, etc.
}

type RunConfig struct {
	ScriptID    int64  `json:"scriptId"`
	Concurrency int    `json:"concurrency"`
	IntervalMs  int    `json:"intervalMs"`
	TimeoutSec  int    `json:"timeoutSec"`
	Cards       string `json:"cards"` // card data, one per line: number|expiry|cvv
	UseProxy    bool   `json:"useProxy"`
	DebugMode   bool   `json:"debugMode"`
}

type RunStatus struct {
	Running   bool   `json:"running"`
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
	Success   int    `json:"success"`
	Failed    int    `json:"failed"`
	Current   string `json:"current"`
}

type RunLog struct {
	ID        int64     `json:"id"`
	ScriptID  int64     `json:"scriptId"`
	Card      string    `json:"card"`
	Status    string    `json:"status"` // success, failed, error
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}
