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

package aimodule

import (
	"os"
	"sync"
)

var (
	defaultClient LLMClient
	defaultMu     sync.RWMutex
	initialized   bool
	initMu        sync.Mutex
)

// Init initializes the AI module with default configuration
func Init() error {
	initMu.Lock()
	defer initMu.Unlock()

	if initialized {
		return nil
	}

	// Create default OpenAI client if API key is available
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey != "" {
		config := Config{
			Provider:     ProviderOpenAI,
			APIKey:       apiKey,
			DefaultModel: "gpt-3.5-turbo",
		}

		client, err := NewClient(config)
		if err != nil {
			return err
		}

		defaultMu.Lock()
		defaultClient = client
		defaultMu.Unlock()
	}

	initialized = true
	return nil
}

// DefaultClient returns the default AI client
func DefaultClient() LLMClient {
	defaultMu.RLock()
	defer defaultMu.RUnlock()
	return defaultClient
}

// SetDefaultClient sets the default AI client
func SetDefaultClient(client LLMClient) {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	defaultClient = client
}
