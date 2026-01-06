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

package main

import (
	"fmt"
	"time"

	"github.com/fluxorio/fluxor/pkg/script"
)

// executePHPScript is a workflow function that executes a PHP script.
// It can be registered with workflow.RegisterFunction("executePHP", executePHPScript)
//
// Input format:
//   {
//     "script": "/path/to/script.php",
//     "args": ["arg1", "arg2"],
//     "timeout": "30s",           // optional
//     "workingDir": "/path",      // optional
//     "phpPath": "/usr/bin/php",  // optional
//     "environment": ["KEY=VALUE"] // optional
//   }
//
// Output format:
//   {
//     "exitCode": 0,
//     "stdout": "script output",
//     "stderr": "",
//     "duration": "1.234s",
//     "scriptPath": "/path/to/script.php",
//     "args": ["arg1", "arg2"],
//     "success": true
//   }
func executePHPScript(data interface{}) (interface{}, error) {
	// Parse input data
	input, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("input must be a map with 'script' field")
	}

	// Extract required script path
	scriptPath, ok := input["script"].(string)
	if !ok || scriptPath == "" {
		return nil, fmt.Errorf("'script' field is required and must be a non-empty string")
	}

	// Extract optional arguments
	var args []string
	if argsInterface, ok := input["args"].([]interface{}); ok {
		args = make([]string, 0, len(argsInterface))
		for _, arg := range argsInterface {
			if argStr, ok := arg.(string); ok {
				args = append(args, argStr)
			} else {
				args = append(args, fmt.Sprintf("%v", arg))
			}
		}
	}

	// Create PHP executor with defaults
	executor := script.NewPHPExecutor()

	// Configure timeout if provided
	if timeoutStr, ok := input["timeout"].(string); ok {
		if timeout, err := time.ParseDuration(timeoutStr); err == nil {
			executor.SetTimeout(timeout)
		}
	}

	// Configure working directory if provided
	if workingDir, ok := input["workingDir"].(string); ok && workingDir != "" {
		executor.SetWorkingDir(workingDir)
	}

	// Configure PHP path if provided
	if phpPath, ok := input["phpPath"].(string); ok && phpPath != "" {
		executor.SetPHPPath(phpPath)
	}

	// Configure environment variables if provided
	if envInterface, ok := input["environment"].([]interface{}); ok {
		env := make([]string, 0, len(envInterface))
		for _, e := range envInterface {
			if envStr, ok := e.(string); ok {
				env = append(env, envStr)
			}
		}
		executor.SetEnvironment(env)
	}

	// Execute script (using background context since workflow handles cancellation)
	result, err := executor.ExecuteScript(nil, scriptPath, args)
	if err != nil {
		// Return error result but include execution details
		return map[string]interface{}{
			"exitCode":   result.ExitCode,
			"stdout":     result.Stdout,
			"stderr":     result.Stderr,
			"duration":   result.Duration.String(),
			"scriptPath": result.ScriptPath,
			"args":       result.Args,
			"success":    false,
			"error":      err.Error(),
		}, err
	}

	// Return successful result
	return map[string]interface{}{
		"exitCode":   result.ExitCode,
		"stdout":     result.Stdout,
		"stderr":     result.Stderr,
		"duration":   result.Duration.String(),
		"scriptPath": result.ScriptPath,
		"args":       result.Args,
		"success":    result.ExitCode == 0,
	}, nil
}

