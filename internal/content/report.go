package content

import "github.com/loustack17/content-i18n/internal/config"

type StatusReport struct {
	ProjectType     string
	SourceLanguage  string
	SourcePath      string
	TargetLanguages []string
	TargetPaths     map[string]string
	SourceFileCount int
	TargetFileCount int
	MissingCount    int
}

func countUniqueSources(files []FileInfo) int {
	seen := make(map[string]struct{})
	for _, f := range files {
		seen[f.SourcePath] = struct{}{}
	}
	return len(seen)
}

func BuildStatusReport(cfg *config.Config, files []FileInfo) *StatusReport {
	counts := CountByStatus(files)
	return &StatusReport{
		ProjectType:     cfg.Project.Type,
		SourceLanguage:  cfg.Project.SourceLanguage,
		SourcePath:      cfg.Paths.Source,
		TargetLanguages: cfg.Project.TargetLanguages,
		TargetPaths:     cfg.Paths.Targets,
		SourceFileCount: countUniqueSources(files),
		TargetFileCount: counts[StatusExists] + counts[StatusStale],
		MissingCount:    counts[StatusMissing] + counts[StatusStale],
	}
}
