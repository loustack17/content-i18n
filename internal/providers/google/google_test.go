package google

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	translatepb "cloud.google.com/go/translate/apiv3/translatepb"
)

func fakeProvider(t *testing.T, requests *[]*translatepb.TranslateTextRequest) *Provider {
	t.Helper()
	return &Provider{
		project:  "proj",
		location: "global",
		translateText: func(ctx context.Context, req *translatepb.TranslateTextRequest) (*translatepb.TranslateTextResponse, error) {
			if _, ok := ctx.Deadline(); !ok {
				t.Error("expected request deadline")
			}
			*requests = append(*requests, req)
			resp := &translatepb.TranslateTextResponse{}
			for _, text := range req.Contents {
				resp.Translations = append(resp.Translations, &translatepb.Translation{TranslatedText: "T:" + text})
			}
			return resp, nil
		},
	}
}

func TestNewMissingCredentials(t *testing.T) {
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "")
	if _, err := New(); err == nil {
		t.Fatal("expected error when GOOGLE_APPLICATION_CREDENTIALS not set")
	}
}

func TestNewMissingProject(t *testing.T) {
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "/fake/path.json")
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	if _, err := New(); err == nil {
		t.Fatal("expected error when GOOGLE_CLOUD_PROJECT not set")
	}
}

func TestTranslateBatchRequest(t *testing.T) {
	var requests []*translatepb.TranslateTextRequest
	p := fakeProvider(t, &requests)
	text := `<span translate="no" id="1">x</span>`

	got, err := p.TranslateBatch([]string{text}, "zh-Hant", "en")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"T:" + text}) {
		t.Fatalf("got %v", got)
	}
	req := requests[0]
	if req.Parent != "projects/proj/locations/global" || req.MimeType != "text/html" ||
		req.SourceLanguageCode != "zh-TW" || req.TargetLanguageCode != "en" ||
		!reflect.DeepEqual(req.Contents, []string{text}) {
		t.Fatalf("unexpected request: %v", req)
	}
}

func TestTranslateBatchChunking(t *testing.T) {
	// Multibyte runes: limits count code points, not bytes.
	of := func(n int) string { return strings.Repeat("字", n) }
	many := make([]string, maxStrings+1)

	tests := []struct {
		name  string
		texts []string
		want  []int
	}{
		{"code points", []string{of(2500), of(2500), "a"}, []int{2, 1}},
		{"large text alone", []string{"a", of(maxCodePoints), "b"}, []int{1, 1, 1}},
		{"string count", many, []int{maxStrings, 1}},
		{"empty", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests []*translatepb.TranslateTextRequest
			got, err := fakeProvider(t, &requests).TranslateBatch(tt.texts, "en", "ja")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var sizes []int
			for _, req := range requests {
				sizes = append(sizes, len(req.Contents))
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

func TestTranslateBatchTooLong(t *testing.T) {
	var requests []*translatepb.TranslateTextRequest
	_, err := fakeProvider(t, &requests).TranslateBatch([]string{"a", strings.Repeat("字", maxCodePoints+1)}, "en", "ja")
	if err == nil || len(requests) != 0 {
		t.Fatalf("err = %v, requests = %d", err, len(requests))
	}
}

func TestTranslateBatchErrors(t *testing.T) {
	failure := errors.New("boom")
	p := &Provider{translateText: func(context.Context, *translatepb.TranslateTextRequest) (*translatepb.TranslateTextResponse, error) {
		return nil, failure
	}}
	if _, err := p.TranslateBatch([]string{"a"}, "en", "ja"); !errors.Is(err, failure) {
		t.Fatalf("error = %v", err)
	}

	p.translateText = func(context.Context, *translatepb.TranslateTextRequest) (*translatepb.TranslateTextResponse, error) {
		return &translatepb.TranslateTextResponse{}, nil
	}
	if _, err := p.TranslateBatch([]string{"a"}, "en", "ja"); err == nil {
		t.Fatal("expected count mismatch error")
	}
}

func TestGoogleLangCode(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"zh-TW", "zh-TW"},
		{"zh-tw", "zh-TW"},
		{"zh-Hant", "zh-TW"},
		{"zh-CN", "zh-CN"},
		{"pt-br", "pt-BR"},
		{"EN", "en"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := googleLangCode(tt.input); got != tt.want {
			t.Errorf("googleLangCode(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
