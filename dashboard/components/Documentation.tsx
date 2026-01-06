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