package frontmatter

import "testing"

func TestUpdate(t *testing.T) {
	fm := `# comment
title: "部署" # inline
date: 2025-01-15
slug: deploy
keywords: [部署, 回滾]
tags:
  - 開發
draft: false`
	got, err := Update(fm, []Field{
		{"title", `Deploy: "fast"`},
		{"keywords", []string{"deploy", "roll back"}},
		{"draft", true},
		{"target_lang", "en"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `# comment
title: 'Deploy: "fast"' # inline
date: 2025-01-15
slug: deploy
keywords: [deploy, roll back]
tags:
  - 開發
draft: true
target_lang: en`
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestUpdate_PlainAndEmpty(t *testing.T) {
	for _, value := range []string{"Why: it broke", "true", "2025-01-15", "- x", "#1 fix"} {
		got, err := Update("title: x", []Field{{"title", value}})
		if err != nil {
			t.Fatal(err)
		}
		doc, err := Split("---\n" + got + "\n---\nbody")
		if err != nil || doc.Metadata.Title != value {
			t.Errorf("%q: read back %q from %q (%v)", value, doc.Metadata.Title, got, err)
		}
	}
	if got, err := Update("", []Field{{"title", "A"}}); err != nil || got != "title: A" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := Update("- a", nil); err == nil {
		t.Fatal("expected error for non-mapping frontmatter")
	}
}
