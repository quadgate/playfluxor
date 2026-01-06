// Copyright (c) 2024-2028 Fluxor Framework
// All rights reserved.
//
// This source code is proprietary and confidential.
// Unauthorized copying, modification, distribution, or use of this software,
// via any medium is strictly prohibited without the express written permission
// of Fluxor Framework.
//
// This code is provided as an example for demonstration purposes only.
// Redistribution or sharing of this source code is not permitted.
//
// License: Proprietary - All Rights Reserved
// For licensing inquiries, please contact: caokhang91@gmail.com

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Stats struct {
	Files        int
	TotalLines   int
	CodeLines    int
	CommentLines int
	BlankLines   int
	TestFiles    int
	TestLines    int
}

type ProjectStats struct {
	Languages   map[string]*Stats
	TotalFiles  int
	TotalLines  int
	CodeLines   int
	TestFiles   int
	TestLines   int
	GoCodeFiles int
	GoCodeLines int
	GoTestFiles int
	GoTestLines int
	Duration    time.Duration
}

var (
	excludedDirs = map[string]bool{
		"node_modules": true, "vendor": true, ".git": true, "dist": true,
		"coverage": true, ".cursor": true, "bin": true, "tmp": true,
		"build": true, "out": true, ".vscode": true, ".idea": true,
	}

	extToLang = map[string]string{
		".go": "Go", ".ts": "TypeScript", ".tsx": "TypeScript",
		".js": "JavaScript", ".jsx": "JavaScript", ".md": "Markdown",
		".yaml": "YAML", ".yml": "YAML", ".json": "JSON",
		".toml": "TOML", ".css": "CSS", ".html": "HTML",
		".sh": "Shell", ".bat": "Batch", ".ps1": "PowerShell",
		".sql": "SQL", ".proto": "Protocol Buffers",
	}
)

func main() {
	var (
		outputJSON   = flag.Bool("json", false, "Output in JSON format")
		outputFile   = flag.String("output", "statistic.log", "Output file path")
		excludeTests = flag.Bool("no-tests", false, "Exclude test files")
	)
	flag.Parse()

	stats := &ProjectStats{
		Languages: make(map[string]*Stats),
	}
	start := time.Now()

	rootDir := "."
	if flag.NArg() > 0 {
		rootDir = flag.Arg(0)
	}

	filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && info.IsDir() && excludedDirs[filepath.Base(path)] {
				return filepath.SkipDir
			}
			return nil
		}

		if strings.HasPrefix(filepath.Base(path), ".") {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		lang, ok := extToLang[ext]
		if !ok {
			return nil
		}

		isTest := isTestFile(filepath.Base(path), ext)
		if *excludeTests && isTest {
			return nil
		}

		fileStats := analyzeFile(path)
		if fileStats == nil {
			return nil
		}

		if stats.Languages[lang] == nil {
			stats.Languages[lang] = &Stats{}
		}

		s := stats.Languages[lang]
		s.Files++
		s.TotalLines += fileStats.TotalLines
		s.CodeLines += fileStats.CodeLines
		s.CommentLines += fileStats.CommentLines
		s.BlankLines += fileStats.BlankLines

		if isTest {
			s.TestFiles++
			s.TestLines += fileStats.TotalLines
			stats.TestFiles++
			stats.TestLines += fileStats.CodeLines
		}

		// Track Go-specific statistics
		if lang == "Go" {
			if isTest {
				stats.GoTestFiles++
				stats.GoTestLines += fileStats.CodeLines
			} else {
				stats.GoCodeFiles++
				stats.GoCodeLines += fileStats.CodeLines
			}
		}

		stats.TotalFiles++
		stats.TotalLines += fileStats.TotalLines
		if !isTest {
			stats.CodeLines += fileStats.CodeLines
		}

		return nil
	})

	stats.Duration = time.Since(start)

	var report string
	if *outputJSON {
		report = generateJSON(stats)
	} else {
		report = generateText(stats)
	}

	fmt.Println(report)
	os.WriteFile(*outputFile, []byte(report), 0644)
	fmt.Printf("\n✅ Saved to %s (scanned in %v)\n", *outputFile, stats.Duration.Round(time.Millisecond))
}

func isTestFile(name, ext string) bool {
	if ext == ".go" {
		return strings.HasSuffix(name, "_test.go")
	}
	if ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" {
		return strings.Contains(name, ".test.") || strings.Contains(name, ".spec.")
	}
	return false
}

func analyzeFile(path string) *Stats {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	lines := strings.Split(string(data), "\n")
	stats := &Stats{TotalLines: len(lines)}

	inBlockComment := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			stats.BlankLines++
			continue
		}

		isComment := false
		if inBlockComment {
			isComment = true
			if strings.Contains(line, "*/") {
				inBlockComment = false
			}
		} else if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") ||
			strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "--") ||
			strings.Contains(trimmed, "<!--") {
			isComment = true
			if strings.Contains(line, "/*") && !strings.Contains(line, "*/") {
				inBlockComment = true
			}
		}

		if isComment {
			stats.CommentLines++
		} else {
			stats.CodeLines++
		}
	}

	return stats
}

func generateText(stats *ProjectStats) string {
	var sb strings.Builder
	sb.WriteString("═══════════════════════════════════════════════════════════\n")
	sb.WriteString("  📊 Code Statistics\n")
	sb.WriteString("═══════════════════════════════════════════════════════════\n\n")

	sb.WriteString("📈 SUMMARY\n")
	sb.WriteString("───────────────────────────────────────────────────────────\n")
	sb.WriteString(fmt.Sprintf("Files:     %6d\n", stats.TotalFiles))
	sb.WriteString(fmt.Sprintf("Lines:     %6d\n", stats.TotalLines))
	sb.WriteString(fmt.Sprintf("Code:      %6d (%.1f%%)\n",
		stats.CodeLines, float64(stats.CodeLines)/float64(stats.TotalLines)*100))

	// Overall test coverage
	if stats.CodeLines > 0 {
		if stats.TestLines > 0 {
			overallCoverage := float64(stats.TestLines) / float64(stats.CodeLines) * 100
			sb.WriteString(fmt.Sprintf("Tests:     %6d lines (%.1f%% coverage)\n",
				stats.TestLines, overallCoverage))
		} else {
			sb.WriteString(fmt.Sprintf("Tests:     %6d lines (0%% coverage)\n", 0))
		}
	}
	sb.WriteString("\n")

	// Go-specific statistics
	if stats.GoCodeFiles > 0 || stats.GoTestFiles > 0 {
		sb.WriteString("🔵 GO STATISTICS\n")
		sb.WriteString("───────────────────────────────────────────────────────────\n")
		sb.WriteString(fmt.Sprintf("Go Code Files:  %6d files\n", stats.GoCodeFiles))
		sb.WriteString(fmt.Sprintf("Go Code Lines:  %6d lines\n", stats.GoCodeLines))
		sb.WriteString(fmt.Sprintf("Go Test Files:  %6d files\n", stats.GoTestFiles))
		sb.WriteString(fmt.Sprintf("Go Test Lines:  %6d lines\n", stats.GoTestLines))

		// Test coverage metrics
		if stats.GoCodeLines > 0 {
			testCoverage := float64(stats.GoTestLines) / float64(stats.GoCodeLines) * 100
			if stats.GoTestLines > 0 {
				codeRatio := float64(stats.GoCodeLines) / float64(stats.GoTestLines)
				sb.WriteString("\n📊 TEST COVERAGE\n")
				sb.WriteString(fmt.Sprintf("Coverage:         %.1f%% (%.0f test lines per 100 code lines)\n",
					testCoverage, testCoverage))
				sb.WriteString(fmt.Sprintf("Test:Code Ratio:  1:%.2f (1 test line per %.1f code lines)\n",
					codeRatio, codeRatio))
			} else {
				sb.WriteString("\n⚠️  No test files found (0%% coverage)\n")
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("📋 BY LANGUAGE\n")
	sb.WriteString("───────────────────────────────────────────────────────────\n")
	sb.WriteString(fmt.Sprintf("%-20s %8s %10s %10s\n", "Language", "Files", "Lines", "Code"))
	sb.WriteString("───────────────────────────────────────────────────────────\n")

	type langEntry struct {
		name  string
		stats *Stats
	}
	var langs []langEntry
	for name, s := range stats.Languages {
		langs = append(langs, langEntry{name, s})
	}

	sort.Slice(langs, func(i, j int) bool {
		return langs[i].stats.TotalLines > langs[j].stats.TotalLines
	})

	for _, e := range langs {
		// Calculate test coverage for each language
		testCoverage := ""
		if e.stats.CodeLines > 0 && e.stats.TestLines > 0 {
			coverage := float64(e.stats.TestLines) / float64(e.stats.CodeLines) * 100
			testCoverage = fmt.Sprintf(" (%.1f%% test)", coverage)
		} else if e.stats.CodeLines > 0 {
			testCoverage = " (0% test)"
		}
		sb.WriteString(fmt.Sprintf("%-20s %8d %10d %10d%s\n",
			e.name, e.stats.Files, e.stats.TotalLines, e.stats.CodeLines, testCoverage))
	}

	sb.WriteString("───────────────────────────────────────────────────────────\n")
	sb.WriteString(fmt.Sprintf("⏱️  Scanned in %v\n", stats.Duration.Round(time.Millisecond)))

	return sb.String()
}

func generateJSON(stats *ProjectStats) string {
	type goCoverage struct {
		TestCoveragePercent float64 `json:"test_coverage_percent"`
		TestToCodeRatio     float64 `json:"test_to_code_ratio"`
		TestLinesPer100Code float64 `json:"test_lines_per_100_code"`
	}

	type output struct {
		Duration     int64             `json:"scan_duration_ms"`
		TotalFiles   int               `json:"total_files"`
		TotalLines   int               `json:"total_lines"`
		CodeLines    int               `json:"code_lines"`
		TestFiles    int               `json:"test_files"`
		TestLines    int               `json:"test_lines"`
		TestCoverage float64           `json:"test_coverage_percent,omitempty"`
		GoCodeFiles  int               `json:"go_code_files"`
		GoCodeLines  int               `json:"go_code_lines"`
		GoTestFiles  int               `json:"go_test_files"`
		GoTestLines  int               `json:"go_test_lines"`
		GoCoverage   *goCoverage       `json:"go_coverage,omitempty"`
		Languages    map[string]*Stats `json:"languages"`
	}

	out := output{
		Duration:    stats.Duration.Milliseconds(),
		TotalFiles:  stats.TotalFiles,
		TotalLines:  stats.TotalLines,
		CodeLines:   stats.CodeLines,
		TestFiles:   stats.TestFiles,
		TestLines:   stats.TestLines,
		GoCodeFiles: stats.GoCodeFiles,
		GoCodeLines: stats.GoCodeLines,
		GoTestFiles: stats.GoTestFiles,
		GoTestLines: stats.GoTestLines,
		Languages:   stats.Languages,
	}

	// Calculate overall test coverage
	if stats.CodeLines > 0 && stats.TestLines > 0 {
		out.TestCoverage = float64(stats.TestLines) / float64(stats.CodeLines) * 100
	}

	// Calculate Go test coverage
	if stats.GoCodeLines > 0 && stats.GoTestLines > 0 {
		out.GoCoverage = &goCoverage{
			TestCoveragePercent: float64(stats.GoTestLines) / float64(stats.GoCodeLines) * 100,
			TestToCodeRatio:     float64(stats.GoCodeLines) / float64(stats.GoTestLines),
			TestLinesPer100Code: float64(stats.GoTestLines) / float64(stats.GoCodeLines) * 100,
		}
	}

	data, _ := json.MarshalIndent(out, "", "  ")
	return string(data)
}
