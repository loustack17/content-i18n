package mcp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

type resourceHandler = func(context.Context, mcp.ReadResourceRequest) ([]mcp.ResourceContents, error)

type resourceSpec struct {
	def      mcp.Resource
	template *mcp.ResourceTemplate // set instead of def for a templated URI
	handler  resourceHandler
}

func (s *Server) registerResources() {
	for _, spec := range allResourceSpecs(s) {
		if spec.template != nil {
			s.mcp.AddResourceTemplate(*spec.template, spec.handler)
		} else {
			s.mcp.AddResource(spec.def, spec.handler)
		}
	}
}

func allResourceSpecs(s *Server) []resourceSpec {
	yaml := mcp.WithMIMEType("application/yaml")
	post := mcp.NewResourceTemplate("content-i18n://post/{language}/{path}", "Post content by language and path")
	return []resourceSpec{
		{def: mcp.NewResource("content-i18n://config", "Project configuration", yaml), handler: s.handleConfigResource},
		{def: mcp.NewResource("content-i18n://glossary", "Translation glossary", yaml), handler: s.handleGlossaryResource},
		{def: mcp.NewResource("content-i18n://style-pack", "Style pack configuration", yaml), handler: s.handleStylePackResource},
		{template: &post, handler: s.handlePostResource},
	}
}

// readResource returns the file at path as the text content of uri.
func readResource(uri, mimeType, path string) ([]mcp.ResourceContents, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return []mcp.ResourceContents{
		mcp.TextResourceContents{URI: uri, MIMEType: mimeType, Text: string(data)},
	}, nil
}

func (s *Server) handleConfigResource(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	return readResource(req.Params.URI, "application/yaml", s.configPath)
}

func (s *Server) handleGlossaryResource(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	return s.readStyleFile(req.Params.URI, s.cfg.Style.Glossary, "glossary")
}

func (s *Server) handleStylePackResource(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	return s.readStyleFile(req.Params.URI, s.cfg.Style.Pack, "style pack")
}

func (s *Server) readStyleFile(uri, path, label string) ([]mcp.ResourceContents, error) {
	if path == "" {
		return nil, fmt.Errorf("no %s configured", label)
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(s.cfg.ConfigDir, path)
	}
	return readResource(uri, "application/yaml", path)
}

func (s *Server) handlePostResource(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	uri := req.Params.URI

	var lang, path string
	if strings.HasPrefix(uri, "content-i18n://post/") {
		rest := strings.TrimPrefix(uri, "content-i18n://post/")
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) == 2 {
			lang = parts[0]
			path = parts[1]
		}
	}

	if lang == "" || path == "" {
		return nil, fmt.Errorf("invalid post URI: %s", uri)
	}

	targetDir := s.cfg.Paths.Targets[lang]
	if lang == s.cfg.Project.SourceLanguage {
		targetDir = s.cfg.Paths.Source
	}
	if targetDir == "" {
		return nil, fmt.Errorf("unknown language: %s", lang)
	}

	if !filepath.IsAbs(targetDir) {
		targetDir = filepath.Join(s.cfg.ConfigDir, targetDir)
	}

	fullPath := filepath.Join(targetDir, path)
	cleanPath := filepath.Clean(fullPath)
	cleanTargetDir := filepath.Clean(targetDir)

	rel, err := filepath.Rel(cleanTargetDir, cleanPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("path traversal detected: %s", path)
	}

	return readResource(uri, "text/markdown", cleanPath)
}
