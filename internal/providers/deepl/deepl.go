package deepl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	maxTexts = 50
	// Below the API's 128 KiB request limit, leaving room for the other fields.
	maxTextBytes  = 120 * 1024
	maxAttempts   = 3
	maxRetryAfter = 10 * time.Second
	// The API's "quota exceeded" status.
	statusQuotaExceeded = 456
)

type Provider struct {
	apiKey string
	apiURL string
	client *http.Client
	sleep  func(time.Duration)
}

type translateRequest struct {
	Text               []string `json:"text"`
	SourceLang         string   `json:"source_lang,omitempty"`
	TargetLang         string   `json:"target_lang"`
	TagHandling        string   `json:"tag_handling"`
	TagHandlingVersion string   `json:"tag_handling_version"`
	IgnoreTags         []string `json:"ignore_tags"`
	SplitSentences     string   `json:"split_sentences"`
}

type translateResponse struct {
	Translations []struct {
		Text string `json:"text"`
	} `json:"translations"`
}

func New() (*Provider, error) {
	apiKey := os.Getenv("DEEPL_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("DEEPL_API_KEY not set")
	}

	apiURL := os.Getenv("DEEPL_API_URL")
	if apiURL == "" {
		apiURL = "https://api.deepl.com/v2/translate"
		if strings.HasSuffix(apiKey, ":fx") {
			apiURL = "https://api-free.deepl.com/v2/translate"
		}
	}

	return &Provider{
		apiKey: apiKey,
		apiURL: apiURL,
		client: &http.Client{Timeout: 60 * time.Second},
		sleep:  time.Sleep,
	}, nil
}

func (p *Provider) TranslateBatch(texts []string, sourceLang string, targetLang string) ([]string, error) {
	translated := make([]string, 0, len(texts))
	start, size := 0, 0
	for i, text := range texts {
		encoded, err := json.Marshal(text)
		if err != nil {
			return nil, fmt.Errorf("marshal text: %w", err)
		}
		n := len(encoded) + 1
		if i > start && (i-start == maxTexts || size+n > maxTextBytes) {
			chunk, err := p.translateChunk(texts[start:i], sourceLang, targetLang)
			if err != nil {
				return nil, err
			}
			translated = append(translated, chunk...)
			start, size = i, 0
		}
		size += n
	}

	if start < len(texts) {
		chunk, err := p.translateChunk(texts[start:], sourceLang, targetLang)
		if err != nil {
			return nil, err
		}
		translated = append(translated, chunk...)
	}

	return translated, nil
}

func (p *Provider) translateChunk(texts []string, sourceLang string, targetLang string) ([]string, error) {
	data, err := json.Marshal(translateRequest{
		Text:               texts,
		SourceLang:         deeplSourceLangCode(sourceLang),
		TargetLang:         deeplTargetLangCode(targetLang),
		TagHandling:        "xml",
		TagHandlingVersion: "v2",
		IgnoreTags:         []string{"span"},
		SplitSentences:     "nonewlines",
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	body, err := p.post(data)
	if err != nil {
		return nil, err
	}

	var result translateResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if len(result.Translations) != len(texts) {
		return nil, fmt.Errorf("deepl returned %d translations for %d texts", len(result.Translations), len(texts))
	}

	translated := make([]string, len(texts))
	for i, t := range result.Translations {
		translated[i] = t.Text
	}
	return translated, nil
}

func (p *Provider) post(data []byte) ([]byte, error) {
	for attempt := 1; ; attempt++ {
		req, err := http.NewRequest(http.MethodPost, p.apiURL, bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "DeepL-Auth-Key "+p.apiKey)

		resp, err := p.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("request: %w", err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()

		switch {
		case resp.StatusCode == http.StatusOK:
			if err != nil {
				return nil, fmt.Errorf("read response: %w", err)
			}
			return body, nil
		case resp.StatusCode == statusQuotaExceeded:
			return nil, fmt.Errorf("deepl quota exceeded")
		case (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) && attempt < maxAttempts:
			p.sleep(retryDelay(resp.Header.Get("Retry-After"), attempt))
		default:
			msg := strings.ReplaceAll(string(body), p.apiKey, "[redacted]")
			return nil, fmt.Errorf("deepl API error %d: %s", resp.StatusCode, msg)
		}
	}
}

func retryDelay(retryAfter string, attempt int) time.Duration {
	if seconds, err := strconv.Atoi(retryAfter); err == nil && seconds >= 0 && seconds <= int(maxRetryAfter/time.Second) {
		return time.Duration(seconds) * time.Second
	}
	return time.Duration(attempt) * time.Second
}

// Source languages take no regional or script variant.
func deeplSourceLangCode(lang string) string {
	base, _, _ := strings.Cut(strings.ToUpper(lang), "-")
	return base
}

func deeplTargetLangCode(lang string) string {
	lang = strings.ToUpper(lang)
	switch lang {
	case "EN":
		return "EN-US"
	case "ZH-TW", "ZH-HANT":
		return "ZH-HANT"
	case "ZH-CN", "ZH":
		return "ZH-HANS"
	case "PT":
		return "PT-PT"
	default:
		return lang
	}
}
