package stormwatch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Telegram sends alerts to a chat through a bot.
type Telegram struct {
	Token string
	Chat  string
	Base  string // https://api.telegram.org; tests use a local server
	HTTP  *http.Client
}

// Send posts one message.
func (tg *Telegram) Send(ctx context.Context, text string) error {
	base := tg.Base
	if base == "" {
		base = "https://api.telegram.org"
	}
	form := url.Values{"chat_id": {tg.Chat}, "text": {text}, "disable_web_page_preview": {"true"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/bot"+tg.Token+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	hc := tg.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		// the URL holds the token: never put it in a log line
		return fmt.Errorf("telegram: request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("telegram: HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}
