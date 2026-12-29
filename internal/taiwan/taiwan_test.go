package taiwan

import (
	"strings"
	"testing"
)

func TestConvert(t *testing.T) {
	for in, want := range map[string]string{
		"软件开发":   "軟體開發",
		"理发店的头发": "理髮店的頭髮",
		"打开文件夹，保存文件，然后运行程序。":                  "打開資料夾，儲存檔案，然後執行程式。",
		"皇后走了三公里，里面没有人":                       "皇后走了三公里，裡面沒有人",
		"這個軟件的網絡設定":                           "這個軟體的網路設定",
		"這份文件支持多種程序正義":                        "這份文件支持多種程序正義",
		"我們把容器內存在的問題收集成冊":                     "我們把容器內存在的問題收集成冊",
		"博客來的博客":                              "博客來的部落格",
		"tags: [软件, Go]":                      "tags: [軟體, Go]",
		"见 https://a.com/软件，再看[软件](/软件/a.md)": "見 https://a.com/软件，再看[軟體](/软件/a.md)",
		"执行 `文件.txt` 和 `软件`":                  "執行 `文件.txt` 和 `軟體`",
		"```sh\n# 先安装软件\n# 軟件\n```\n軟件":       "```sh\n# 先安裝軟體\n# 軟件\n```\n軟體",
		"[a]: /软件":                    "[a]: /软件",
		`<img src="软件.png" alt="软件">`: `<img src="软件.png" alt="軟體">`,
	} {
		if got := Convert(in); got != want {
			t.Errorf("Convert(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCheck(t *testing.T) {
	r := Check("---\naliases: [/软件]\n---\n用戶的軟件。\n\n```\n# 记录\n```\n")
	if strings.Join(r.Simplified, " ") != "软→軟 记→記 录→錄" || strings.Join(r.Terms, " ") != "軟件→軟體" || strings.Join(r.Context, " ") != "用戶→使用者" {
		t.Fatalf("unexpected report: %+v", r)
	}
}

func TestConvert_ResultPassesCheck(t *testing.T) {
	for _, d := range []dictionary{toTraditional, allTerms} {
		for _, entries := range d {
			for _, e := range entries {
				if r := Check(Convert(e.from)); len(r.Simplified)+len(r.Terms) > 0 {
					t.Errorf("%s converts to %s, which is still rejected: %+v", e.from, Convert(e.from), r)
				}
			}
		}
	}
}

func TestConvert_KeepsReferenceLinksWorking(t *testing.T) {
	if got, want := Convert("看[软件][软]\n\n[软]: /u"), "看[軟體][软]\n\n[软]: /u"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
