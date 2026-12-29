package core

import (
	"github.com/loustack17/content-i18n/internal/config"
	"github.com/loustack17/content-i18n/internal/content"
)

type FileInfo = content.FileInfo
type StatusReport = content.StatusReport

func Status(cfg *config.Config) (*StatusReport, error) {
	files, err := content.Discover(cfg)
	if err != nil {
		return nil, err
	}

	return content.BuildStatusReport(cfg, files), nil
}

func List(cfg *config.Config) ([]FileInfo, error) {
	return content.Discover(cfg)
}

// Plan lists the missing translations, or prepares the one that is named.
func Plan(cfg *config.Config, sourceFile string, targetLang string) ([]FileInfo, error) {
	if sourceFile == "" || targetLang == "" {
		files, err := content.Discover(cfg)
		if err != nil {
			return nil, err
		}
		return content.MissingTranslations(files), nil
	}

	if _, err := GenerateWorkPacket(cfg, sourceFile, targetLang); err != nil {
		return nil, err
	}
	targetPath, err := content.TargetPath(cfg, sourceFile, targetLang)
	if err != nil {
		return nil, err
	}
	return []FileInfo{{
		SourcePath: sourceFile,
		TargetPath: targetPath,
		Language:   targetLang,
		Status:     "planned",
	}}, nil
}
