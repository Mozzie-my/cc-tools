package main

import (
	"cc-tool/internal/browser"
	"cc-tool/internal/database"
	"cc-tool/internal/proxy"
	"cc-tool/internal/script"
	"cc-tool/internal/tools"
	"context"
	"fmt"
	"os"
	"path/filepath"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx      context.Context
	proxyMgr *proxy.Manager
	engine   *script.Engine
}

func NewApp() *App {
	a := &App{
		proxyMgr: proxy.NewManager(),
	}
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := database.Init(); err != nil {
		wailsRuntime.LogError(ctx, "Failed to init database: "+err.Error())
	}
	a.engine = script.NewEngine(a.proxyMgr, func(event string, data map[string]interface{}) {
		wailsRuntime.EventsEmit(ctx, event, data)
	})
}

func (a *App) shutdown(ctx context.Context) {
	if a.engine != nil && a.engine.IsRunning() {
		a.engine.Stop()
	}
	database.Close()
}

func (a *App) Greet(name string) string {
	return "Hello " + name + "!"
}

func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"version": "1.0.0",
		"name":    "CC Tool",
	}
}

// ── Window controls ─────────────────────────────────────────

func (a *App) WindowMinimise() {
	wailsRuntime.WindowMinimise(a.ctx)
}

func (a *App) WindowMaximise() {
	if wailsRuntime.WindowIsMaximised(a.ctx) {
		wailsRuntime.WindowUnmaximise(a.ctx)
	} else {
		wailsRuntime.WindowMaximise(a.ctx)
	}
}

func (a *App) WindowClose() {
	wailsRuntime.Quit(a.ctx)
}

func (a *App) WindowToggleAlwaysOnTop() {}

// ── Settings (Phase 2) ──────────────────────────────────────

func (a *App) GetAllSettings() (map[string]string, error) {
	return database.GetAllSettings()
}

func (a *App) SaveSettings(settings map[string]string) error {
	return database.SetMultipleSettings(settings)
}

func (a *App) GetSetting(key string) (string, error) {
	return database.GetSetting(key)
}

func (a *App) SetSetting(key string, value string) error {
	return database.SetSetting(key, value)
}

func (a *App) SelectBrowserPath() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择浏览器可执行文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Executable", Pattern: "*.exe"},
			{DisplayName: "All Files", Pattern: "*.*"},
		},
	})
}

func (a *App) SelectBinDBPath() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择 BIN 数据库文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "SQLite Database", Pattern: "*.db"},
			{DisplayName: "All Files", Pattern: "*.*"},
		},
	})
}

// ── Tools (Phase 3) ─────────────────────────────────────────

func (a *App) GenerateAddresses(count int) []tools.Address {
	return tools.GenerateAddresses(count)
}

func (a *App) LookupBIN(bin string) (*tools.BINInfo, error) {
	dbPath, err := database.GetSetting("bin_db_path")
	if err != nil || dbPath == "" {
		exe, _ := os.Executable()
		dbPath = filepath.Join(filepath.Dir(exe), "bin.db")
		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			return nil, fmt.Errorf("BIN数据库未配置，请在设置中指定路径")
		}
	}
	return tools.LookupBIN(dbPath, bin)
}

type CardGenRequest struct {
	BIN    string `json:"bin"`
	Count  int    `json:"count"`
	Expiry string `json:"expiry"`
	CVV    string `json:"cvv"`
}

func (a *App) GenerateCards(req CardGenRequest) ([]tools.GeneratedCard, error) {
	return tools.GenerateCards(req.BIN, req.Count, req.Expiry, req.CVV)
}

func (a *App) FormatCards(cards []tools.GeneratedCard) []string {
	result := make([]string, len(cards))
	for i, c := range cards {
		result[i] = tools.FormatCardPipe(c)
	}
	return result
}

// ── Temp Mail ────────────────────────────────────────────────

func (a *App) CreateTempMailbox() tools.TempMailbox {
	return tools.CreateTempMailbox()
}

func (a *App) GetTempMailInbox(mailbox string) ([]tools.TempMailMessage, error) {
	return tools.GetTempMailInbox(mailbox)
}

func (a *App) GetTempMailMessage(mailbox, id string) (*tools.TempMailMessage, error) {
	return tools.GetTempMailMessage(mailbox, id)
}

// ── Scripts (Phase 4) ───────────────────────────────────────

func (a *App) CreateScript(s script.Script) (*script.Script, error) {
	if err := script.CreateScript(&s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (a *App) UpdateScript(s script.Script) error {
	return script.UpdateScript(&s)
}

func (a *App) DeleteScript(id int64) error {
	return script.DeleteScript(id)
}

func (a *App) GetScript(id int64) (*script.Script, error) {
	return script.GetScript(id)
}

func (a *App) ListScripts() ([]script.Script, error) {
	return script.ListScripts()
}

func (a *App) StartScript(config script.RunConfig) error {
	s, err := script.GetScript(config.ScriptID)
	if err != nil {
		return fmt.Errorf("脚本不存在: %w", err)
	}
	return a.engine.Run(s, config)
}

func (a *App) StopScript() {
	a.engine.Stop()
}

func (a *App) DebugContinue() {
	a.engine.DebugContinue()
}

func (a *App) GetRunStatus() script.RunStatus {
	return a.engine.GetStatus()
}

func (a *App) GetRunLogs(scriptID int64, page int, pageSize int) (map[string]interface{}, error) {
	if pageSize <= 0 {
		pageSize = 50
	}
	offset := 0
	if page > 1 {
		offset = (page - 1) * pageSize
	}
	logs, total, err := script.GetRunLogs(scriptID, pageSize, offset)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"items": logs,
		"total": total,
	}, nil
}

func (a *App) ClearRunLogs(scriptID int64) error {
	return script.ClearRunLogs(scriptID)
}

// ── Data Management (Phase 5) ───────────────────────────────

// Orders
type DataQuery struct {
	Search   string `json:"search"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

func (a *App) ListOrders(q DataQuery) (*database.PageResult, error) {
	if q.PageSize <= 0 {
		q.PageSize = 50
	}
	offset := 0
	if q.Page > 1 {
		offset = (q.Page - 1) * q.PageSize
	}
	return database.ListOrders(q.Search, q.PageSize, offset)
}

func (a *App) DeleteOrders(ids []int64) error {
	return database.DeleteOrders(ids)
}

func (a *App) ClearOrders() error {
	return database.ClearOrders()
}

func (a *App) ExportOrdersCSV() (string, error) {
	return database.ExportOrdersCSV()
}

// Cards
func (a *App) ListCardsData(q DataQuery) (*database.PageResult, error) {
	if q.PageSize <= 0 {
		q.PageSize = 50
	}
	offset := 0
	if q.Page > 1 {
		offset = (q.Page - 1) * q.PageSize
	}
	return database.ListCards(q.Search, q.PageSize, offset)
}

func (a *App) ImportCards(lines string) (int, error) {
	var cards []database.Card
	for _, line := range splitLines(lines) {
		parts := splitPipe(line)
		if len(parts) < 1 || len(parts[0]) < 13 {
			continue
		}
		c := database.Card{Number: parts[0], Status: "pending"}
		if len(parts) >= 2 {
			c.Expiry = parts[1]
		}
		if len(parts) >= 3 {
			c.CVV = parts[2]
		}
		if len(parts) >= 4 {
			c.Holder = parts[3]
		}
		cards = append(cards, c)
	}
	if len(cards) == 0 {
		return 0, fmt.Errorf("未解析到有效卡料")
	}
	return len(cards), database.InsertCards(cards)
}

func (a *App) DeleteCardsData(ids []int64) error {
	return database.DeleteCards(ids)
}

func (a *App) ClearCardsData() error {
	return database.ClearCards()
}

func (a *App) ExportCardsCSV() (string, error) {
	return database.ExportCardsCSV()
}

// Errors
func (a *App) ListErrorsData(q DataQuery) (*database.PageResult, error) {
	if q.PageSize <= 0 {
		q.PageSize = 50
	}
	offset := 0
	if q.Page > 1 {
		offset = (q.Page - 1) * q.PageSize
	}
	return database.ListErrors(q.Search, q.PageSize, offset)
}

func (a *App) ClearErrorsData() error {
	return database.ClearErrors()
}

// Run logs (as "script data" tab)
func (a *App) ListScriptData(q DataQuery) (map[string]interface{}, error) {
	if q.PageSize <= 0 {
		q.PageSize = 50
	}
	offset := 0
	if q.Page > 1 {
		offset = (q.Page - 1) * q.PageSize
	}
	// scriptID 0 means all
	logs, total, err := script.GetRunLogs(0, q.PageSize, offset)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"items": logs,
		"total": total,
	}, nil
}

// ── Code Library (代码库) ───────────────────────────────────

func (a *App) ListSnippets(category string, search string) ([]database.Snippet, error) {
	return database.ListSnippets(category, search)
}

func (a *App) CreateSnippet(s database.Snippet) (*database.Snippet, error) {
	if err := database.CreateSnippet(&s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (a *App) UpdateSnippet(s database.Snippet) error {
	return database.UpdateSnippet(&s)
}

func (a *App) DeleteSnippet(id int64) error {
	return database.DeleteSnippet(id)
}

func (a *App) GetSnippetCategories() ([]string, error) {
	return database.GetSnippetCategories()
}

// ── BitBrowser ──────────────────────────────────────────────

func (a *App) BitCleanAllProfiles() (map[string]interface{}, error) {
	count, err := browser.BitCleanAllProfiles()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"deleted": count,
		"message": fmt.Sprintf("已清理 %d 个cc-tool窗口", count),
	}, nil
}

// ── Helpers ─────────────────────────────────────────────────

func splitLines(s string) []string {
	var lines []string
	for _, line := range splitBy(s, '\n') {
		line = trimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func splitPipe(s string) []string {
	return splitBy(s, '|')
}

func splitBy(s string, sep byte) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == sep {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r' || s[start] == '\n') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r' || s[end-1] == '\n') {
		end--
	}
	return s[start:end]
}
