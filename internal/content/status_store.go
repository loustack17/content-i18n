package content

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/loustack17/content-i18n/internal/config"
)

type statusStore struct {
	Entries map[string]string `json:"entries"`
}

func loadStatusStore(path string) (*statusStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &statusStore{Entries: make(map[string]string)}, nil
		}
		return nil, err
	}
	var store statusStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, fmt.Errorf("corrupt status file: %w", err)
	}
	if store.Entries == nil {
		store.Entries = make(map[string]string)
	}
	return &store, nil
}

func statusKey(relPath, lang string) string {
	return relPath + ":" + lang
}

func FileHash(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

func WriteStatusEntry(cfg *config.Config, sourcePath, lang, sourceHash string) error {
	rel, err := filepath.Rel(cfg.Paths.Source, sourcePath)
	if err != nil {
		return err
	}
	key := statusKey(rel, lang)

	store, err := loadStatusStore(cfg.StatusFilePath())
	if err != nil {
		return err
	}
	store.Entries[key] = sourceHash

	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}

	statusDir := filepath.Dir(cfg.StatusFilePath())
	if err := os.MkdirAll(statusDir, 0755); err != nil {
		return err
	}

	return os.WriteFile(cfg.StatusFilePath(), data, 0644)
}
