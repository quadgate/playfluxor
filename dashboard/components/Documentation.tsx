import React from 'react';
import { Card } from './Card';
import { FLUXOR_SPEC } from '../constants';

export const Documentation: React.FC = () => {
  return (
    <Card title="Runtime Specification">
      <div className="prose prose-invert prose-sm max-w-none">
        <pre className="whitespace-pre-wrap font-mono text-sm bg-slate-900 p-6 rounded-lg border border-slate-700 text-slate-300">
          {FLUXOR_SPEC}
        </pre>
      </div>
    </Card>
  );
};