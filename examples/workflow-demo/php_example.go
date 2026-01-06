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
	"context"
	"fmt"
	"log"
	"time"

	"github.com/fluxorio/fluxor/pkg/core/concurrency"
	"github.com/fluxorio/fluxor/pkg/script"
)

// ExamplePHPTask demonstrates how to execute PHP scripts using WorkerPool
func ExamplePHPTask() {
	// Create a context for the worker pool
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create worker pool configuration
	config := concurrency.DefaultWorkerPoolConfig()
	config.Workers = 5
	config.QueueSize = 100

	// Create and start worker pool
	pool := concurrency.NewWorkerPool(ctx, config)
	if err := pool.Start(); err != nil {
		log.Fatalf("Failed to start worker pool: %v", err)
	}
	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := pool.Stop(shutdownCtx); err != nil {
			log.Printf("Error stopping worker pool: %v", err)
		}
	}()

	// Create PHP executor
	executor := script.NewPHPExecutor()
	executor.SetTimeout(30 * time.Second)

	// Example 1: Execute PHP script without result channel
	fmt.Println("Example 1: Execute PHP script without result channel")
	task1 := script.NewPHPTask(executor, "example.php", []string{"arg1", "arg2"})
	task1.SetName("example-task-1")

	if err := pool.Submit(task1); err != nil {
		log.Printf("Failed to submit task: %v", err)
	}

	// Example 2: Execute PHP script with result channel
	fmt.Println("\nExample 2: Execute PHP script with result channel")
	resultCh := make(chan *script.ExecutionResult, 1)
	task2 := script.NewPHPTaskWithResult(executor, "example.php", []string{"arg1", "arg2"}, resultCh)
	task2.SetName("example-task-2")

	if err := pool.Submit(task2); err != nil {
		log.Printf("Failed to submit task: %v", err)
	}

	// Wait for result
	select {
	case result := <-resultCh:
		fmt.Printf("Task completed: ExitCode=%d, Stdout=%s, Duration=%v\n",
			result.ExitCode, result.Stdout, result.Duration)
		if result.Error != nil {
			fmt.Printf("Error: %v\n", result.Error)
		}
	case <-time.After(5 * time.Second):
		fmt.Println("Timeout waiting for result")
	}

	// Example 3: Execute multiple PHP scripts concurrently
	fmt.Println("\nExample 3: Execute multiple PHP scripts concurrently")
	scripts := []string{"script1.php", "script2.php", "script3.php"}
	for i, scriptPath := range scripts {
		task := script.NewPHPTask(executor, scriptPath, []string{fmt.Sprintf("arg%d", i)})
		task.SetName(fmt.Sprintf("concurrent-task-%d", i))
		if err := pool.Submit(task); err != nil {
			log.Printf("Failed to submit task %s: %v", scriptPath, err)
		}
	}

	// Wait a bit for tasks to complete
	time.Sleep(2 * time.Second)
}

// ExamplePHPWorkflow demonstrates how to use PHP execution in a workflow
func ExamplePHPWorkflow() {
	fmt.Println("\n=== PHP Workflow Example ===")
	fmt.Println("To use PHP execution in a workflow, register the function and use it in workflow nodes:")
	fmt.Println(`
	// Register function
	wfVerticle.RegisterFunction("executePHP", executePHPScript)

	// Use in workflow JSON:
	{
	  "id": "php-script-node",
	  "type": "function",
	  "config": {
	    "function": "executePHP"
	  },
	  "next": ["next-node"]
	}

	// Input data format:
	{
	  "script": "/path/to/script.php",
	  "args": ["arg1", "arg2"],
	  "timeout": "30s",
	  "workingDir": "/optional/path",
	  "phpPath": "/usr/bin/php",
	  "environment": ["KEY=VALUE"]
	}

	// Output format:
	{
	  "exitCode": 0,
	  "stdout": "script output",
	  "stderr": "",
	  "duration": "1.234s",
	  "scriptPath": "/path/to/script.php",
	  "args": ["arg1", "arg2"],
	  "success": true
	}
	`)
}

// ExampleDirectExecution demonstrates direct PHP script execution without WorkerPool
func ExampleDirectExecution() {
	fmt.Println("\n=== Direct PHP Execution Example ===")

	// Create PHP executor
	executor := script.NewPHPExecutor()
	executor.SetTimeout(30 * time.Second)
	executor.SetWorkingDir("/tmp")
	executor.SetEnvironment([]string{"ENV_VAR=value"})

	// Execute script directly
	ctx := context.Background()
	result, err := executor.ExecuteScript(ctx, "example.php", []string{"arg1", "arg2"})

	if err != nil {
		log.Printf("Execution error: %v", err)
		return
	}

	fmt.Printf("Exit Code: %d\n", result.ExitCode)
	fmt.Printf("Stdout: %s\n", result.Stdout)
	fmt.Printf("Stderr: %s\n", result.Stderr)
	fmt.Printf("Duration: %v\n", result.Duration)
	fmt.Printf("Success: %v\n", result.ExitCode == 0)
}

