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
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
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

type FileInfo struct {
	Path      string
	Lines     int
	CodeLines int
	Language  string
	IsTest    bool
	Package   string
}

type PackageStats struct {
	Path      string
	Files     int
	Lines     int
	CodeLines int
	TestFiles int
	TestLines int
	Coverage  float64
}

type ProjectStats struct {
	Languages      map[string]*Stats
	Packages       map[string]*PackageStats
	TopFiles       []FileInfo
	TotalFiles     int
	TotalLines     int
	CodeLines      int
	TestFiles      int
	TestLines      int
	GoCodeFiles    int
	GoCodeLines    int
	GoTestFiles    int
	GoTestLines    int
	GoCoverage     float64
	Complexity     ComplexityStats
	Duration       time.Duration
}

type ComplexityStats struct {
	TotalFunctions int
	AvgFuncLength  float64
	LongFunctions  int // Functions > 50 lines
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
		outputHTML   = flag.Bool("html", false, "Output in HTML format")
		outputMarkdown = flag.Bool("md", false, "Output in Markdown format")
		outputFile   = flag.String("output", "statistic.log", "Output file path")
		excludeTests = flag.Bool("no-tests", false, "Exclude test files")
		includeCoverage = flag.Bool("coverage", true, "Include test coverage from go test")
		topFiles    = flag.Int("top", 10, "Number of top files to show")
	)
	flag.Parse()

	stats := &ProjectStats{
		Languages: make(map[string]*Stats),
		Packages:  make(map[string]*PackageStats),
		TopFiles:  make([]FileInfo, 0),
	}
	start := time.Now()

	rootDir := "."
	if flag.NArg() > 0 {
		rootDir = flag.Arg(0)
	}

	fileInfos := make([]FileInfo, 0)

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

		// Get package path for Go files
		pkgPath := ""
		if lang == "Go" {
			relPath, _ := filepath.Rel(rootDir, path)
			pkgPath = filepath.Dir(relPath)
			if pkgPath == "." {
				pkgPath = "root"
			}
		}

		// Track package statistics
		if pkgPath != "" {
			if stats.Packages[pkgPath] == nil {
				stats.Packages[pkgPath] = &PackageStats{Path: pkgPath}
			}
			pkg := stats.Packages[pkgPath]
			pkg.Files++
			pkg.Lines += fileStats.TotalLines
			pkg.CodeLines += fileStats.CodeLines
			if isTest {
				pkg.TestFiles++
				pkg.TestLines += fileStats.CodeLines
			}
		}

		// Store file info for top files
		fileInfos = append(fileInfos, FileInfo{
			Path:      path,
			Lines:     fileStats.TotalLines,
			CodeLines: fileStats.CodeLines,
			Language:  lang,
			IsTest:    isTest,
			Package:   pkgPath,
		})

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

	// Sort and get top files
	sort.Slice(fileInfos, func(i, j int) bool {
		return fileInfos[i].CodeLines > fileInfos[j].CodeLines
	})
	if len(fileInfos) > *topFiles {
		stats.TopFiles = fileInfos[:*topFiles]
	} else {
		stats.TopFiles = fileInfos
	}

	// Analyze complexity for Go files
	if stats.GoCodeFiles > 0 {
		stats.Complexity = analyzeComplexity(rootDir)
	}

	// Get test coverage if requested
	if *includeCoverage && stats.GoCodeFiles > 0 {
		stats.GoCoverage = getTestCoverage(rootDir)
		// Update package coverage
		updatePackageCoverage(stats, rootDir)
	}

	stats.Duration = time.Since(start)

	// Support multiple output formats
	outputs := []struct {
		format string
		generate func(*ProjectStats) string
		ext string
	}{}

	if *outputJSON {
		outputs = append(outputs, struct {
			format string
			generate func(*ProjectStats) string
			ext string
		}{"JSON", generateJSON, ".json"})
	}
	if *outputHTML {
		outputs = append(outputs, struct {
			format string
			generate func(*ProjectStats) string
			ext string
		}{"HTML", generateHTML, ".html"})
	}
	if *outputMarkdown {
		outputs = append(outputs, struct {
			format string
			generate func(*ProjectStats) string
			ext string
		}{"Markdown", generateMarkdown, ".md"})
	}

	// If no format specified, use text format
	if len(outputs) == 0 {
		report := generateText(stats)
		fmt.Println(report)
		os.WriteFile(*outputFile, []byte(report), 0644)
		fmt.Printf("\n✅ Saved to %s (scanned in %v)\n", *outputFile, stats.Duration.Round(time.Millisecond))
	} else {
		// Generate all requested formats
		baseName := strings.TrimSuffix(*outputFile, filepath.Ext(*outputFile))
		// If outputFile has no extension or is same as baseName, use it as base
		if baseName == *outputFile && *outputFile != "statistic.log" {
			baseName = *outputFile
		} else if baseName == "" || baseName == "statistic.log" {
			baseName = "statistic"
		}

		// Print text format to console first
		fmt.Println(generateText(stats))

		// Then generate and save all requested formats
		for _, out := range outputs {
			report := out.generate(stats)
			filename := baseName + out.ext
			os.WriteFile(filename, []byte(report), 0644)
			fmt.Printf("✅ Saved %s to %s\n", out.format, filename)
		}

		fmt.Printf("\n⏱️  Scanned in %v\n", stats.Duration.Round(time.Millisecond))
	}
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
				if stats.GoCoverage > 0 {
					sb.WriteString(fmt.Sprintf("Go Test Coverage: %.1f%% (from go test -cover)\n", stats.GoCoverage))
				}
			} else {
				sb.WriteString("\n⚠️  No test files found (0%% coverage)\n")
			}
		}
		sb.WriteString("\n")
	}

	// Complexity metrics
	if stats.Complexity.TotalFunctions > 0 {
		sb.WriteString("🔍 COMPLEXITY METRICS\n")
		sb.WriteString("───────────────────────────────────────────────────────────\n")
		sb.WriteString(fmt.Sprintf("Total Functions:     %6d\n", stats.Complexity.TotalFunctions))
		sb.WriteString(fmt.Sprintf("Avg Function Length: %6.1f lines\n", stats.Complexity.AvgFuncLength))
		sb.WriteString(fmt.Sprintf("Long Functions (>50): %5d\n", stats.Complexity.LongFunctions))
		sb.WriteString("\n")
	}

	// Top files
	if len(stats.TopFiles) > 0 {
		sb.WriteString("📄 TOP FILES BY SIZE\n")
		sb.WriteString("───────────────────────────────────────────────────────────\n")
		for i, file := range stats.TopFiles {
			relPath, _ := filepath.Rel(".", file.Path)
			sb.WriteString(fmt.Sprintf("%2d. %-50s %6d lines (%s)\n",
				i+1, relPath, file.CodeLines, file.Language))
		}
		sb.WriteString("\n")
	}

	// Package statistics
	if len(stats.Packages) > 0 {
		sb.WriteString("📦 TOP PACKAGES\n")
		sb.WriteString("───────────────────────────────────────────────────────────\n")
		type pkgEntry struct {
			path  string
			stats *PackageStats
		}
		var pkgs []pkgEntry
		for path, s := range stats.Packages {
			pkgs = append(pkgs, pkgEntry{path, s})
		}
		sort.Slice(pkgs, func(i, j int) bool {
			return pkgs[i].stats.CodeLines > pkgs[j].stats.CodeLines
		})

		topPkgs := 10
		if len(pkgs) < topPkgs {
			topPkgs = len(pkgs)
		}
		for i := 0; i < topPkgs; i++ {
			pkg := pkgs[i]
			coverageStr := ""
			if pkg.stats.Coverage > 0 {
				coverageStr = fmt.Sprintf(" (%.1f%% coverage)", pkg.stats.Coverage)
			}
			sb.WriteString(fmt.Sprintf("%-40s %6d lines, %3d files%s\n",
				pkg.path, pkg.stats.CodeLines, pkg.stats.Files, coverageStr))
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

func analyzeComplexity(rootDir string) ComplexityStats {
	stats := ComplexityStats{}
	totalLength := 0
	functionCount := 0

	filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && info.IsDir() && excludedDirs[filepath.Base(path)] {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(data), "\n")
		inFunc := false
		funcStart := 0
		braceCount := 0

		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "func ") {
				inFunc = true
				funcStart = i
				braceCount = 0
			}
			if inFunc {
				braceCount += strings.Count(line, "{") - strings.Count(line, "}")
				if braceCount == 0 && funcStart < i {
					funcLength := i - funcStart + 1
					if funcLength > 0 {
						totalLength += funcLength
						functionCount++
						if funcLength > 50 {
							stats.LongFunctions++
						}
					}
					inFunc = false
				}
			}
		}
		return nil
	})

	stats.TotalFunctions = functionCount
	if functionCount > 0 {
		stats.AvgFuncLength = float64(totalLength) / float64(functionCount)
	}

	return stats
}

func getTestCoverage(rootDir string) float64 {
	cmd := exec.Command("go", "test", "-coverprofile=/tmp/coverage.out", "./...")
	cmd.Dir = rootDir
	cmd.Run() // Ignore errors, coverage might not be available

	cmd = exec.Command("go", "tool", "cover", "-func=/tmp/coverage.out")
	cmd.Dir = rootDir
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "total:") {
			parts := strings.Fields(line)
			for i, part := range parts {
				if part == "total:" && i+1 < len(parts) {
					coverageStr := strings.TrimSuffix(parts[i+1], "%")
					coverage, err := strconv.ParseFloat(coverageStr, 64)
					if err == nil {
						return coverage
					}
				}
			}
		}
	}
	return 0
}

func updatePackageCoverage(stats *ProjectStats, rootDir string) {
	cmd := exec.Command("go", "test", "-coverprofile=/tmp/coverage.out", "./...")
	cmd.Dir = rootDir
	cmd.Run()

	cmd = exec.Command("go", "tool", "cover", "-func=/tmp/coverage.out")
	cmd.Dir = rootDir
	output, err := cmd.Output()
	if err != nil {
		return
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, ":") && strings.Contains(line, "%") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				pkgPath := parts[0]
				coverageStr := strings.TrimSuffix(parts[len(parts)-1], "%")
				coverage, err := strconv.ParseFloat(coverageStr, 64)
				if err == nil {
					// Match package path
					for pkg, pkgStats := range stats.Packages {
						if strings.Contains(pkgPath, pkg) || strings.Contains(pkg, pkgPath) {
							pkgStats.Coverage = coverage
						}
					}
				}
			}
		}
	}
}

func generateMarkdown(stats *ProjectStats) string {
	var sb strings.Builder
	sb.WriteString("# 📊 Code Statistics\n\n")
	sb.WriteString(fmt.Sprintf("**Generated:** %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	sb.WriteString("## 📈 Summary\n\n")
	sb.WriteString(fmt.Sprintf("- **Files:** %d\n", stats.TotalFiles))
	sb.WriteString(fmt.Sprintf("- **Lines:** %d\n", stats.TotalLines))
	sb.WriteString(fmt.Sprintf("- **Code:** %d (%.1f%%)\n", stats.CodeLines, float64(stats.CodeLines)/float64(stats.TotalLines)*100))
	if stats.GoCoverage > 0 {
		sb.WriteString(fmt.Sprintf("- **Test Coverage:** %.1f%%\n", stats.GoCoverage))
	}
	sb.WriteString("\n")

	if stats.GoCodeFiles > 0 {
		sb.WriteString("## 🔵 Go Statistics\n\n")
		sb.WriteString(fmt.Sprintf("- **Code Files:** %d\n", stats.GoCodeFiles))
		sb.WriteString(fmt.Sprintf("- **Code Lines:** %d\n", stats.GoCodeLines))
		sb.WriteString(fmt.Sprintf("- **Test Files:** %d\n", stats.GoTestFiles))
		sb.WriteString(fmt.Sprintf("- **Test Lines:** %d\n", stats.GoTestLines))
		if stats.GoCodeLines > 0 {
			testCoverage := float64(stats.GoTestLines) / float64(stats.GoCodeLines) * 100
			sb.WriteString(fmt.Sprintf("- **Test:Code Ratio:** 1:%.2f\n", float64(stats.GoCodeLines)/float64(stats.GoTestLines)))
			sb.WriteString(fmt.Sprintf("- **Coverage:** %.1f%%\n", testCoverage))
		}
		sb.WriteString("\n")
	}

	if stats.Complexity.TotalFunctions > 0 {
		sb.WriteString("## 🔍 Complexity Metrics\n\n")
		sb.WriteString(fmt.Sprintf("- **Total Functions:** %d\n", stats.Complexity.TotalFunctions))
		sb.WriteString(fmt.Sprintf("- **Avg Function Length:** %.1f lines\n", stats.Complexity.AvgFuncLength))
		sb.WriteString(fmt.Sprintf("- **Long Functions (>50 lines):** %d\n", stats.Complexity.LongFunctions))
		sb.WriteString("\n")
	}

	if len(stats.TopFiles) > 0 {
		sb.WriteString("## 📄 Top Files by Size\n\n")
		sb.WriteString("| File | Lines | Code | Language |\n")
		sb.WriteString("|------|-------|------|----------|\n")
		for _, file := range stats.TopFiles {
			relPath, _ := filepath.Rel(".", file.Path)
			sb.WriteString(fmt.Sprintf("| %s | %d | %d | %s |\n", relPath, file.Lines, file.CodeLines, file.Language))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## 📋 By Language\n\n")
	sb.WriteString("| Language | Files | Lines | Code |\n")
	sb.WriteString("|----------|-------|-------|------|\n")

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
		testCoverage := ""
		if e.stats.CodeLines > 0 && e.stats.TestLines > 0 {
			coverage := float64(e.stats.TestLines) / float64(e.stats.CodeLines) * 100
			testCoverage = fmt.Sprintf(" (%.1f%% test)", coverage)
		}
		sb.WriteString(fmt.Sprintf("| %s | %d | %d | %d%s |\n",
			e.name, e.stats.Files, e.stats.TotalLines, e.stats.CodeLines, testCoverage))
	}

	sb.WriteString(fmt.Sprintf("\n⏱️  Scanned in %v\n", stats.Duration.Round(time.Millisecond)))
	return sb.String()
}

func generateHTML(stats *ProjectStats) string {
	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html>\n<html><head><title>Code Statistics</title>")
	sb.WriteString("<style>body{font-family:monospace;margin:20px;}table{border-collapse:collapse;width:100%;}th,td{border:1px solid #ddd;padding:8px;text-align:left;}th{background-color:#4CAF50;color:white;}</style></head><body>")
	sb.WriteString("<h1>📊 Code Statistics</h1>")
	sb.WriteString(fmt.Sprintf("<p><strong>Generated:</strong> %s</p>", time.Now().Format("2006-01-02 15:04:05")))

	sb.WriteString("<h2>📈 Summary</h2>")
	sb.WriteString(fmt.Sprintf("<p>Files: %d | Lines: %d | Code: %d (%.1f%%)</p>",
		stats.TotalFiles, stats.TotalLines, stats.CodeLines, float64(stats.CodeLines)/float64(stats.TotalLines)*100))

	if stats.GoCodeFiles > 0 {
		sb.WriteString("<h2>🔵 Go Statistics</h2>")
		sb.WriteString(fmt.Sprintf("<p>Code Files: %d | Code Lines: %d | Test Files: %d | Test Lines: %d</p>",
			stats.GoCodeFiles, stats.GoCodeLines, stats.GoTestFiles, stats.GoTestLines))
		if stats.GoCoverage > 0 {
			sb.WriteString(fmt.Sprintf("<p><strong>Test Coverage: %.1f%%</strong></p>", stats.GoCoverage))
		}
	}

	sb.WriteString("<h2>📋 By Language</h2>")
	sb.WriteString("<table><tr><th>Language</th><th>Files</th><th>Lines</th><th>Code</th></tr>")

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
		sb.WriteString(fmt.Sprintf("<tr><td>%s</td><td>%d</td><td>%d</td><td>%d</td></tr>",
			e.name, e.stats.Files, e.stats.TotalLines, e.stats.CodeLines))
	}
	sb.WriteString("</table>")

	sb.WriteString(fmt.Sprintf("<p><em>Scanned in %v</em></p>", stats.Duration.Round(time.Millisecond)))
	sb.WriteString("</body></html>")
	return sb.String()
}
