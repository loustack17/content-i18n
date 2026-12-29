package core

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/loustack17/content-i18n/internal/config"
)

type fakeMachine struct {
	replace *strings.Replacer
	err     error
	calls   int
}

func (f *fakeMachine) TranslateBatch(texts []string, _, _ string) ([]string, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	out := make([]string, len(texts))
	for i, text := range texts {
		out[i] = f.replace.Replace(text)
	}
	return out, nil
}

func goodMachine() *fakeMachine {
	return &fakeMachine{replace: strings.NewReplacer(
		"部署服務", "Deploying the Service", "回滾", "rollback",
		"我們用 ", "We run ", " 手動部署。", " by hand.")}
}

const machineSource = "---\ntitle: 部署服務\ndate: 2025-01-15\nkeywords: [回滾]\nauthor: 王小明\n---\n## 部署服務\n\n我們用 `make` 手動部署。\n\n```bash\n# 先登入\n```\n"

func setupMachine(t *testing.T) (*config.Config, string) {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	os.MkdirAll("zh", 0755)
	os.WriteFile("zh/a.md", []byte(machineSource), 0644)
	cfg := &config.Config{ConfigDir: dir}
	cfg.Project.SourceLanguage = "zh-TW"
	cfg.Project.TargetLanguages = []string{"en"}
	cfg.Paths.Source = filepath.Join(dir, "zh")
	cfg.Paths.Targets = map[string]string{"en": filepath.Join(dir, "en")}
	return cfg, filepath.Join(dir, "en", "a.md")
}

func runMachine(t *testing.T, cfg *config.Config, overwrite bool, providers ...NamedProvider) *BatchReport {
	t.Helper()
	report, err := TranslateBatch(cfg, BatchOptions{Provider: "auto", Overwrite: overwrite, Providers: providers})
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestMachine_TranslatesAndSyncs(t *testing.T) {
	cfg, target := setupMachine(t)
	report := runMachine(t, cfg, false, NamedProvider{"deepl", goodMachine()})
	if len(report.Completed) != 1 || report.Completed[0].Provider != "deepl" {
		t.Fatalf("unexpected report: %+v", report)
	}

	got, _ := os.ReadFile(target)
	want := "---\ntitle: Deploying the Service\ndate: 2025-01-15\nkeywords: [rollback]\nauthor: 王小明\n" +
		"source_lang: zh-TW\ntarget_lang: en\ntranslation_provider: deepl\ntranslation_quality: machine_draft\nreviewed: false\ndraft: true\n---\n" +
		"## Deploying the Service\n\nWe run `make` by hand.\n\n```bash\n# 先登入\n```\n"
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestMachine_FallsBackWhenProviderFailsOrOutputIsInvalid(t *testing.T) {
	for name, first := range map[string]*fakeMachine{
		"quota":        {err: errors.New("deepl quota exceeded")},
		"untranslated": {replace: strings.NewReplacer()},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, _ := setupMachine(t)
			report := runMachine(t, cfg, false, NamedProvider{"deepl", first}, NamedProvider{"google", goodMachine()})
			if len(report.Completed) != 1 || report.Completed[0].Provider != "google" {
				t.Fatalf("expected google to complete, got %+v", report)
			}
		})
	}
}

func TestMachine_KeepsExistingTargetUnlessOverwrite(t *testing.T) {
	cfg, target := setupMachine(t)
	writeFile(target, "human edited")
	machine := goodMachine()

	report := runMachine(t, cfg, false, NamedProvider{"deepl", machine})
	if got, _ := os.ReadFile(target); string(got) != "human edited" || machine.calls != 0 || len(report.Remaining) != 1 {
		t.Fatalf("existing target must be left alone: %q, %+v", got, report)
	}

	bad := &fakeMachine{replace: strings.NewReplacer()}
	report = runMachine(t, cfg, true, NamedProvider{"deepl", bad})
	if got, _ := os.ReadFile(target); string(got) != "human edited" || len(report.Failed) != 1 {
		t.Fatalf("a rejected draft must not replace the target: %q, %+v", got, report)
	}
	if !strings.Contains(report.Failed[0].Error, "machine-draft.en.md") {
		t.Fatalf("expected the draft path in the error, got %s", report.Failed[0].Error)
	}

	if report = runMachine(t, cfg, true, NamedProvider{"deepl", machine}); len(report.Completed) != 1 {
		t.Fatalf("expected overwrite to complete, got %+v", report)
	}
}

func TestProviderNames(t *testing.T) {
	for _, tt := range []struct {
		requested, def string
		fallback, want []string
	}{
		{"", "ai-harness", []string{"deepl"}, nil},
		{"ai-harness", "deepl", nil, nil},
		{"", "deepl", []string{"google", "ai-harness"}, []string{"deepl", "google"}},
		{"auto", "ai-harness", []string{"google", "deepl"}, []string{"google", "deepl"}},
		{"auto", "ai-harness", nil, []string{"deepl", "google"}},
		{"google", "ai-harness", []string{"deepl"}, []string{"google"}},
	} {
		cfg := &config.Config{}
		cfg.Translation.DefaultProvider, cfg.Translation.FallbackProviders = tt.def, tt.fallback
		if got := providerNames(cfg, tt.requested); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%+v: got %v", tt, got)
		}
	}
}

func TestOpenProviders_MissingCredentials(t *testing.T) {
	t.Setenv("DEEPL_API_KEY", "")
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "")
	if _, _, err := openProviders([]string{"deepl", "google"}); err == nil || !strings.Contains(err.Error(), "DEEPL_API_KEY") {
		t.Fatalf("expected an error naming the missing key, got %v", err)
	}
	t.Setenv("DEEPL_API_KEY", "k")
	providers, warnings, err := openProviders([]string{"deepl", "google"})
	if err != nil || len(providers) != 1 || len(warnings) != 1 {
		t.Fatalf("got %v, %v, %v", providers, warnings, err)
	}
}

func TestMachine_ConvertsDraftForChineseTargets(t *testing.T) {
	cfg, _ := setupMachine(t)
	cfg.Project.SourceLanguage = "en"
	machine := NamedProvider{"deepl", &fakeMachine{replace: strings.NewReplacer("Deploy", "部署")}}
	source := "---\ntitle: Deploy\ntags: [软件开发, Go]\naliases: [/软件]\n---\nDeploy\n\n```\n# 软件\n```\n"

	zh, err := machineDraft(cfg, machine, source, "zh-TW")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(zh, "tags: [軟體開發, Go]\naliases: [/軟體]\n") || !strings.Contains(zh, "# 軟體\n") {
		t.Fatalf("expected Taiwan usage everywhere, got:\n%s", zh)
	}
	ja, err := machineDraft(cfg, machine, source, "ja")
	if err != nil || !strings.Contains(ja, "tags: [软件开发, Go]\n") {
		t.Fatalf("other targets must keep tags, got %v:\n%s", err, ja)
	}
}

func TestSyncStatus_UsesConfiguredLanguageNotTargetMetadata(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{ConfigDir: dir}
	cfg.Project.SourceLanguage = "en"
	cfg.Project.TargetLanguages = []string{"zh-TW"}
	cfg.Paths.Source = filepath.Join(dir, "en")
	cfg.Paths.Targets = map[string]string{"zh-TW": filepath.Join(dir, "zh")}
	source, target := filepath.Join(dir, "en", "a.md"), filepath.Join(dir, "zh", "a.md")
	if err := writeFile(source, "---\ntitle: Deploy\n---\nWe deploy it.\n"); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(target, "---\ntitle: 部署\nsource_lang: en\ntarget_lang: ja\ndraft: true\n---\n我们手动部署。\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncStatus(cfg, target, source); err == nil || !strings.Contains(err.Error(), "Simplified") {
		t.Fatalf("expected Simplified Chinese to be rejected, got %v", err)
	}
}
