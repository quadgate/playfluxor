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