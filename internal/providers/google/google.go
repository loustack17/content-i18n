package google

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	translate "cloud.google.com/go/translate/apiv3"
	translatepb "cloud.google.com/go/translate/apiv3/translatepb"
)

const (
	maxStrings = 1024
	// The documented recommendation per request; a longer text is sent alone.
	chunkCodePoints = 5000
	maxCodePoints   = 30000
	requestTimeout  = 60 * time.Second
)

type Provider struct {
	client        *translate.TranslationClient
	translateText func(context.Context, *translatepb.TranslateTextRequest) (*translatepb.TranslateTextResponse, error)
	project       string
	location      string
}

func New() (*Provider, error) {
	creds := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if creds == "" {
		return nil, fmt.Errorf("GOOGLE_APPLICATION_CREDENTIALS not set")
	}

	project := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if project == "" {
		return nil, fmt.Errorf("GOOGLE_CLOUD_PROJECT not set")
	}

	location := os.Getenv("GOOGLE_TRANSLATE_LOCATION")
	if location == "" {
		location = "global"
	}

	ctx := context.Background()
	client, err := translate.NewTranslationClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("create translation client: %w", err)
	}

	return &Provider{
		client: client,
		translateText: func(ctx context.Context, req *translatepb.TranslateTextRequest) (*translatepb.TranslateTextResponse, error) {
			return client.TranslateText(ctx, req)
		},
		project:  project,
		location: location,
	}, nil
}

func (p *Provider) Close() error {
	if p.client != nil {
		return p.client.Close()
	}
	return nil
}

func (p *Provider) TranslateBatch(texts []string, sourceLang string, targetLang string) ([]string, error) {
	sizes := make([]int, len(texts))
	for i, text := range texts {
		sizes[i] = utf8.RuneCountInString(text)
		if sizes[i] > maxCodePoints {
			return nil, fmt.Errorf("text %d has %d code points, above the limit of %d", i, sizes[i], maxCodePoints)
		}
	}

	translated := make([]string, 0, len(texts))
	for start := 0; start < len(texts); {
		end, size := start+1, sizes[start]
		for end < len(texts) && end-start < maxStrings && size+sizes[end] <= chunkCodePoints {
			size += sizes[end]
			end++
		}
		chunk, err := p.translateChunk(texts[start:end], sourceLang, targetLang)
		if err != nil {
			return nil, err
		}
		translated = append(translated, chunk...)
		start = end
	}

	return translated, nil
}

func (p *Provider) translateChunk(texts []string, sourceLang string, targetLang string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	resp, err := p.translateText(ctx, &translatepb.TranslateTextRequest{
		Parent:             fmt.Sprintf("projects/%s/locations/%s", p.project, p.location),
		SourceLanguageCode: googleLangCode(sourceLang),
		TargetLanguageCode: googleLangCode(targetLang),
		// HTML mode is what makes the API honour translate="no".
		MimeType: "text/html",
		Contents: texts,
	})
	if err != nil {
		return nil, fmt.Errorf("translate: %w", err)
	}

	translations := resp.GetTranslations()
	if len(translations) != len(texts) {
		return nil, fmt.Errorf("google returned %d translations for %d texts", len(translations), len(texts))
	}

	translated := make([]string, len(translations))
	for i, t := range translations {
		translated[i] = t.GetTranslatedText()
	}
	return translated, nil
}

func googleLangCode(lang string) string {
	lang = strings.ToLower(lang)
	switch lang {
	case "zh-tw", "zh-hant":
		return "zh-TW"
	case "zh-cn":
		return "zh-CN"
	case "pt-br":
		return "pt-BR"
	default:
		return lang
	}
}
