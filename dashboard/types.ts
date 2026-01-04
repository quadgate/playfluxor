export type NavigationItem = 'dashboard' | 'architecture' | 'documentation' | 'ai-architect';

export interface MetricPoint {
  time: string;
  requests: number;
  latency: number;
  cpu: number;
}

export interface ChatMessage {
  id: string;
  role: 'user' | 'model';
  text: string;
  timestamp: Date;
  isError?: boolean;
}

export enum ComponentStatus {
  Running = 'running',
  Stopped = 'stopped',
  Degraded = 'degraded',
}

export interface RuntimeNode {
  id: string;
  role: 'Reactor' | 'Worker' | 'Bus';
  status: ComponentStatus;
  load: number;
}

// Backend API Types
export interface ExecutorMetrics {
  id: string;
  queuedTasks: number;
  queueUtilization: number;
  throughput: number;
  workerUtilization: number;
  completedTasks: number;
  rejectedTasks: number;
}

export interface WorkerPoolMetrics {
  id: string;
  queuedTasks: number;
  queueUtilization: number;
  throughput: number;
  workerUtilization: number;
  completedTasks: number;
  rejectedTasks: number;
}

export interface DashboardMetrics {
  executors: ExecutorMetrics[];
  workerPools: WorkerPoolMetrics[];
  timestamp: string;
}
