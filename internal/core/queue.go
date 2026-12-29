package core

import (
	"sort"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
	"github.com/loustack17/content-i18n/internal/content"
)

type BatchStatus struct {
	Total     int        `json:"total"`
	Completed int        `json:"completed"`
	Stale     int        `json:"stale"`
	Missing   int        `json:"missing"`
	Next      *FileInfo  `json:"next"`
	Queue     []FileInfo `json:"queue"`
}

func TranslationQueue(cfg *config.Config, group string) (*BatchStatus, error) {
	files, err := content.Discover(cfg)
	if err != nil {
		return nil, err
	}

	var filtered []FileInfo
	for _, f := range files {
		if strings.Contains(strings.ToLower(f.SourcePath), strings.ToLower(group)) {
			filtered = append(filtered, f)
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].SourcePath < filtered[j].SourcePath
	})

	counts := content.CountByStatus(filtered)
	status := &BatchStatus{
		Total:     len(filtered),
		Completed: counts[content.StatusExists],
		Stale:     counts[content.StatusStale],
		Missing:   counts[content.StatusMissing],
		Queue:     content.MissingTranslations(filtered),
	}
	if len(status.Queue) > 0 {
		status.Next = &status.Queue[0]
	}
	return status, nil
}

func NextTranslation(cfg *config.Config, group string) (*FileInfo, error) {
	status, err := TranslationQueue(cfg, group)
	if err != nil {
		return nil, err
	}
	return status.Next, nil
}
