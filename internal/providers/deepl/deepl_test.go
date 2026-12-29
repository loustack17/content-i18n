package deepl

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func newTestProvider(t *testing.T, handler http.HandlerFunc) (*Provider, *[]time.Duration) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("DEEPL_API_KEY", "secret-key")
	t.Setenv("DEEPL_API_URL", server.URL)

	p, err := New()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var delays []time.Duration
	p.sleep = func(d time.Duration) { delays = append(delays, d) }
	return p, &delays
}

func echo(t *testing.T, w http.ResponseWriter, texts []string) {
	t.Helper()
	translations := []map[string]string{}
	for _, text := range texts {
		translations = append(translations, map[string]string{"text": "T:" + text, "detected_source_language": "EN"})
	}
	if err := json.NewEncoder(w).Encode(map[string]any{"translations": translations}); err != nil {
		t.Error(err)
	}
}

func TestNewMissingAPIKey(t *testing.T) {
	t.Setenv("DEEPL_API_KEY", "")
	if _, err := New(); err == nil {
		t.Fatal("expected error when DEEPL_API_KEY not set")
	}
}

func TestNewURL(t *testing.T) {
	tests := []struct {
		key, override, want string
	}{
		{"key:fx", "", "https://api-free.deepl.com/v2/translate"},
		{"key", "", "https://api.deepl.com/v2/translate"},
		{"key:fx", "http://example.test/translate", "http://example.test/translate"},
	}
	for _, tt := range tests {
		t.Setenv("DEEPL_API_KEY", tt.key)
		t.Setenv("DEEPL_API_URL", tt.override)
		p, err := New()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.apiURL != tt.want {
			t.Errorf("key %q override %q: url = %q, want %q", tt.key, tt.override, p.apiURL, tt.want)
		}
		if p.client.Timeout == 0 {
			t.Error("expected client timeout")
		}
	}
}

func TestTranslateBatchRequest(t *testing.T) {
	p, _ := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "DeepL-Auth-Key secret-key" {
			t.Errorf("authorization = %q", got)
		}
		var got map[string]any
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		want := map[string]any{
			"text":                 []any{`<b id="1">hi</b>`},
			"source_lang":          "EN",
			"target_lang":          "ZH-HANT",
			"tag_handling":         "xml",
			"tag_handling_version": "v2",
			"ignore_tags":          []any{"span"},
			"split_sentences":      "nonewlines",
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("request = %v, want %v", got, want)
		}
		echo(t, w, []string{"x"})
	})

	got, err := p.TranslateBatch([]string{`<b id="1">hi</b>`}, "en-US", "zh-TW")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"T:x"}) {
		t.Fatalf("got %v", got)
	}
}

func TestTranslateBatchChunking(t *testing.T) {
	short := make([]string, 120)
	for i := range short {
		short[i] = fmt.Sprintf("text %d", i)
	}
	// "<" is six bytes once marshalled, so size must be measured after encoding.
	long := []string{strings.Repeat("<", 10000), strings.Repeat("<", 10000), strings.Repeat("<", 10000), "end"}

	tests := []struct {
		name  string
		texts []string
		want  []int
	}{
		{"count", short, []int{50, 50, 20}},
		{"size", long, []int{2, 2}},
		{"oversized text goes alone", []string{"a", strings.Repeat("a", maxTextBytes), "b"}, []int{1, 1, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sizes []int
			p, _ := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				var req translateRequest
				if err := json.Unmarshal(body, &req); err != nil {
					t.Error(err)
				}
				if len(req.Text) > 1 && len(body) > 128*1024 {
					t.Errorf("body is %d bytes", len(body))
				}
				sizes = append(sizes, len(req.Text))
				echo(t, w, req.Text)
			})

			got, err := p.TranslateBatch(tt.texts, "en", "ja")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(sizes, tt.want) {
				t.Errorf("chunks = %v, want %v", sizes, tt.want)
			}
			if len(got) != len(tt.texts) {
				t.Fatalf("got %d results, want %d", len(got), len(tt.texts))
			}
			for i, text := range tt.texts {
				if got[i] != "T:"+text {
					t.Fatalf("result %d out of order", i)
				}
			}
		})
	}
}

func TestTranslateBatchEmpty(t *testing.T) {
	p, _ := newTestProvider(t, func(http.ResponseWriter, *http.Request) {
		t.Error("unexpected request")
	})
	got, err := p.TranslateBatch(nil, "en", "zh-TW")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestTranslateBatchStatus(t *testing.T) {
	tests := []struct {
		name       string
		statuses   []int
		retryAfter string
		wantCalls  int
		wantDelays []time.Duration
		wantErr    string
	}{
		{"429 then ok", []int{429, 200}, "3", 2, []time.Duration{3 * time.Second}, ""},
		{"5xx then ok", []int{500, 503, 200}, "", 3, []time.Duration{time.Second, 2 * time.Second}, ""},
		{"large retry-after ignored", []int{429, 200}, "3600", 2, []time.Duration{time.Second}, ""},
		{"gives up", []int{503, 503, 503, 200}, "", 3, []time.Duration{time.Second, 2 * time.Second}, "503"},
		{"quota", []int{456}, "", 1, nil, "deepl quota exceeded"},
		{"client error", []int{403}, "", 1, nil, "deepl API error 403"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			p, delays := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
				status := tt.statuses[calls]
				calls++
				var req translateRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
				}
				if status == http.StatusOK {
					echo(t, w, req.Text)
					return
				}
				w.Header().Set("Retry-After", tt.retryAfter)
				w.WriteHeader(status)
				fmt.Fprint(w, "failed for secret-key")
			})

			_, err := p.TranslateBatch([]string{"a"}, "en", "ja")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				if strings.Contains(err.Error(), "secret-key") {
					t.Fatalf("error leaks API key: %v", err)
				}
			}
			if calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", calls, tt.wantCalls)
			}
			if !reflect.DeepEqual(*delays, tt.wantDelays) {
				t.Errorf("delays = %v, want %v", *delays, tt.wantDelays)
			}
		})
	}
}

func TestTranslateBatchCountMismatch(t *testing.T) {
	p, _ := newTestProvider(t, func(w http.ResponseWriter, _ *http.Request) {
		echo(t, w, []string{"only one"})
	})
	if _, err := p.TranslateBatch([]string{"a", "b"}, "en", "ja"); err == nil {
		t.Fatal("expected count mismatch error")
	}
}

func TestDeeplLangCodes(t *testing.T) {
	tests := []struct {
		input, source, target string
	}{
		{"en", "EN", "EN-US"},
		{"en-US", "EN", "EN-US"},
		{"en-GB", "EN", "EN-GB"},
		{"zh-TW", "ZH", "ZH-HANT"},
		{"zh-Hant", "ZH", "ZH-HANT"},
		{"zh-CN", "ZH", "ZH-HANS"},
		{"zh", "ZH", "ZH-HANS"},
		{"pt", "PT", "PT-PT"},
		{"pt-BR", "PT", "PT-BR"},
		{"ja", "JA", "JA"},
		{"", "", ""},
	}
	for _, tt := range tests {
		if got := deeplSourceLangCode(tt.input); got != tt.source {
			t.Errorf("deeplSourceLangCode(%q) = %q, want %q", tt.input, got, tt.source)
		}
		if got := deeplTargetLangCode(tt.input); got != tt.target {
			t.Errorf("deeplTargetLangCode(%q) = %q, want %q", tt.input, got, tt.target)
		}
	}
}
