package validator

import (
	"strings"
	"testing"
)

const zhHeader = "---\ntitle: 部署服務\ndraft: true\nsource_lang: en\ntarget_lang: zh-TW\n---\n"
const enHeader = "---\ntitle: Deploying with Terraform\ndraft: true\nsource_lang: zh-TW\ntarget_lang: en\n---\n"

func blockingFor(t *testing.T, target, source string) []Violation {
	t.Helper()
	sourcePath := ""
	if source != "" {
		sourcePath = writeTemp(t, "source.md", source)
	}
	v, err := Validate(writeTemp(t, "target.md", target), sourcePath, nil)
	if err != nil {
		t.Fatal(err)
	}
	return Blocking(v)
}

func TestLanguage_TraditionalChineseTargetPasses(t *testing.T) {
	source := "---\ntitle: Deploying\nsource_lang: en\n---\nWe deploy it by hand, and every time someone forgets the config.\n"
	if v := blockingFor(t, zhHeader+"我們手動部署，每次都有人忘記更新設定。\n", source); len(v) != 0 {
		t.Fatalf("unexpected violations: %v", v)
	}
}

func TestLanguage_SimplifiedChineseRejected(t *testing.T) {
	for _, body := range []string{"我们手动部署软件。", "我們手動部署，然后回滾。", "我們手動部署這个服務。"} {
		v := blockingFor(t, zhHeader+body+"\n", "")
		if len(v) != 1 || !strings.Contains(v[0].Message, "Simplified") {
			t.Fatalf("%s: expected one Simplified violation, got %v", body, v)
		}
	}
	title := strings.Replace(zhHeader, "部署服務", "部署服务", 1)
	if v := blockingFor(t, title+"我們手動部署。\n", ""); len(v) != 1 {
		t.Fatalf("expected Simplified title to be rejected, got %v", v)
	}
}

func TestLanguage_SimplifiedAllowedOnlyInCode(t *testing.T) {
	body := "我們手動部署，看到 `错误` 就停止。\n\n```bash\n# 登录\n```\n"
	if v := blockingFor(t, zhHeader+body, ""); len(v) != 0 {
		t.Fatalf("unexpected violations: %v", v)
	}
}

func TestLanguage_UntranslatedChineseTargetRejected(t *testing.T) {
	v := blockingFor(t, zhHeader+"We deploy it by hand every single time.\n", "")
	if len(v) != 1 || !strings.Contains(v[0].Message, "untranslated") {
		t.Fatalf("expected untranslated violation, got %v", v)
	}
}

func TestLanguage_ChineseCodeCommentsDoNotBlockEnglish(t *testing.T) {
	code := "\n```bash\n# 先登入\n## 再部署到正式環境\nterraform apply\n```\n"
	source := "---\ntitle: 用 Terraform 部署\nsource_lang: zh-TW\n---\n我們手動部署。\n" + code
	if v := blockingFor(t, enHeader+"We deploy it by hand.\n"+code, source); len(v) != 0 {
		t.Fatalf("unexpected violations: %v", v)
	}
}

func TestLanguage_OmissionDetectedFromChineseSource(t *testing.T) {
	paragraph := "我們一開始直接手動操作，結果每次都有人忘記更新設定，而且沒有任何人知道線上到底跑的是哪一版。\n"
	v := blockingFor(t, enHeader+"It broke.\n", "---\ntitle: 部署\nsource_lang: zh-TW\n---\n"+paragraph)
	if len(v) != 1 || v[0].Field != "omission" {
		t.Fatalf("expected omission violation, got %v", v)
	}
}

func TestLanguage_StyleFindingsAreAdvisory(t *testing.T) {
	source := "---\ntitle: 部署\nsource_lang: zh-TW\n---\n我們部署了服務。\n\n後來回滾了。\n"
	target := strings.Replace(enHeader, "Deploying with", "Why we deploy with", 1) + "We deployed the service and later rolled it back.\n"
	if v := blockingFor(t, target, source); len(v) != 0 {
		t.Fatalf("unexpected blocking violations: %v", v)
	}
}

func TestURLs_CJKPunctuationIsNotPartOfTheURL(t *testing.T) {
	source := "---\ntitle: 部署\nsource_lang: zh-TW\n---\n請看 https://example.com/a，然後部署。\n"
	if v := blockingFor(t, enHeader+"See https://example.com/a, then deploy.\n", source); len(v) != 0 {
		t.Fatalf("unexpected violations: %v", v)
	}
}

func TestHeadingOrder_SharedProductNames(t *testing.T) {
	source := []string{"## 用 Terraform 部署", "## 設定 Nginx", "## Terraform 的限制"}
	if v := checkHeadingOrder(source, []string{"## Deploy with Terraform", "## Configure Nginx", "## Terraform limits"}); len(v) != 0 {
		t.Fatalf("translated headings in order must pass: %v", v)
	}
	if v := checkHeadingOrder(source, []string{"## Configure Nginx", "## Deploy with Terraform", "## Terraform limits"}); len(v) != 1 {
		t.Fatalf("expected swapped headings to be reported, got %v", v)
	}
}
