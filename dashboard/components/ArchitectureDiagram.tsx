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
import React from 'react';
import { Card } from './Card';
import { ArrowRight, Box, Cpu, Database, Layers, MessageSquare, Zap } from 'lucide-react';

export const ArchitectureDiagram: React.FC = () => {
  return (
    <div className="space-y-6">
      <Card title="Fluxor Runtime Architecture">
        <div className="relative p-8 bg-slate-900/50 rounded-xl border border-slate-800 overflow-hidden">
          
          {/* Main Flow Diagram */}
          <div className="flex flex-col lg:flex-row gap-8 items-center justify-center relative z-10">
            
            {/* Input */}
            <div className="flex flex-col items-center space-y-2">
              <div className="bg-slate-800 p-4 rounded-lg border border-slate-600 shadow-lg w-32 text-center">
                <Zap className="w-8 h-8 text-yellow-400 mx-auto mb-2" />
                <span className="font-bold text-slate-200">Ingress</span>
                <p className="text-xs text-slate-400 mt-1">Net/HTTP Inlet</p>
              </div>
              <div className="h-8 w-0.5 bg-slate-600 lg:w-8 lg:h-0.5"></div>
            </div>

            {/* The Reactor Ring */}
            <div className="bg-slate-800/80 p-6 rounded-2xl border-2 border-blue-500/30 backdrop-blur-sm relative">
              <div className="absolute -top-3 left-4 bg-blue-600 text-xs px-2 py-1 rounded text-white font-bold tracking-wider">
                REACTOR (Event Loop)
              </div>
              
              <div className="flex flex-col space-y-4 w-64">
                <div className="flex items-center space-x-3 p-3 bg-slate-900 rounded border border-slate-700">
                  <div className="w-2 h-2 rounded-full bg-green-400 animate-pulse"></div>
                  <span className="text-sm font-mono text-blue-300">Mailbox (Bounded)</span>
                </div>
                
                <div className="flex items-center justify-center py-4">
                  <ArrowRight className="text-slate-500 rotate-90" />
                </div>

                <div className="flex items-center space-x-3 p-3 bg-slate-900 rounded border border-slate-700 border-l-4 border-l-purple-500">
                  <Layers className="w-4 h-4 text-purple-400" />
                  <span className="text-sm font-mono text-purple-200">Component A</span>
                </div>
                
                 <div className="flex items-center space-x-3 p-3 bg-slate-900 rounded border border-slate-700 border-l-4 border-l-purple-500">
                  <Layers className="w-4 h-4 text-purple-400" />
                  <span className="text-sm font-mono text-purple-200">Component B</span>
                </div>

                <div className="text-center text-xs text-slate-500 mt-2">
                  Sequential Execution • Non-Blocking
                </div>
              </div>
            </div>

            {/* Connector */}
             <div className="flex flex-col items-center space-y-2">
                <div className="h-0.5 w-8 bg-slate-600"></div>
            </div>

            {/* Event Bus */}
            <div className="bg-slate-800 p-6 rounded-xl border border-pink-500/30 w-48 flex flex-col items-center justify-center space-y-4">
               <div className="flex items-center space-x-2 text-pink-400">
                 <MessageSquare className="w-6 h-6" />
                 <span className="font-bold">Event Bus</span>
               </div>
               <div className="text-xs text-center text-slate-400">
                 In-Process<br/>
                 Publish / Subscribe<br/>
                 Request / Reply
               </div>
               <div className="w-full h-1 bg-slate-700 rounded overflow-hidden">
                 <div className="h-full bg-pink-500 w-2/3 animate-[pulse_2s_infinite]"></div>
               </div>
            </div>

             {/* Connector */}
             <div className="flex flex-col items-center space-y-2">
                <div className="h-0.5 w-8 bg-slate-600"></div>
            </div>

             {/* Worker Pool */}
            <div className="bg-slate-800 p-6 rounded-xl border border-orange-500/30 w-48 flex flex-col items-center justify-center space-y-4">
               <div className="flex items-center space-x-2 text-orange-400">
                 <Box className="w-6 h-6" />
                 <span className="font-bold">Worker Pool</span>
               </div>
               <div className="text-xs text-center text-slate-400">
                 Blocking Ops<br/>
                 DB / File I/O<br/>
                 Heavy Compute
               </div>
               <div className="grid grid-cols-4 gap-1 w-full mt-2">
                 {[1,2,3,4,5,6,7,8].map(i => (
                   <div key={i} className={`h-2 rounded-sm ${i < 5 ? 'bg-orange-500' : 'bg-slate-700'}`}></div>
                 ))}
               </div>
            </div>

          </div>

          {/* Background decoration */}
          <div className="absolute inset-0 z-0 opacity-10 pointer-events-none">
             <div className="absolute top-10 left-10 w-64 h-64 bg-blue-500 rounded-full blur-3xl"></div>
             <div className="absolute bottom-10 right-10 w-64 h-64 bg-purple-500 rounded-full blur-3xl"></div>
          </div>
        </div>
      </Card>
      
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <FeatureCard 
          icon={<Cpu className="w-6 h-6 text-blue-400"/>}
          title="Structural Concurrency"
          description="One reactor per core. Zero shared mutable state. Predictable execution model eliminates race conditions by design."
        />
        <FeatureCard 
          icon={<Database className="w-6 h-6 text-green-400"/>}
          title="JSON Runtime"
          description="Zero-copy JSON handling. map[string]any as a first-class citizen. optimized hot paths for enterprise payloads."
        />
        <FeatureCard 
          icon={<Zap className="w-6 h-6 text-yellow-400"/>}
          title="Backpressure"
          description="Bounded mailboxes with immediate failure. System protects itself under load rather than queuing indefinitely."
        />
      </div>
    </div>
  );
};

const FeatureCard: React.FC<{icon: React.ReactNode, title: string, description: string}> = ({ icon, title, description }) => (
  <div className="bg-slate-800 border border-slate-700 p-6 rounded-lg">
    <div className="mb-4">{icon}</div>
    <h4 className="text-lg font-semibold text-slate-200 mb-2">{title}</h4>
    <p className="text-sm text-slate-400 leading-relaxed">{description}</p>
  </div>
);