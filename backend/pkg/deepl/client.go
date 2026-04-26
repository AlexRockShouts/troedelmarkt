package deepl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

var SupportedLanguages = []string{"en", "de", "fr", "it"}

type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

type Translator interface {
	Translate(ctx context.Context, text, targetLang string) (string, error)
	TranslateToAll(ctx context.Context, text, sourceLang string) (map[string]string, error)
}

type translateResponse struct {
	Translations []struct {
		DetectedSourceLanguage string `json:"detected_source_language"`
		Text                   string `json:"text"`
	} `json:"translations"`
}

func New(apiKey, baseURL string) *Client {
	return &Client{apiKey: apiKey, baseURL: baseURL, http: &http.Client{}}
}

func (c *Client) Translate(ctx context.Context, text, targetLang string) (string, error) {
	data := url.Values{}
	data.Set("auth_key", c.apiKey)
	data.Set("text", text)
	data.Set("target_lang", strings.ToUpper(targetLang))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/translate", strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("deepl api %d", resp.StatusCode)
	}

	var result translateResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode: %w", err)
	}
	if len(result.Translations) == 0 {
		return "", fmt.Errorf("no translations returned")
	}
	return result.Translations[0].Text, nil
}

// TranslateToAll translates text into all supported languages except the source.
func (c *Client) TranslateToAll(ctx context.Context, text, sourceLang string) (map[string]string, error) {
	results := make(map[string]string, len(SupportedLanguages))
	results[strings.ToLower(sourceLang)] = text

	for _, lang := range SupportedLanguages {
		if strings.EqualFold(lang, sourceLang) {
			continue
		}
		translated, err := c.Translate(ctx, text, lang)
		if err != nil {
			return nil, fmt.Errorf("translate to %s: %w", lang, err)
		}
		results[lang] = translated
	}
	return results, nil
}
