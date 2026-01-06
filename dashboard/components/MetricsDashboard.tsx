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
import React, { useState, useEffect, useRef } from 'react';
import { AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, LineChart, Line } from 'recharts';
import { Card } from './Card';
import { MetricPoint, DashboardMetrics } from '../types';
import { MOCK_METRICS_HISTORY_LENGTH } from '../constants';
import { Activity, Cpu, Server, Zap } from 'lucide-react';

const API_ENDPOINT = '/api/dashboard/metrics';
const REFRESH_INTERVAL = 2000; // 2 seconds

export const MetricsDashboard: React.FC = () => {
  const [data, setData] = useState<MetricPoint[]>([]);
  const [currentRps, setCurrentRps] = useState(0);
  const [avgLatency, setAvgLatency] = useState(0);
  const [activeVerticles, setActiveVerticles] = useState(0);
  const [error, setError] = useState<string | null>(null);
  const [metrics, setMetrics] = useState<DashboardMetrics | null>(null);

  // Fetch metrics from API
  useEffect(() => {
    const fetchMetrics = async () => {
      try {
        const response = await fetch(API_ENDPOINT);
        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }
        const metrics: DashboardMetrics = await response.json();
        
        // Calculate aggregated metrics
        let totalThroughput = 0;
        let totalQueued = 0;
        let totalWorkerUtil = 0;
        let workerUtilCount = 0;
        
        metrics.executors.forEach(exec => {
          totalThroughput += exec.throughput;
          totalQueued += exec.queuedTasks;
          if (exec.workerUtilization > 0) {
            totalWorkerUtil += exec.workerUtilization;
            workerUtilCount++;
          }
        });
        
        metrics.workerPools.forEach(pool => {
          totalThroughput += pool.throughput;
          totalQueued += pool.queuedTasks;
          if (pool.workerUtilization > 0) {
            totalWorkerUtil += pool.workerUtilization;
            workerUtilCount++;
          }
        });
        
        const avgWorkerUtil = workerUtilCount > 0 ? totalWorkerUtil / workerUtilCount : 0;
        const rps = Math.round(totalThroughput);
        
        // Estimate latency based on throughput (simplified)
        const latency = Math.max(0.1, totalThroughput > 50000 ? 0.3 : 0.2);
        
        setCurrentRps(rps);
        setAvgLatency(latency);
        setActiveVerticles(metrics.executors.length + metrics.workerPools.length);
        setMetrics(metrics);
        setError(null);

        // Update chart data
        const now = new Date();
        const timeStr = now.toLocaleTimeString('en-US', { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' });
        
        setData(prev => {
          const newData = [...prev, { 
            time: timeStr, 
            requests: rps, 
            latency, 
            cpu: avgWorkerUtil 
          }];
          if (newData.length > MOCK_METRICS_HISTORY_LENGTH) {
            return newData.slice(newData.length - MOCK_METRICS_HISTORY_LENGTH);
          }
          return newData;
        });
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to fetch metrics');
        console.error('Error fetching metrics:', err);
      }
    };

    // Initial fetch
    fetchMetrics();
    
    // Set up interval
    const interval = setInterval(fetchMetrics, REFRESH_INTERVAL);
    return () => clearInterval(interval);
  }, []);

  return (
    <div className="space-y-6">
      {error && (
        <div className="bg-red-900/20 border border-red-500/50 rounded-lg p-4 text-red-400">
          Error fetching metrics: {error}
        </div>
      )}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard 
          icon={<Zap className="w-5 h-5 text-yellow-400" />}
          label="Throughput"
          value={`${(currentRps / 1000).toFixed(1)}k`}
          subValue="req/sec"
          trend="positive"
        />
        <StatCard 
          icon={<Activity className="w-5 h-5 text-emerald-400" />}
          label="P99 Latency"
          value={`${avgLatency.toFixed(2)}`}
          subValue="ms"
          trend="stable"
        />
        <StatCard 
          icon={<Cpu className="w-5 h-5 text-blue-400" />}
          label="Reactor Load"
          value={`${(currentRps / 120000 * 100).toFixed(1)}%`}
          subValue="8 Cores"
          trend="neutral"
        />
        <StatCard 
          icon={<Server className="w-5 h-5 text-purple-400" />}
          label="Active Executors/Pools"
          value={activeVerticles.toString()}
          subValue={`${metrics?.executors?.length || 0} executors, ${metrics?.workerPools?.length || 0} pools`}
          trend="stable"
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card title="Throughput (Req/Sec)">
          <div className="h-64 w-full">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={data}>
                <defs>
                  <linearGradient id="colorRequests" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.3}/>
                    <stop offset="95%" stopColor="#3b82f6" stopOpacity={0}/>
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                <XAxis dataKey="time" stroke="#94a3b8" fontSize={12} tick={{fill: '#94a3b8'}} />
                <YAxis stroke="#94a3b8" fontSize={12} tick={{fill: '#94a3b8'}} />
                <Tooltip 
                  contentStyle={{ backgroundColor: '#1e293b', borderColor: '#334155', color: '#f1f5f9' }}
                  itemStyle={{ color: '#60a5fa' }}
                />
                <Area 
                  type="monotone" 
                  dataKey="requests" 
                  stroke="#3b82f6" 
                  strokeWidth={2}
                  fillOpacity={1} 
                  fill="url(#colorRequests)" 
                  isAnimationActive={false}
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </Card>

        <Card title="Event Loop Latency (ms)">
          <div className="h-64 w-full">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={data}>
                 <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                <XAxis dataKey="time" stroke="#94a3b8" fontSize={12} tick={{fill: '#94a3b8'}} />
                <YAxis stroke="#94a3b8" fontSize={12} tick={{fill: '#94a3b8'}} />
                <Tooltip 
                  contentStyle={{ backgroundColor: '#1e293b', borderColor: '#334155', color: '#f1f5f9' }}
                  itemStyle={{ color: '#34d399' }}
                />
                <Line 
                  type="monotone" 
                  dataKey="latency" 
                  stroke="#34d399" 
                  strokeWidth={2}
                  dot={false}
                  isAnimationActive={false}
                />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </Card>
      </div>
    </div>
  );
};

const StatCard: React.FC<{
  icon: React.ReactNode;
  label: string;
  value: string;
  subValue: string;
  trend: 'positive' | 'negative' | 'neutral' | 'stable';
}> = ({ icon, label, value, subValue, trend }) => {
  return (
    <div className="bg-slate-800 border border-slate-700 rounded-lg p-5 flex items-center shadow-sm">
      <div className="p-3 rounded-full bg-slate-900 border border-slate-700 mr-4">
        {icon}
      </div>
      <div>
        <p className="text-sm text-slate-400 font-medium">{label}</p>
        <div className="flex items-baseline space-x-2">
          <h4 className="text-2xl font-bold text-slate-100">{value}</h4>
          <span className="text-xs text-slate-500">{subValue}</span>
        </div>
      </div>
    </div>
  );
};