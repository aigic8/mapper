package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type sourceMap struct {
	Sources        []string `json:"sources"`
	SourcesContent []string `json:"sourcesContent"`
}

func main() {
	inputFile := flag.String("input", "", "JavaScript source map file to read")
	outputDir := flag.String("output", "", "directory to write extracted source files")
	flag.Parse()

	if *inputFile == "" || *outputDir == "" {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*inputFile, *outputDir); err != nil {
		fmt.Fprintf(os.Stderr, "mapper: %v\n", err)
		os.Exit(1)
	}
}

func run(inputFile, outputDir string) error {
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("read input file: %w", err)
	}

	var sm sourceMap
	if err := json.Unmarshal(data, &sm); err != nil {
		return fmt.Errorf("parse source map: %w", err)
	}

	if len(sm.Sources) == 0 {
		return errors.New("source map does not contain sources")
	}
	if len(sm.Sources) != len(sm.SourcesContent) {
		return fmt.Errorf("source map has %d sources but %d sourcesContent entries", len(sm.Sources), len(sm.SourcesContent))
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	for i, source := range sm.Sources {
		name, err := safeOutputName(source)
		if err != nil {
			return fmt.Errorf("source %q: %w", source, err)
		}

		path := filepath.Join(outputDir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fmt.Errorf("create directory for %q: %w", source, err)
		}
		if err := os.WriteFile(path, []byte(sm.SourcesContent[i]), 0o644); err != nil {
			return fmt.Errorf("write %q: %w", source, err)
		}
	}

	fmt.Printf("wrote %d source files to %s\n", len(sm.Sources), outputDir)
	return nil
}

func safeOutputName(source string) (string, error) {
	if source == "" {
		return "", errors.New("empty source path")
	}

	cleaned := filepath.Clean(filepath.FromSlash(source))
	cleaned = strings.TrimPrefix(cleaned, string(filepath.Separator))

	parts := strings.Split(cleaned, string(filepath.Separator))
	kept := parts[:0]
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			continue
		}
		kept = append(kept, part)
	}
	if len(kept) == 0 {
		return "", errors.New("source path has no file name")
	}

	return filepath.Join(kept...), nil
}
