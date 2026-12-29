package translator

import (
	"strings"
	"testing"
)

type fakeProvider struct {
	sent []string
	fn   func(string) string
}

func (f *fakeProvider) TranslateBatch(texts []string, _, _ string) ([]string, error) {
	f.sent = append(f.sent, texts...)
	out := make([]string, len(texts))
	for i, text := range texts {
		out[i] = text
		if f.fn != nil {
			out[i] = f.fn(text)
		}
	}
	return out, nil
}

const richDocument = "# 標題 `code` {#anchor}\n\n" +
	"我們用 **[文件](https://example.com/a_(b) \"說明\")** 部署 `kubectl get` 與 ``a ` b``，見 https://example.com/x，然後 a < b && c。\n\n" +
	"- 項目一\n  - 巢狀 [`flag`](/docs)\n- [ ] 待辦\n1. 第一步\n\n   延續段落\n\n" +
	"> 引用一\n> - 引用清單\n>\n> ```sh\n> # 引用中的註解\n> ```\n\n" +
	"| 名稱 | 說明 |\n|---|:-:|\n| `a|b` | 逃脫 \\| 直線 |\n\n" +
	"欄一 | 欄二\n--- | ---\n值一 | 值二\n\n" +
	"```bash\n# 先登入\n```\n\n~~~~\n~~~\n原樣\n~~~~\n\n" +
	"    縮排程式碼\n\n    第二行\n\n" +
	"<div class=\"x\">\n\n<!-- 多行\n註解 -->\n\n{{< figure src=\"圖.png\" >}}\n\n{{< highlight go >}}\n// 註解\n{{< /highlight >}}\n\n" +
	"換行  \n下一行\\\n最後<br>完成 ![圖](a.png)[^1]\n\n---\n\n[ref]: https://example.com\n[^1]: 註腳 [文字][ref]\n\n" +
	"標題二\n===\n\n結尾 \\*星號\\* 與 *斜體* \\[不是連結\\](x) & [x]"

func TestMarkdown_IdentityProviderRoundTrips(t *testing.T) {
	for name, doc := range map[string]string{
		"no final newline": richDocument,
		"final newline":    richDocument + "\n",
		"crlf":             strings.ReplaceAll(richDocument, "\n", "\r\n"),
		"open fence":       "文字\n\n```\n未關閉",
		"empty":            "",
	} {
		got, err := Markdown(&fakeProvider{}, doc, "zh-TW", "en")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got != doc {
			t.Errorf("%s: round trip changed the document:\n got: %q\nwant: %q", name, got, doc)
		}
	}
}

func TestMarkdown_CodeIsNeverSentForTranslation(t *testing.T) {
	p := &fakeProvider{}
	if _, err := Markdown(p, richDocument, "zh-TW", "en"); err != nil {
		t.Fatal(err)
	}
	sent := strings.Join(p.sent, "\n")
	for _, text := range []string{"先登入", "引用中的註解", "原樣", "縮排程式碼", "第二行", "多行", "figure", "// 註解", "]: https"} {
		if strings.Contains(sent, text) {
			t.Errorf("%q was sent to the provider", text)
		}
	}
	for _, text := range []string{"項目一", "延續段落", "引用一", "名稱", "欄二", "值二", "註腳", "標題二", "&lt; b &amp;&amp; c"} {
		if !strings.Contains(sent, text) {
			t.Errorf("%q was not sent to the provider", text)
		}
	}
}

func TestMarkdown_JoinsWrappedLines(t *testing.T) {
	p := &fakeProvider{}
	got, err := Markdown(p, "我們手動部署，\n結果 wrong\nconfig。\n\n- 項目\n  延續\n> 一\n> 二\n", "zh-TW", "en")
	if err != nil {
		t.Fatal(err)
	}
	if want := "我們手動部署，結果 wrong config。\n\n- 項目延續\n> 一\n> 二\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMarkdown_RestoresOriginalsWhateverTheProviderReturns(t *testing.T) {
	p := &fakeProvider{fn: func(string) string {
		return "See <a id='1'  >the&nbsp;docs</a>, it&#39;s run\nby <span id=\"0\" translate='no'>KUBECTL</span> &amp; co."
	}}
	got, err := Markdown(p, "用 `kubectl` 看[文件](https://example.com)\n", "zh-TW", "en")
	if err != nil {
		t.Fatal(err)
	}
	if want := "See [the\u00a0docs](https://example.com), it's run by `kubectl` & co.\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMarkdown_RejectsDamagedMarkup(t *testing.T) {
	for name, out := range map[string]string{
		"dropped span":    "Run it",
		"duplicated span": `<span id="0">a</span> <span id="0">a</span>`,
		"unknown id":      `<span id="7">a</span>`,
		"unknown tag":     `<i>x</i> <span id="0">a</span>`,
		"unclosed span":   `<span id="0">a`,
		"empty":           " ",
	} {
		p := &fakeProvider{fn: func(string) string { return out }}
		if got, err := Markdown(p, "執行 `kubectl`", "zh-TW", "en"); err == nil {
			t.Errorf("%s: expected error, got %q", name, got)
		}
	}
}

func TestMarkdown_LostBoldIsTolerated(t *testing.T) {
	p := &fakeProvider{fn: func(string) string { return "Never delete it" }}
	got, err := Markdown(p, "**絕對**不要刪", "zh-TW", "en")
	if err != nil || got != "Never delete it" {
		t.Fatalf("got %q, %v", got, err)
	}
}

type shortProvider struct{}

func (shortProvider) TranslateBatch([]string, string, string) ([]string, error) { return nil, nil }

func TestTexts_CountMismatchAndNothingToTranslate(t *testing.T) {
	if _, err := Texts(shortProvider{}, []string{"標題"}, "zh-TW", "en"); err == nil {
		t.Fatal("expected count mismatch error")
	}
	got, err := Texts(shortProvider{}, []string{"`code` 123", ""}, "zh-TW", "en")
	if err != nil || got[0] != "`code` 123" || got[1] != "" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestMarkdown_FenceOnListItemLine(t *testing.T) {
	doc := "- ```sh\n  echo 你好\n  ```\n- 項目\n1. > ~~~\n   > 原樣\n   > ~~~\n\n結尾\n"
	p := &fakeProvider{fn: func(string) string { return "X" }}
	got, err := Markdown(p, doc, "zh-TW", "en")
	if err != nil {
		t.Fatal(err)
	}
	if want := "- ```sh\n  echo 你好\n  ```\n- X\n1. > ~~~\n   > 原樣\n   > ~~~\n\nX\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMarkdown_DefinitionListsAndCodeInLists(t *testing.T) {
	doc := "術語\n: 定義\n: 第二個定義\n\n- 項目\n\n      縮排程式碼\n\n      第二行\n\n  段落\n\n    - 巢狀\n"
	p := &fakeProvider{}
	got, err := Markdown(p, doc, "zh-TW", "en")
	if err != nil {
		t.Fatal(err)
	}
	if got != doc {
		t.Fatalf("got %q, want %q", got, doc)
	}
	if want := "術語|定義|第二個定義|項目|段落|巢狀"; strings.Join(p.sent, "|") != want {
		t.Fatalf("sent %q, want %q", strings.Join(p.sent, "|"), want)
	}
}

func TestMarkdown_TranslatesImageDescriptions(t *testing.T) {
	p := &fakeProvider{fn: func(s string) string { return strings.ReplaceAll(s, "部署畫面", "Deploy screen") }}
	got, err := Markdown(p, "![部署畫面](圖.png \"t\")\n\n[![部署畫面](a.png)](/b) ![](c.png)\n", "zh-TW", "en")
	if err != nil {
		t.Fatal(err)
	}
	if want := "![Deploy screen](圖.png \"t\")\n\n[![Deploy screen](a.png)](/b) ![](c.png)\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestMarkdown_ReferenceLinksKeepTheirIdentifier(t *testing.T) {
	p := &fakeProvider{fn: func(s string) string { return strings.ReplaceAll(s, "文件", "docs") }}
	got, err := Markdown(p, "看[文件][]、[文件]、[文件][ref] 和 [文件x]\n\n[文件]: /docs\n[ref]: /ref\n", "zh-TW", "en")
	if err != nil {
		t.Fatal(err)
	}
	if want := "看[docs][文件]、[docs][文件]、[docs][ref] 和 [docsx]\n\n[文件]: /docs\n[ref]: /ref\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
