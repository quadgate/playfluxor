import React, { useState, useEffect, useRef } from 'react';
import { AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, LineChart, Line } from 'recharts';
import { Card } from './Card';
import { MetricPoint } from '../types';
import { MOCK_METRICS_HISTORY_LENGTH, TARGET_RPS } from '../constants';
import { Activity, Cpu, Server, Zap } from 'lucide-react';

export const MetricsDashboard: React.FC = () => {
  const [data, setData] = useState<MetricPoint[]>([]);
  const [currentRps, setCurrentRps] = useState(0);
  const [avgLatency, setAvgLatency] = useState(0);

  // Simulation loop
  useEffect(() => {
    const interval = setInterval(() => {
      const now = new Date();
      const timeStr = now.toLocaleTimeString('en-US', { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' });
      
      // Simulate slight oscillation around the target
      const noise = (Math.random() - 0.5) * 15000;
      const rps = Math.max(0, Math.round(TARGET_RPS + noise));
      
      // Latency generally inversely proportional to a degree, but keeps low for Fluxor
      const latency = Math.max(0.05, (Math.random() * 0.5) + (rps > 110000 ? 1.5 : 0.2)); 
      
      // CPU Usage simulation
      const cpu = Math.min(100, Math.max(10, (rps / 120000) * 80 + (Math.random() * 10)));

      setCurrentRps(rps);
      setAvgLatency(latency);

      setData(prev => {
        const newData = [...prev, { time: timeStr, requests: rps, latency, cpu }];
        if (newData.length > MOCK_METRICS_HISTORY_LENGTH) {
          return newData.slice(newData.length - MOCK_METRICS_HISTORY_LENGTH);
        }
        return newData;
      });

    }, 1000);

    return () => clearInterval(interval);
  }, []);

  return (
    <div className="space-y-6">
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
          label="Active Verticles"
          value="24"
          subValue="3 per Reactor"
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