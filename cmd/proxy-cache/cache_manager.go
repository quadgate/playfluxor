package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CacheWarmer preloads packages into the cache
type CacheWarmer struct {
	proxyURL string
	packages []string
	parallel int
	verbose  bool
}

// NewCacheWarmer creates a new cache warmer
func NewCacheWarmer(proxyURL string, parallel int, verbose bool) *CacheWarmer {
	return &CacheWarmer{
		proxyURL: proxyURL,
		packages: []string{},
		parallel: parallel,
		verbose:  verbose,
	}
}

// AddPackage adds a package to warm
func (cw *CacheWarmer) AddPackage(pkg string) {
	cw.packages = append(cw.packages, pkg)
}

// AddPackagesFromFile reads packages from a file
func (cw *CacheWarmer) AddPackagesFromFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			cw.AddPackage(line)
		}
	}

	return nil
}

// Warm preloads all packages into the cache
func (cw *CacheWarmer) Warm(ctx context.Context) error {
	if len(cw.packages) == 0 {
		return fmt.Errorf("no packages to warm")
	}

	log.Printf("Warming cache with %d packages (parallel=%d)...", len(cw.packages), cw.parallel)

	// Create worker pool
	pkgChan := make(chan string, len(cw.packages))
	errChan := make(chan error, len(cw.packages))

	// Start workers
	for i := 0; i < cw.parallel; i++ {
		go cw.worker(ctx, pkgChan, errChan)
	}

	// Send packages
	go func() {
		for _, pkg := range cw.packages {
			select {
			case pkgChan <- pkg:
			case <-ctx.Done():
				return
			}
		}
		close(pkgChan)
	}()

	// Wait for completion
	var errs []error
	completed := 0
	for completed < len(cw.packages) {
		select {
		case err := <-errChan:
			if err != nil {
				errs = append(errs, err)
			}
			completed++
			if cw.verbose {
				log.Printf("Progress: %d/%d", completed, len(cw.packages))
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	if len(errs) > 0 {
		log.Printf("Warnings: %d errors occurred during warming", len(errs))
		for _, err := range errs {
			log.Printf("  - %v", err)
		}
	}

	log.Printf("Cache warming complete!")
	return nil
}

// worker processes packages
func (cw *CacheWarmer) worker(ctx context.Context, pkgChan chan string, errChan chan error) {
	client := &http.Client{Timeout: 30 * time.Second}

	for pkg := range pkgChan {
		select {
		case <-ctx.Done():
			return
		default:
		}

		url := cw.proxyURL + pkg
		if cw.verbose {
			log.Printf("Fetching: %s", pkg)
		}

		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			errChan <- fmt.Errorf("failed to create request for %s: %w", pkg, err)
			continue
		}

		resp, err := client.Do(req)
		if err != nil {
			errChan <- fmt.Errorf("failed to fetch %s: %w", pkg, err)
			continue
		}

		// Discard body
		io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			errChan <- fmt.Errorf("failed to fetch %s: status %d", pkg, resp.StatusCode)
			continue
		}

		errChan <- nil
	}
}

// CacheExporter exports cache metadata
func ExportCacheMetadata(cacheDir string, outputFile string) error {
	dc := NewDiskCache(cacheDir, 1024*1024*1024*10)
	stats := dc.Stats()

	output := fmt.Sprintf(`Cache Metadata
==============
Directory:      %s
Total Size:     %d bytes (%.2f GB)
File Count:     %d
Usage:          %.2f%%
Last Cleanup:   %s
Cleanup Interval: %v

`, cacheDir, stats["total_size"], float64(stats["total_size"].(int64))/1024/1024/1024,
		stats["file_count"], stats["usage_percent"], stats["last_cleanup"], stats["cleanup_every"])

	if outputFile == "" {
		fmt.Print(output)
		return nil
	}

	// Use restrictive permissions (0600) to prevent unauthorized access
	return os.WriteFile(outputFile, []byte(output), 0600)
}

// PurgeCacheByAge removes files older than specified age
func PurgeCacheByAge(cacheDir string, maxAge time.Duration) error {
	log.Printf("Purging cache files older than %v...", maxAge)

	removed := 0
	err := filepath.Walk(cacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || path == cacheDir {
			return nil
		}

		age := time.Since(info.ModTime())
		if age > maxAge {
			if err := os.Remove(path); err != nil {
				log.Printf("Failed to remove %s: %v", path, err)
				return nil
			}
			removed++
		}

		return nil
	})

	log.Printf("Purged %d files", removed)
	return err
}

// PurgeCacheBySize removes oldest files until size threshold is met
func PurgeCacheBySize(cacheDir string, targetSize int64) error {
	log.Printf("Purging cache to target size: %.2f GB...", float64(targetSize)/1024/1024/1024)

	dc := NewDiskCache(cacheDir, targetSize)

	currentSize := dc.Size()
	if currentSize <= targetSize {
		log.Printf("Cache size already under target: %.2f GB", float64(currentSize)/1024/1024/1024)
		return nil
	}

	toRemove := currentSize - targetSize
	removed := 0

	filepath.Walk(cacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || path == cacheDir {
			return nil
		}

		if toRemove <= 0 {
			return filepath.SkipDir
		}

		if err := os.Remove(path); err != nil {
			return nil
		}

		toRemove -= info.Size()
		removed++
		return nil
	})

	log.Printf("Purged %d files, freed %.2f GB", removed, float64(currentSize-dc.Size())/1024/1024/1024)
	return nil
}
