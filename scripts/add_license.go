// Copyright (c) 2024-2026 Fluxor Framework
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
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const licenseHeader = `// Copyright (c) 2024-2026 Fluxor Framework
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

`

var (
	excludedDirs = map[string]bool{
		"node_modules": true,
		"vendor":       true,
		".git":         true,
		"dist":         true,
		"coverage":     true,
		".cursor":      true,
		"bin":          true,
		"tmp":          true,
		"build":        true,
		"out":          true,
		".vscode":      true,
		".idea":        true,
	}
)

func main() {
	var (
		dryRun     = flag.Bool("dry-run", false, "Show what would be changed without modifying files")
		excludeTests = flag.Bool("exclude-tests", false, "Exclude test files (_test.go)")
		verbose    = flag.Bool("verbose", false, "Show detailed output")
	)
	flag.Parse()

	rootDir := "."
	if flag.NArg() > 0 {
		rootDir = flag.Arg(0)
	}

	var (
		processed int
		added     int
		skipped   int
		errors    int
	)

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			if excludedDirs[filepath.Base(path)] {
				return filepath.SkipDir
			}
			return nil
		}

		// Only process .go files
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		// Skip test files if requested
		if *excludeTests && strings.HasSuffix(path, "_test.go") {
			return nil
		}

		// Skip hidden files
		if strings.HasPrefix(filepath.Base(path), ".") {
			return nil
		}

		processed++

		// Read file
		content, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("❌ Error reading %s: %v\n", path, err)
			errors++
			return nil
		}

		// Check if license header already exists
		if hasLicenseHeader(string(content)) {
			if *verbose {
				fmt.Printf("⏭️  Skipped (already has license): %s\n", path)
			}
			skipped++
			return nil
		}

		// Add license header
		newContent := addLicenseHeader(string(content))
		if newContent == string(content) {
			if *verbose {
				fmt.Printf("⚠️  Skipped (no package declaration found): %s\n", path)
			}
			skipped++
			return nil
		}

		if *dryRun {
			fmt.Printf("📝 Would add license to: %s\n", path)
			added++
			return nil
		}

		// Write file
		if err := os.WriteFile(path, []byte(newContent), info.Mode()); err != nil {
			fmt.Printf("❌ Error writing %s: %v\n", path, err)
			errors++
			return nil
		}

		fmt.Printf("✅ Added license to: %s\n", path)
		added++
		return nil
	})

	if err != nil {
		fmt.Printf("❌ Error walking directory: %v\n", err)
		os.Exit(1)
	}

	// Summary
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📊 Summary")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Processed: %d files\n", processed)
	fmt.Printf("Added:     %d files\n", added)
	fmt.Printf("Skipped:   %d files\n", skipped)
	fmt.Printf("Errors:    %d files\n", errors)

	if *dryRun {
		fmt.Println("\n💡 This was a dry run. Use without -dry-run to apply changes.")
	}
}

// hasLicenseHeader checks if the file already has a license header
func hasLicenseHeader(content string) bool {
	// Check for copyright notice
	if strings.Contains(content, "Copyright (c) 2024-2026 Fluxor Framework") {
		return true
	}
	// Check for license line
	if strings.Contains(content, "License: Proprietary - All Rights Reserved") {
		return true
	}
	return false
}

// addLicenseHeader adds the license header before the package declaration
func addLicenseHeader(content string) string {
	lines := strings.Split(content, "\n")
	
	// Find package declaration line
	packageIndex := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Skip shebang, blank lines, and comments before package
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#!") {
			continue
		}
		if strings.HasPrefix(trimmed, "package ") {
			packageIndex = i
			break
		}
	}

	// If no package declaration found, return original content
	if packageIndex == -1 {
		return content
	}

	// Build new content
	var result strings.Builder
	result.WriteString(licenseHeader)
	
	// Add remaining lines starting from package declaration
	// (license header already ends with blank line)
	for i := packageIndex; i < len(lines); i++ {
		result.WriteString(lines[i])
		if i < len(lines)-1 {
			result.WriteString("\n")
		}
	}

	return result.String()
}