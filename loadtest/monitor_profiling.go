package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// MetricsSnapshot represents a single metrics snapshot
type MetricsSnapshot struct {
	Timestamp       time.Time `json:"timestamp"`
	Phase           string    `json:"phase"`
	Goroutines      int       `json:"goroutines"`
	MemoryAlloc     uint64    `json:"memoryAlloc"`
	MemoryTotalAlloc uint64   `json:"memoryTotalAlloc"`
	MemorySys       uint64    `json:"memorySys"`
	QueueUtil       float64   `json:"queueUtil"`
	QueueCapacity   int       `json:"queueCapacity"`
	QueuedRequests  int64     `json:"queuedRequests"`
	CCU             int       `json:"ccu"`
	CCUUtil         float64   `json:"ccuUtil"`
	IOActive        int       `json:"ioActive"`
	CPUActive       int       `json:"cpuActive"`
	MixedActive     int       `json:"mixedActive"`
	Bottlenecks     []Bottleneck `json:"bottlenecks"`
	AllocRate       float64   `json:"allocRate"`
	GCRate          float64   `json:"gcRate"`
	NumGC           uint32    `json:"numGC"`
}

// Bottleneck represents a detected bottleneck
type Bottleneck struct {
	Type          string `json:"type"`
	Severity      string `json:"severity"`
	Description   string `json:"description"`
	Recommendation string `json:"recommendation,omitempty"`
}

// PhaseStats represents statistics for a monitoring phase
type PhaseStats struct {
	Duration      string    `json:"duration"`
	Samples       int       `json:"samples"`
	StartTime     time.Time `json:"startTime"`
	EndTime       time.Time `json:"endTime"`
	AvgGoroutines float64   `json:"avgGoroutines"`
	MaxGoroutines int       `json:"maxGoroutines"`
	MinGoroutines int       `json:"minGoroutines"`
	AvgMemoryAlloc float64  `json:"avgMemoryAlloc"`
	MaxMemoryAlloc uint64   `json:"maxMemoryAlloc"`
	MinMemoryAlloc uint64   `json:"minMemoryAlloc"`
	AvgQueueUtil  float64   `json:"avgQueueUtil"`
	MaxQueueUtil  float64   `json:"maxQueueUtil"`
	FinalGoroutines int     `json:"finalGoroutines"`
	FinalMemoryAlloc uint64 `json:"finalMemoryAlloc"`
	FinalQueueUtil  float64 `json:"finalQueueUtil"`
	FinalCCU        int     `json:"finalCCU"`
	FinalCCUUtil    float64 `json:"finalCCUUtil"`
}

// Anomaly represents a detected anomaly
type Anomaly struct {
	Type        string  `json:"type"`
	Severity    string  `json:"severity"`
	Description string  `json:"description"`
	Baseline    float64 `json:"baseline,omitempty"`
	Recovery    float64 `json:"recovery,omitempty"`
	Threshold   float64 `json:"threshold,omitempty"`
	Difference  float64 `json:"difference,omitempty"`
	PercentDiff float64 `json:"percentDiff,omitempty"`
}

// MonitoringReport represents the complete monitoring report
type MonitoringReport struct {
	Baseline  PhaseStats   `json:"baseline"`
	Load      PhaseStats   `json:"load"`
	Recovery  PhaseStats   `json:"recovery"`
	Anomalies []Anomaly    `json:"anomalies"`
	Summary   SummaryStats `json:"summary"`
}

// SummaryStats represents summary statistics
type SummaryStats struct {
	Status         string   `json:"status"`
	Issues         int      `json:"issues"`
	Recommendations []string `json:"recommendations"`
}

// MonitorConfig holds monitoring configuration
type MonitorConfig struct {
	ServerURL      string
	Phase          string
	Duration       time.Duration
	Interval       time.Duration
	OutputFile     string
	AnalyzeFiles   []string
	SkipProfiling  bool // Skip profiling metrics collection
}

var (
	config MonitorConfig
)

// Flag variables
var (
	flagServerURL     = flag.String("server", "http://localhost:8080", "Server URL")
	flagPhase         = flag.String("phase", "", "Monitoring phase: baseline, load, recovery, or analyze")
	flagDuration      = flag.Duration("duration", 30*time.Second, "Duration to collect metrics")
	flagInterval      = flag.Duration("interval", 1*time.Second, "Collection interval")
	flagOutputFile    = flag.String("output", "", "Output file path")
	flagSkipProfiling = flag.Bool("skip-profiling", false, "Skip profiling metrics (IO/CPU/Mixed workers, bottlenecks)")
	flagAnalyzeFiles  = flag.String("analyze", "", "Comma-separated list of JSON files to analyze (baseline,load,recovery)")
)

func main() {
	flag.Parse()

	// Set config from flags
	config.ServerURL = *flagServerURL
	config.Phase = *flagPhase
	config.Duration = *flagDuration
	config.Interval = *flagInterval
	config.OutputFile = *flagOutputFile
	config.SkipProfiling = *flagSkipProfiling

	if *flagAnalyzeFiles != "" {
		// Analyze mode
		files := parseFiles(*flagAnalyzeFiles)
		if len(files) < 2 {
			fmt.Fprintf(os.Stderr, "Error: Need at least baseline and recovery files for analysis\n")
			os.Exit(1)
		}
		
		report, err := analyzeMetrics(files)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error analyzing metrics: %v\n", err)
			os.Exit(1)
		}
		
		output := config.OutputFile
		if output == "" {
			output = "monitoring_report.json"
		}
		
		if err := saveReport(report, output); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving report: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Report saved to %s\n", output)
		printSummary(report)
		return
	}

	// Collection mode
	if config.Phase == "" {
		fmt.Fprintf(os.Stderr, "Error: -phase is required (baseline, load, or recovery)\n")
		flag.Usage()
		os.Exit(1)
	}

	if config.OutputFile == "" {
		config.OutputFile = fmt.Sprintf("%s.json", config.Phase)
	}

	fmt.Printf("Starting %s phase monitoring...\n", config.Phase)
	fmt.Printf("Server: %s\n", config.ServerURL)
	fmt.Printf("Duration: %v\n", config.Duration)
	fmt.Printf("Interval: %v\n", config.Interval)
	fmt.Printf("Output: %s\n", config.OutputFile)
	if config.SkipProfiling {
		fmt.Printf("Profiling metrics: SKIPPED (basic metrics only)\n")
	} else {
		fmt.Printf("Profiling metrics: ENABLED\n")
	}
	fmt.Println()

	snapshots := collectMetrics(config.Phase, config.Duration, config.Interval)
	
	if err := saveSnapshots(snapshots, config.OutputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving snapshots: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nCollected %d snapshots, saved to %s\n", len(snapshots), config.OutputFile)
}

func parseFiles(filesStr string) map[string]string {
	files := make(map[string]string)
	parts := splitComma(filesStr)
	for _, part := range parts {
		// Try to infer phase from filename
		if contains(part, "baseline") {
			files["baseline"] = part
		} else if contains(part, "load") {
			files["load"] = part
		} else if contains(part, "recovery") {
			files["recovery"] = part
		}
	}
	
	// If not inferred, assign in order
	if len(files) < len(parts) {
		keys := []string{"baseline", "load", "recovery"}
		idx := 0
		for _, part := range parts {
			if _, exists := files[part]; !exists {
				if idx < len(keys) {
					files[keys[idx]] = part
					idx++
				}
			}
		}
	}
	
	return files
}

func splitComma(s string) []string {
	var result []string
	start := 0
	for i, c := range s {
		if c == ',' {
			if i > start {
				result = append(result, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		result = append(result, s[start:])
	}
	return result
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || 
		s[len(s)-len(substr):] == substr || 
		indexOf(s, substr) >= 0)))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func collectMetrics(phase string, duration, interval time.Duration) []MetricsSnapshot {
	var snapshots []MetricsSnapshot
	startTime := time.Now()
	endTime := startTime.Add(duration)
	
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	
	fmt.Printf("Collecting metrics (phase: %s)...\n", phase)
	
	// Initial collection
	snapshot := fetchMetrics(phase)
	if snapshot != nil {
		snapshots = append(snapshots, *snapshot)
		fmt.Printf("[%s] Goroutines: %d, Memory: %d bytes, Queue: %.2f%%, CCU: %d\n",
			time.Now().Format("15:04:05"),
			snapshot.Goroutines,
			snapshot.MemoryAlloc,
			snapshot.QueueUtil,
			snapshot.CCU)
	}
	
	for {
		select {
		case <-ticker.C:
			snapshot := fetchMetrics(phase)
			if snapshot != nil {
				snapshots = append(snapshots, *snapshot)
				fmt.Printf("[%s] Goroutines: %d, Memory: %d bytes, Queue: %.2f%%, CCU: %d\n",
					time.Now().Format("15:04:05"),
					snapshot.Goroutines,
					snapshot.MemoryAlloc,
					snapshot.QueueUtil,
					snapshot.CCU)
			}
			
			if time.Now().After(endTime) {
				return snapshots
			}
		}
	}
}

func fetchMetrics(phase string) *MetricsSnapshot {
	// Fetch comprehensive metrics from dashboard API
	url := fmt.Sprintf("%s/api/dashboard/metrics", config.ServerURL)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching metrics: %v\n", err)
		return nil
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Error: HTTP %d\n", resp.StatusCode)
		return nil
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading response: %v\n", err)
		return nil
	}
	
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing JSON: %v\n", err)
		return nil
	}
	
	snapshot := &MetricsSnapshot{
		Timestamp: time.Now(),
		Phase:     phase,
	}
	
	// Extract runtime metrics
	if runtime, ok := data["runtime"].(map[string]interface{}); ok {
		if g, ok := runtime["goroutines"].(float64); ok {
			snapshot.Goroutines = int(g)
		}
		if alloc, ok := runtime["alloc"].(float64); ok {
			snapshot.MemoryAlloc = uint64(alloc)
		}
		if totalAlloc, ok := runtime["totalAlloc"].(float64); ok {
			snapshot.MemoryTotalAlloc = uint64(totalAlloc)
		}
		if sys, ok := runtime["sys"].(float64); ok {
			snapshot.MemorySys = uint64(sys)
		}
		if allocRate, ok := runtime["allocRate"].(float64); ok {
			snapshot.AllocRate = allocRate
		}
		if gcRate, ok := runtime["gcRate"].(float64); ok {
			snapshot.GCRate = gcRate
		}
		if numGC, ok := runtime["numGC"].(float64); ok {
			snapshot.NumGC = uint32(numGC)
		}
	}
	
	// Extract HTTP server metrics (use first server)
	if servers, ok := data["httpServers"].([]interface{}); ok && len(servers) > 0 {
		if server, ok := servers[0].(map[string]interface{}); ok {
			if queueUtil, ok := server["queueUtilization"].(float64); ok {
				snapshot.QueueUtil = queueUtil
			}
			if queueCap, ok := server["queueCapacity"].(float64); ok {
				snapshot.QueueCapacity = int(queueCap)
			}
			if queued, ok := server["queuedRequests"].(float64); ok {
				snapshot.QueuedRequests = int64(queued)
			}
			if ccu, ok := server["currentCCU"].(float64); ok {
				snapshot.CCU = int(ccu)
			}
			if ccuUtil, ok := server["ccuUtilization"].(float64); ok {
				snapshot.CCUUtil = ccuUtil
			}
		}
	}
	
	// Extract profiling metrics (skip if flag is set)
	if !config.SkipProfiling {
		if profiling, ok := data["profiling"].(map[string]interface{}); ok {
			if wc, ok := profiling["workClassification"].(map[string]interface{}); ok {
				if io, ok := wc["ioBound"].(map[string]interface{}); ok {
					if active, ok := io["activeWorkers"].(float64); ok {
						snapshot.IOActive = int(active)
					}
				}
				if cpu, ok := wc["cpuBound"].(map[string]interface{}); ok {
					if active, ok := cpu["activeWorkers"].(float64); ok {
						snapshot.CPUActive = int(active)
					}
				}
				if mixed, ok := wc["mixed"].(map[string]interface{}); ok {
					if active, ok := mixed["activeWorkers"].(float64); ok {
						snapshot.MixedActive = int(active)
					}
				}
			}
			
			if bottlenecks, ok := profiling["bottlenecks"].([]interface{}); ok {
				for _, b := range bottlenecks {
					if bMap, ok := b.(map[string]interface{}); ok {
						bottleneck := Bottleneck{}
						if t, ok := bMap["type"].(string); ok {
							bottleneck.Type = t
						}
						if s, ok := bMap["severity"].(string); ok {
							bottleneck.Severity = s
						}
						if d, ok := bMap["description"].(string); ok {
							bottleneck.Description = d
						}
						if r, ok := bMap["recommendation"].(string); ok {
							bottleneck.Recommendation = r
						}
						snapshot.Bottlenecks = append(snapshot.Bottlenecks, bottleneck)
					}
				}
			}
		}
	}
	
	return snapshot
}

func saveSnapshots(snapshots []MetricsSnapshot, filename string) error {
	data, err := json.MarshalIndent(snapshots, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func loadSnapshots(filename string) ([]MetricsSnapshot, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	
	var snapshots []MetricsSnapshot
	if err := json.Unmarshal(data, &snapshots); err != nil {
		return nil, err
	}
	
	return snapshots, nil
}

func calculatePhaseStats(snapshots []MetricsSnapshot) PhaseStats {
	if len(snapshots) == 0 {
		return PhaseStats{}
	}
	
	stats := PhaseStats{
		Samples:       len(snapshots),
		StartTime:     snapshots[0].Timestamp,
		EndTime:       snapshots[len(snapshots)-1].Timestamp,
		MinGoroutines: snapshots[0].Goroutines,
		MinMemoryAlloc: snapshots[0].MemoryAlloc,
	}
	
	var sumGoroutines float64
	var sumMemoryAlloc float64
	var sumQueueUtil float64
	
	for _, s := range snapshots {
		sumGoroutines += float64(s.Goroutines)
		sumMemoryAlloc += float64(s.MemoryAlloc)
		sumQueueUtil += s.QueueUtil
		
		if s.Goroutines > stats.MaxGoroutines {
			stats.MaxGoroutines = s.Goroutines
		}
		if s.Goroutines < stats.MinGoroutines {
			stats.MinGoroutines = s.Goroutines
		}
		if s.MemoryAlloc > stats.MaxMemoryAlloc {
			stats.MaxMemoryAlloc = s.MemoryAlloc
		}
		if s.MemoryAlloc < stats.MinMemoryAlloc {
			stats.MinMemoryAlloc = s.MemoryAlloc
		}
		if s.QueueUtil > stats.MaxQueueUtil {
			stats.MaxQueueUtil = s.QueueUtil
		}
	}
	
	stats.AvgGoroutines = sumGoroutines / float64(len(snapshots))
	stats.AvgMemoryAlloc = sumMemoryAlloc / float64(len(snapshots))
	stats.AvgQueueUtil = sumQueueUtil / float64(len(snapshots))
	
	// Final values from last snapshot
	last := snapshots[len(snapshots)-1]
	stats.FinalGoroutines = last.Goroutines
	stats.FinalMemoryAlloc = last.MemoryAlloc
	stats.FinalQueueUtil = last.QueueUtil
	stats.FinalCCU = last.CCU
	stats.FinalCCUUtil = last.CCUUtil
	
	stats.Duration = stats.EndTime.Sub(stats.StartTime).String()
	
	return stats
}

func analyzeMetrics(files map[string]string) (*MonitoringReport, error) {
	report := &MonitoringReport{
		Anomalies: []Anomaly{},
	}
	
	// Load baseline
	if baselineFile, ok := files["baseline"]; ok {
		baseline, err := loadSnapshots(baselineFile)
		if err != nil {
			return nil, fmt.Errorf("error loading baseline: %w", err)
		}
		report.Baseline = calculatePhaseStats(baseline)
	}
	
	// Load load phase
	if loadFile, ok := files["load"]; ok {
		load, err := loadSnapshots(loadFile)
		if err != nil {
			return nil, fmt.Errorf("error loading load phase: %w", err)
		}
		report.Load = calculatePhaseStats(load)
	}
	
	// Load recovery
	if recoveryFile, ok := files["recovery"]; ok {
		recovery, err := loadSnapshots(recoveryFile)
		if err != nil {
			return nil, fmt.Errorf("error loading recovery: %w", err)
		}
		report.Recovery = calculatePhaseStats(recovery)
	}
	
	// Detect anomalies
	detectAnomalies(report)
	
	// Generate summary
	generateSummary(report)
	
	return report, nil
}

func detectAnomalies(report *MonitoringReport) {
	baseline := report.Baseline
	recovery := report.Recovery
	
	if baseline.Samples == 0 || recovery.Samples == 0 {
		return
	}
	
	// Goroutine leak detection
	baselineGoroutines := baseline.AvgGoroutines
	recoveryGoroutines := float64(recovery.FinalGoroutines)
	goroutineThreshold := baselineGoroutines * 1.10 // 10% increase
	
	if recoveryGoroutines > goroutineThreshold {
		diff := recoveryGoroutines - baselineGoroutines
		percentDiff := (diff / baselineGoroutines) * 100.0
		
		severity := "low"
		if percentDiff > 20 {
			severity = "high"
		} else if percentDiff > 10 {
			severity = "medium"
		}
		
		report.Anomalies = append(report.Anomalies, Anomaly{
			Type:        "goroutine_leak",
			Severity:    severity,
			Description: fmt.Sprintf("Goroutine count increased by %.0f (+%.1f%%) from baseline", diff, percentDiff),
			Baseline:    baselineGoroutines,
			Recovery:    recoveryGoroutines,
			Threshold:   goroutineThreshold,
			Difference:  diff,
			PercentDiff: percentDiff,
		})
	}
	
	// Memory leak detection
	baselineMemory := baseline.AvgMemoryAlloc
	recoveryMemory := float64(recovery.FinalMemoryAlloc)
	memoryThreshold := baselineMemory * 1.20 // 20% increase
	
	if recoveryMemory > memoryThreshold {
		diff := recoveryMemory - baselineMemory
		percentDiff := (diff / baselineMemory) * 100.0
		
		severity := "low"
		if percentDiff > 50 {
			severity = "high"
		} else if percentDiff > 30 {
			severity = "medium"
		}
		
		report.Anomalies = append(report.Anomalies, Anomaly{
			Type:        "memory_leak",
			Severity:    severity,
			Description: fmt.Sprintf("Memory allocation increased by %.0f bytes (+%.1f%%) from baseline", diff, percentDiff),
			Baseline:    baselineMemory,
			Recovery:    recoveryMemory,
			Threshold:   memoryThreshold,
			Difference:  diff,
			PercentDiff: percentDiff,
		})
	}
	
	// Queue not idle
	if recovery.FinalQueueUtil > 0.1 {
		report.Anomalies = append(report.Anomalies, Anomaly{
			Type:        "queue_not_idle",
			Severity:    "medium",
			Description: fmt.Sprintf("Queue utilization not idle: %.2f%%", recovery.FinalQueueUtil),
			Recovery:    recovery.FinalQueueUtil,
		})
	}
	
	// CCU not idle
	if recovery.FinalCCU > 0 {
		report.Anomalies = append(report.Anomalies, Anomaly{
			Type:        "ccu_not_idle",
			Severity:    "low",
			Description: fmt.Sprintf("CCU not idle: %d active connections", recovery.FinalCCU),
			Recovery:    float64(recovery.FinalCCU),
		})
	}
}

func generateSummary(report *MonitoringReport) {
	summary := &report.Summary
	summary.Issues = len(report.Anomalies)
	
	if summary.Issues == 0 {
		summary.Status = "healthy"
		summary.Recommendations = []string{"No anomalies detected. System recovered to baseline state."}
	} else {
		critical := 0
		high := 0
		for _, a := range report.Anomalies {
			if a.Severity == "critical" {
				critical++
			} else if a.Severity == "high" {
				high++
			}
		}
		
		if critical > 0 {
			summary.Status = "critical"
		} else if high > 0 {
			summary.Status = "warning"
		} else {
			summary.Status = "info"
		}
		
		// Generate recommendations
		for _, a := range report.Anomalies {
			switch a.Type {
			case "goroutine_leak":
				summary.Recommendations = append(summary.Recommendations,
					fmt.Sprintf("Investigate goroutine leak: %.0f goroutines not released", a.Difference))
			case "memory_leak":
				summary.Recommendations = append(summary.Recommendations,
					fmt.Sprintf("Investigate memory leak: %.0f bytes not released", a.Difference))
			case "queue_not_idle":
				summary.Recommendations = append(summary.Recommendations,
					"Queue not returning to idle state - check for stuck requests")
			case "ccu_not_idle":
				summary.Recommendations = append(summary.Recommendations,
					"CCU not returning to zero - check for connection leaks")
			}
		}
	}
}

func saveReport(report *MonitoringReport, filename string) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func printSummary(report *MonitoringReport) {
	fmt.Println("\n=== Monitoring Report Summary ===")
	fmt.Printf("Status: %s\n", report.Summary.Status)
	fmt.Printf("Issues detected: %d\n", report.Summary.Issues)
	
	if len(report.Anomalies) > 0 {
		fmt.Println("\nAnomalies:")
		for i, a := range report.Anomalies {
			fmt.Printf("  %d. [%s] %s: %s\n", i+1, a.Severity, a.Type, a.Description)
		}
	}
	
	if len(report.Summary.Recommendations) > 0 {
		fmt.Println("\nRecommendations:")
		for i, r := range report.Summary.Recommendations {
			fmt.Printf("  %d. %s\n", i+1, r)
		}
	}
	
	fmt.Println("\n=== Phase Statistics ===")
	if report.Baseline.Samples > 0 {
		fmt.Printf("Baseline: %d samples, avg goroutines: %.0f, avg memory: %.0f bytes\n",
			report.Baseline.Samples, report.Baseline.AvgGoroutines, report.Baseline.AvgMemoryAlloc)
	}
	if report.Load.Samples > 0 {
		fmt.Printf("Load: %d samples, max goroutines: %d, max memory: %d bytes\n",
			report.Load.Samples, report.Load.MaxGoroutines, report.Load.MaxMemoryAlloc)
	}
	if report.Recovery.Samples > 0 {
		fmt.Printf("Recovery: %d samples, final goroutines: %d, final memory: %d bytes\n",
			report.Recovery.Samples, report.Recovery.FinalGoroutines, report.Recovery.FinalMemoryAlloc)
	}
}
