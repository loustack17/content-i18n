package content

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
)

type FileStatus string

const (
	StatusMissing FileStatus = "missing"
	StatusStale   FileStatus = "stale"
	StatusExists  FileStatus = "exists"
)

type FileInfo struct {
	SourcePath string     `json:"source_path"`
	TargetPath string     `json:"target_path"`
	Language   string     `json:"language"`
	Status     FileStatus `json:"status"`
	SourceHash string     `json:"source_hash"`
}

func Discover(cfg *config.Config) ([]FileInfo, error) {
	var files []FileInfo

	store, err := loadStatusStore(cfg.StatusFilePath())
	if err != nil {
		return nil, err
	}

	err = filepath.WalkDir(cfg.Paths.Source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}

		rel, err := filepath.Rel(cfg.Paths.Source, path)
		if err != nil {
			return err
		}

		srcHash, err := FileHash(path)
		if err != nil {
			return fmt.Errorf("hash %s: %w", path, err)
		}

		for _, lang := range cfg.Project.TargetLanguages {
			targetPath, err := TargetPath(cfg, path, lang)
			if err != nil {
				return err
			}

			status := computeStatus(targetPath, lang, srcHash, rel, store)
			files = append(files, FileInfo{
				SourcePath: path,
				TargetPath: targetPath,
				Language:   lang,
				Status:     status,
				SourceHash: srcHash,
			})
		}

		return nil
	})

	return files, err
}

func computeStatus(targetPath, lang, srcHash, rel string, store *statusStore) FileStatus {
	_, err := os.Stat(targetPath)
	if err != nil {
		return StatusMissing
	}

	key := statusKey(rel, lang)
	storedHash, ok := store.Entries[key]
	if !ok {
		return StatusStale
	}

	if srcHash != storedHash {
		return StatusStale
	}

	return StatusExists
}

func CountByStatus(files []FileInfo) map[FileStatus]int {
	counts := make(map[FileStatus]int)
	for _, f := range files {
		counts[f.Status]++
	}
	return counts
}

func MissingTranslations(files []FileInfo) []FileInfo {
	var missing []FileInfo
	for _, f := range files {
		if f.Status == StatusMissing || f.Status == StatusStale {
			missing = append(missing, f)
		}
	}
	return missing
}

func TargetPath(cfg *config.Config, sourcePath, lang string) (string, error) {
	targetDir, ok := cfg.Paths.Targets[lang]
	if !ok {
		return "", fmt.Errorf("no target path for language %s", lang)
	}

	rel, err := filepath.Rel(cfg.Paths.Source, sourcePath)
	if err != nil {
		return "", err
	}

	return filepath.Join(targetDir, rel), nil
}
