package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/loustack17/content-i18n/internal/config"
)

func TestWorkPacket_SeparatePerFileAndLanguage(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	cfg := &config.Config{ConfigDir: dir}
	cfg.Paths.Source = filepath.Join(dir, "src")

	seen := map[string]bool{}
	for _, name := range []string{"a-b.md", "a/b.md"} {
		source := filepath.Join(cfg.Paths.Source, name)
		if err := writeFile(source, "# A\n"); err != nil {
			t.Fatal(err)
		}
		for _, lang := range []string{"en", "ja"} {
			packet, err := GenerateWorkPacket(cfg, source, lang)
			if err != nil {
				t.Fatal(err)
			}
			if seen[packet.Slug] {
				t.Errorf("%s in %s shares work directory %s", name, lang, packet.Slug)
			}
			seen[packet.Slug] = true
			if _, err := os.Stat(filepath.Join("work", packet.Slug, "target.md")); err != nil {
				t.Error(err)
			}
		}
	}
}
