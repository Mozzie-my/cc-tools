package tools

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

type TempMailbox struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type TempMailMessage struct {
	ID      string `json:"id"`
	From    string `json:"from"`
	Subject string `json:"subject"`
	Date    string `json:"date"`
	Body    string `json:"body"`
}

// CreateTempMailbox generates a random maildrop.cc mailbox name
func CreateTempMailbox() TempMailbox {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	chars := "abcdefghijklmnopqrstuvwxyz0123456789"
	name := make([]byte, 10)
	for i := range name {
		name[i] = chars[r.Intn(len(chars))]
	}
	n := string(name)
	return TempMailbox{
		Name:    n,
		Address: n + "@maildrop.cc",
	}
}

// GetTempMailInbox fetches inbox messages for a maildrop.cc mailbox
func GetTempMailInbox(mailbox string) ([]TempMailMessage, error) {
	query := fmt.Sprintf(`{"query":"{ inbox(mailbox: \"%s\") { id headerfrom subject date } }"}`, mailbox)

	req, err := http.NewRequest("POST", "https://api.maildrop.cc/graphql", strings.NewReader(query))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data struct {
			Inbox []struct {
				ID         string `json:"id"`
				HeaderFrom string `json:"headerfrom"`
				Subject    string `json:"subject"`
				Date       string `json:"date"`
			} `json:"inbox"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("API错误: %s", result.Errors[0].Message)
	}

	var msgs []TempMailMessage
	for _, m := range result.Data.Inbox {
		msgs = append(msgs, TempMailMessage{
			ID:      m.ID,
			From:    m.HeaderFrom,
			Subject: m.Subject,
			Date:    m.Date,
		})
	}
	return msgs, nil
}

// GetTempMailMessage fetches a specific message content
func GetTempMailMessage(mailbox, id string) (*TempMailMessage, error) {
	query := fmt.Sprintf(`{"query":"{ message(mailbox: \"%s\", id: \"%s\") { id headerfrom subject date html } }"}`, mailbox, id)

	req, err := http.NewRequest("POST", "https://api.maildrop.cc/graphql", strings.NewReader(query))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data struct {
			Message struct {
				ID         string `json:"id"`
				HeaderFrom string `json:"headerfrom"`
				Subject    string `json:"subject"`
				Date       string `json:"date"`
				HTML       string `json:"html"`
			} `json:"message"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("API错误: %s", result.Errors[0].Message)
	}

	m := result.Data.Message
	return &TempMailMessage{
		ID:      m.ID,
		From:    m.HeaderFrom,
		Subject: m.Subject,
		Date:    m.Date,
		Body:    m.HTML,
	}, nil
}
