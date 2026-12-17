package helper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Eskiz notify.eskiz.uz SMS shlyuzi. Token 30 kun yashaydi: xotirada saqlanadi,
// 401 kelsa bir marta qayta login qilinadi.
type Eskiz struct {
	Email    string
	Password string
	From     string
	BaseURL  string

	mu    sync.Mutex
	token string
}

var eskizHTTP = &http.Client{Timeout: 15 * time.Second}

func (e *Eskiz) base() string {
	if e.BaseURL != "" {
		return strings.TrimRight(e.BaseURL, "/")
	}
	return "https://notify.eskiz.uz"
}

func eskizForm(fields map[string]string) (*bytes.Buffer, string) {
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	_ = w.Close()
	return body, w.FormDataContentType()
}

func (e *Eskiz) login(ctx context.Context) (string, error) {
	body, ct := eskizForm(map[string]string{"email": e.Email, "password": e.Password})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.base()+"/api/auth/login", body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", ct)
	resp, err := eskizHTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("eskiz login: %w", err)
	}
	defer resp.Body.Close()
	var out struct {
		Message string `json:"message"`
		Data    struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != http.StatusOK || out.Data.Token == "" {
		return "", fmt.Errorf("eskiz login failed: status %d: %s", resp.StatusCode, out.Message)
	}
	return out.Data.Token, nil
}

func (e *Eskiz) getToken(ctx context.Context, refresh bool) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.token != "" && !refresh {
		return e.token, nil
	}
	t, err := e.login(ctx)
	if err != nil {
		return "", err
	}
	e.token = t
	return t, nil
}

// Send phone: +998XXXXXXXXX yoki 998XXXXXXXXX.
func (e *Eskiz) Send(ctx context.Context, phone, message string) error {
	if e.Email == "" || e.Password == "" {
		return errors.New("eskiz is not configured")
	}
	phone = strings.TrimPrefix(phone, "+")
	for attempt := 0; attempt < 2; attempt++ {
		token, err := e.getToken(ctx, attempt > 0)
		if err != nil {
			return err
		}
		fields := map[string]string{"mobile_phone": phone, "message": message}
		if e.From != "" {
			fields["from"] = e.From
		}
		body, ct := eskizForm(fields)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.base()+"/api/message/sms/send", body)
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", ct)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := eskizHTTP.Do(req)
		if err != nil {
			return fmt.Errorf("eskiz send: %w", err)
		}
		var out struct {
			Message string `json:"message"`
			Status  string `json:"status"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized && attempt == 0 {
			continue
		}
		if resp.StatusCode >= 300 {
			return fmt.Errorf("eskiz send failed: status %d: %s", resp.StatusCode, out.Message)
		}
		return nil
	}
	return errors.New("eskiz send failed: unauthorized")
}
