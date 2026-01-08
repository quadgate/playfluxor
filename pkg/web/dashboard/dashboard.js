// Dashboard JavaScript Client
(function() {
    'use strict';

    const API_ENDPOINT = '/api/dashboard/metrics';
    const REFRESH_INTERVAL = 2000; // 2 seconds
    const HISTORY_LENGTH = 30; // 1 minute at 2 second intervals (reduced from 150)

    let throughputChart = null;
    let metricsHistory = [];

    // Initialize chart
    function initChart() {
        const ctx = document.getElementById('throughput-chart');
        if (!ctx) return;

        throughputChart = new Chart(ctx, {
            type: 'line',
            data: {
                labels: [],
                datasets: [{
                    label: 'Throughput (tasks/sec)',
                    data: [],
                    borderColor: 'rgb(59, 130, 246)',
                    backgroundColor: 'rgba(59, 130, 246, 0.1)',
                    tension: 0.4,
                    fill: true
                }]
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        display: true,
                        labels: {
                            color: '#e2e8f0'
                        }
                    }
                },
                scales: {
                    x: {
                        ticks: {
                            color: '#94a3b8',
                            maxRotation: 45,
                            minRotation: 45,
                            maxTicksLimit: 10
                        },
                        grid: {
                            color: 'rgba(148, 163, 184, 0.1)'
                        }
                    },
                    y: {
                        beginAtZero: true,
                        ticks: {
                            color: '#94a3b8'
                        },
                        grid: {
                            color: 'rgba(148, 163, 184, 0.1)'
                        }
                    }
                }
            }
        });
    }

    // Fetch metrics from API
    async function fetchMetrics() {
        try {
            const response = await fetch(API_ENDPOINT);
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            updateDashboard(data);
            updateRefreshIndicator(true);
        } catch (error) {
            console.error('Error fetching metrics:', error);
            updateRefreshIndicator(false);
            showError('Failed to fetch metrics: ' + error.message);
        }
    }

    // Update dashboard UI with new metrics
    function updateDashboard(metrics) {
        // Calculate aggregated metrics
        let totalQueued = 0;
        let totalThroughput = 0;
        let totalWorkerUtil = 0;
        let workerUtilCount = 0;

        // Aggregate executor metrics
        metrics.executors.forEach(exec => {
            totalQueued += exec.queuedTasks;
            totalThroughput += exec.throughput;
            if (exec.workerUtilization > 0) {
                totalWorkerUtil += exec.workerUtilization;
                workerUtilCount++;
            }
        });

        // Aggregate worker pool metrics
        metrics.workerPools.forEach(pool => {
            totalQueued += pool.queuedTasks;
            totalThroughput += pool.throughput;
            if (pool.workerUtilization > 0) {
                totalWorkerUtil += pool.workerUtilization;
                workerUtilCount++;
            }
        });

        const avgWorkerUtil = workerUtilCount > 0 ? totalWorkerUtil / workerUtilCount : 0;

        // Update metric cards
        updateMetricCard('queue-value', totalQueued.toLocaleString());
        updateMetricCard('queue-detail', `${metrics.executors.length + metrics.workerPools.length} instances`);

        updateMetricCard('throughput-value', totalThroughput.toFixed(1));
        updateMetricCard('throughput-detail', 'tasks/sec');

        updateMetricCard('worker-value', avgWorkerUtil.toFixed(1) + '%');
        updateMetricCard('worker-detail', `${workerUtilCount} active`);

        // Update chart
        updateChart(totalThroughput, metrics.timestamp);

        // Update statistics table
        updateStatsTable(metrics);

        // Update last update time
        const timestamp = new Date(metrics.timestamp);
        document.getElementById('last-update').textContent = 
            'Last update: ' + timestamp.toLocaleTimeString();
    }

    // Update metric card value
    function updateMetricCard(elementId, value) {
        const element = document.getElementById(elementId);
        if (element) {
            element.textContent = value;
        }
    }

    // Update throughput chart
    function updateChart(throughput, timestamp) {
        if (!throughputChart) {
            console.error('Chart not initialized');
            return;
        }

        const timeStr = new Date(timestamp).toLocaleTimeString();
        
        // Add to history
        metricsHistory.push({
            time: timeStr,
            throughput: throughput
        });

        // Limit history length
        if (metricsHistory.length > HISTORY_LENGTH) {
            metricsHistory.shift();
        }

        // Update chart
        throughputChart.data.labels = metricsHistory.map(m => m.time);
        throughputChart.data.datasets[0].data = metricsHistory.map(m => m.throughput);
        
        // Force update with animation
        throughputChart.update();
    }

    // Update statistics table
    function updateStatsTable(metrics) {
        const tbody = document.getElementById('stats-body');
        if (!tbody) return;

        // Clear existing rows
        tbody.innerHTML = '';

        // Add executor rows
        metrics.executors.forEach(exec => {
            const row = createStatsRow(exec.id, 'Executor', exec);
            tbody.appendChild(row);
        });

        // Add worker pool rows
        metrics.workerPools.forEach(pool => {
            const row = createStatsRow(pool.id, 'WorkerPool', pool);
            tbody.appendChild(row);
        });

        if (tbody.children.length === 0) {
            const row = document.createElement('tr');
            row.innerHTML = '<td colspan="8" class="no-data">No executors or worker pools registered</td>';
            tbody.appendChild(row);
        }
    }

    // Create statistics table row
    function createStatsRow(id, type, metrics) {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${escapeHtml(id)}</td>
            <td>${escapeHtml(type)}</td>
            <td>${metrics.queuedTasks.toLocaleString()}</td>
            <td>${metrics.queueUtilization.toFixed(1)}%</td>
            <td>${metrics.throughput.toFixed(1)}</td>
            <td>${metrics.workerUtilization.toFixed(1)}%</td>
            <td>${metrics.completedTasks.toLocaleString()}</td>
            <td>${metrics.rejectedTasks.toLocaleString()}</td>
        `;
        return row;
    }

    // Escape HTML to prevent XSS
    function escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }

    // Update refresh indicator
    function updateRefreshIndicator(success) {
        const indicator = document.getElementById('refresh-indicator');
        if (indicator) {
            indicator.className = 'refresh-indicator ' + (success ? 'success' : 'error');
        }
    }

    // Show error message
    function showError(message) {
        console.error(message);
        // Could add UI error display here
    }

    // Start auto-refresh
    function startAutoRefresh() {
        // Initial fetch
        fetchMetrics();
        
        // Set up interval
        setInterval(fetchMetrics, REFRESH_INTERVAL);
    }

    // Initialize dashboard when DOM is ready
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function() {
            initChart();
            startAutoRefresh();
        });
    } else {
        initChart();
        startAutoRefresh();
    }
})();

