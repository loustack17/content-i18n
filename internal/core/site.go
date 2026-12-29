package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/loustack17/content-i18n/internal/config"
)

const AdapterHugo = "hugo"

type SiteValidateResult struct {
	Passed     bool
	HugoOutput string
	Violations []string
}

func ValidateSite(cfg *config.Config, hugoRoot string) (*SiteValidateResult, error) {
	if _, err := exec.LookPath("hugo"); err != nil {
		return nil, fmt.Errorf("hugo not found in PATH: %w", err)
	}

	cmd := exec.Command("hugo", "--minify", "--source", hugoRoot)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("hugo build failed: %s\n%s", err, string(output))
	}

	publicDir := filepath.Join(hugoRoot, "public")
	return validateSitePaths(cfg, publicDir)
}

func validateSitePaths(cfg *config.Config, publicDir string) (*SiteValidateResult, error) {
	result := &SiteValidateResult{
		HugoOutput: publicDir,
	}

	if _, err := os.Stat(publicDir); err != nil {
		return nil, fmt.Errorf("public directory not found: %s", publicDir)
	}

	canonical := cfg.URLPolicy.Canonical
	for lang, routePath := range canonical {
		htmlPath := normalizeRouteToIndex(routePath)
		fullPath := filepath.Join(publicDir, htmlPath)
		if _, err := os.Stat(fullPath); err != nil {
			result.Violations = append(result.Violations, fmt.Sprintf("expected canonical file for %s not found: %s", lang, htmlPath))
		}
	}

	for _, lang := range cfg.Project.TargetLanguages {
		if _, isCanonical := canonical[lang]; !isCanonical {
			fullPath := filepath.Join(publicDir, lang, "index.html")
			if _, err := os.Stat(fullPath); err == nil {
				result.Violations = append(result.Violations, fmt.Sprintf("unexpected canonical path for non-canonical language %s: %s/index.html", lang, lang))
			}
		}
	}

	if cfg.URLPolicy.RuntimeTranslation.Enabled {
		if cfg.URLPolicy.RuntimeTranslation.Route == "" {
			result.Violations = append(result.Violations, "runtime translation enabled but route not configured")
		}
	}

	result.Passed = len(result.Violations) == 0
	return result, nil
}

func normalizeRouteToIndex(route string) string {
	route = strings.TrimPrefix(route, "/")
	route = strings.TrimSuffix(route, "/")
	if route == "" {
		return "index.html"
	}
	return filepath.Join(route, "index.html")
}

func ValidateSiteConfig(cfg *config.Config) []string {
	var warnings []string

	if cfg.Adapter.Name == AdapterHugo {
		if len(cfg.URLPolicy.Canonical) == 0 {
			warnings = append(warnings, "hugo adapter requires url_policy.canonical to be set")
		}
	}

	if cfg.URLPolicy.RuntimeTranslation.Enabled {
		if strings.TrimSpace(cfg.URLPolicy.RuntimeTranslation.Route) == "" {
			warnings = append(warnings, "runtime_translation enabled but route is empty")
		}
		if len(cfg.URLPolicy.RuntimeTranslation.CanonicalLanguages) == 0 {
			warnings = append(warnings, "runtime_translation enabled but canonical_languages is empty")
		}
	}

	return warnings
}
