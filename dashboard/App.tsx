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
import React, { useState } from 'react';
import { LayoutDashboard, Network, BookOpen, MessageSquare, Terminal } from 'lucide-react';
import { NavigationItem } from './types';
import { MetricsDashboard } from './components/MetricsDashboard';
import { ArchitectureDiagram } from './components/ArchitectureDiagram';
import { Documentation } from './components/Documentation';
import { AIChat } from './components/AIChat';

export const App: React.FC = () => {
  const [activeTab, setActiveTab] = useState<NavigationItem>('dashboard');

  const renderContent = () => {
    switch (activeTab) {
      case 'dashboard':
        return <MetricsDashboard />;
      case 'architecture':
        return <ArchitectureDiagram />;
      case 'documentation':
        return <Documentation />;
      case 'ai-architect':
        return <AIChat />;
      default:
        return <MetricsDashboard />;
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-200 flex flex-col md:flex-row font-sans">
      
      {/* Sidebar / Mobile Header */}
      <aside className="w-full md:w-64 bg-slate-900 border-r border-slate-800 flex-shrink-0 flex flex-col">
        <div className="p-6 flex items-center space-x-3 border-b border-slate-800">
          <div className="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center text-white">
            <Terminal size={24} />
          </div>
          <div>
            <h1 className="text-xl font-bold tracking-tight text-white">Fluxor</h1>
            <p className="text-xs text-slate-400">Runtime Engine</p>
          </div>
        </div>

        <nav className="flex-1 p-4 space-y-1 overflow-y-auto">
          <NavItem 
            active={activeTab === 'dashboard'} 
            onClick={() => setActiveTab('dashboard')} 
            icon={<LayoutDashboard size={20} />} 
            label="Live Metrics" 
          />
          <NavItem 
            active={activeTab === 'architecture'} 
            onClick={() => setActiveTab('architecture')} 
            icon={<Network size={20} />} 
            label="Architecture" 
          />
          <NavItem 
            active={activeTab === 'documentation'} 
            onClick={() => setActiveTab('documentation')} 
            icon={<BookOpen size={20} />} 
            label="Specifications" 
          />
          <div className="pt-4 pb-2">
            <p className="px-3 text-xs font-semibold text-slate-500 uppercase tracking-wider">Support</p>
          </div>
          <NavItem 
            active={activeTab === 'ai-architect'} 
            onClick={() => setActiveTab('ai-architect')} 
            icon={<MessageSquare size={20} />} 
            label="Ask Architect" 
            badge="AI"
          />
        </nav>
        
        <div className="p-4 border-t border-slate-800 text-xs text-slate-500">
          <p>Fluxor Engine v1.0.0-rc1</p>
          <div className="flex items-center space-x-2 mt-2">
             <div className="w-2 h-2 rounded-full bg-green-500"></div>
             <span>System Healthy</span>
          </div>
        </div>
      </aside>

      {/* Main Content Area */}
      <main className="flex-1 overflow-y-auto">
        <header className="bg-slate-900/50 backdrop-blur border-b border-slate-800 p-6 flex justify-between items-center sticky top-0 z-20">
          <h2 className="text-xl font-semibold text-white capitalize">
            {activeTab.replace('-', ' ')}
          </h2>
          <div className="flex items-center space-x-4">
             <span className="text-sm font-mono text-slate-400 bg-slate-800 px-3 py-1 rounded">
               ENV: PRODUCTION
             </span>
             <button className="bg-blue-600 hover:bg-blue-500 text-white text-sm px-4 py-2 rounded-md font-medium transition-colors">
               Deploy Component
             </button>
          </div>
        </header>

        <div className="p-6 md:p-8 max-w-7xl mx-auto">
          {renderContent()}
        </div>
      </main>
    </div>
  );
};

interface NavItemProps {
  active: boolean;
  onClick: () => void;
  icon: React.ReactNode;
  label: string;
  badge?: string;
}

const NavItem: React.FC<NavItemProps> = ({ active, onClick, icon, label, badge }) => (
  <button
    onClick={onClick}
    className={`w-full flex items-center justify-between px-3 py-2.5 rounded-lg transition-colors group ${
      active 
        ? 'bg-blue-600/10 text-blue-400' 
        : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
    }`}
  >
    <div className="flex items-center space-x-3">
      {icon}
      <span className="font-medium text-sm">{label}</span>
    </div>
    {badge && (
      <span className={`text-[10px] font-bold px-1.5 py-0.5 rounded ${
         active ? 'bg-blue-600 text-white' : 'bg-slate-700 text-slate-300 group-hover:bg-slate-600'
      }`}>
        {badge}
      </span>
    )}
  </button>
);