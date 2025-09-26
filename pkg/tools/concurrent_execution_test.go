// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package tools

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestConcurrentKubeconfigExecution(t *testing.T) {
	kubectl := &Kubectl{}
	bashTool := &BashTool{}

	// Create different kubeconfig contents for concurrent tests
	createKubeconfig := func(clusterName string) string {
		return fmt.Sprintf(`apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://kubernetes-%s.example.com
  name: %s-cluster
contexts:
- context:
    cluster: %s-cluster
    user: %s-user
  name: %s-context
users:
- name: %s-user
  user:
    token: %s-token
current-context: %s-context`, clusterName, clusterName, clusterName, clusterName, clusterName, clusterName, clusterName, clusterName)
	}

	ctx := context.Background()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	t.Run("concurrent kubectl executions with different kubeconfigs", func(t *testing.T) {
		const numConcurrent = 10
		var wg sync.WaitGroup
		results := make(chan *ExecResult, numConcurrent)
		errors := make(chan error, numConcurrent)

		for i := 0; i < numConcurrent; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				kubeconfig := createKubeconfig(fmt.Sprintf("test%d", id))
				args := map[string]any{
					"command":    "kubectl version --client",
					"kubeconfig": kubeconfig,
				}

				result, err := kubectl.Run(ctx, args)
				if err != nil {
					errors <- err
					return
				}

				execResult, ok := result.(*ExecResult)
				if !ok {
					errors <- fmt.Errorf("expected *ExecResult, got %T", result)
					return
				}

				results <- execResult
			}(i)
		}

		wg.Wait()
		close(results)
		close(errors)

		// Check for errors
		for err := range errors {
			t.Errorf("concurrent execution error: %v", err)
		}

		// Check results
		successCount := 0
		for result := range results {
			if result.Error == "" {
				successCount++
			} else {
				t.Logf("execution error: %s", result.Error)
			}
		}

		if successCount == 0 {
			t.Errorf("expected at least some successful executions, got %d", successCount)
		}
	})

	t.Run("concurrent bash executions with different kubeconfigs", func(t *testing.T) {
		const numConcurrent = 10
		var wg sync.WaitGroup
		results := make(chan *ExecResult, numConcurrent)
		errors := make(chan error, numConcurrent)

		for i := 0; i < numConcurrent; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				kubeconfig := createKubeconfig(fmt.Sprintf("bash%d", id))
				args := map[string]any{
					"command":    fmt.Sprintf("echo 'test-%d'", id),
					"kubeconfig": kubeconfig,
				}

				result, err := bashTool.Run(ctx, args)
				if err != nil {
					errors <- err
					return
				}

				execResult, ok := result.(*ExecResult)
				if !ok {
					errors <- fmt.Errorf("expected *ExecResult, got %T", result)
					return
				}

				results <- execResult
			}(i)
		}

		wg.Wait()
		close(results)
		close(errors)

		// Check for errors
		for err := range errors {
			t.Errorf("concurrent execution error: %v", err)
		}

		// Check results
		successCount := 0
		for result := range results {
			if result.Error == "" {
				successCount++
			} else {
				t.Logf("execution error: %s", result.Error)
			}
		}

		if successCount != numConcurrent {
			t.Errorf("expected %d successful executions, got %d", numConcurrent, successCount)
		}
	})

	t.Run("mixed concurrent executions", func(t *testing.T) {
		const numConcurrent = 20
		var wg sync.WaitGroup
		results := make(chan *ExecResult, numConcurrent)
		errors := make(chan error, numConcurrent)

		for i := 0; i < numConcurrent; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				kubeconfig := createKubeconfig(fmt.Sprintf("mixed%d", id))

				var result any
				var err error

				if id%2 == 0 {
					// Use kubectl tool
					args := map[string]any{
						"command":    "kubectl version --client",
						"kubeconfig": kubeconfig,
					}
					result, err = kubectl.Run(ctx, args)
				} else {
					// Use bash tool
					args := map[string]any{
						"command":    fmt.Sprintf("echo 'mixed-%d'", id),
						"kubeconfig": kubeconfig,
					}
					result, err = bashTool.Run(ctx, args)
				}

				if err != nil {
					errors <- err
					return
				}

				execResult, ok := result.(*ExecResult)
				if !ok {
					errors <- fmt.Errorf("expected *ExecResult, got %T", result)
					return
				}

				results <- execResult
			}(i)
		}

		wg.Wait()
		close(results)
		close(errors)

		// Check for errors
		for err := range errors {
			t.Errorf("concurrent execution error: %v", err)
		}

		// Check results
		successCount := 0
		for result := range results {
			if result.Error == "" {
				successCount++
			} else {
				t.Logf("execution error: %s", result.Error)
			}
		}

		// We expect at least some successful executions (bash should always work)
		if successCount < numConcurrent/2 {
			t.Errorf("expected at least %d successful executions, got %d", numConcurrent/2, successCount)
		}
	})
}

func TestKubeconfigHandlerConcurrentSafety(t *testing.T) {
	handler := NewKubeconfigHandler()

	createKubeconfig := func(clusterName string) string {
		return fmt.Sprintf(`apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://kubernetes-%s.example.com
  name: %s-cluster
contexts:
- context:
    cluster: %s-cluster
    user: %s-user
  name: %s-context
users:
- name: %s-user
  user:
    token: %s-token
current-context: %s-context`, clusterName, clusterName, clusterName, clusterName, clusterName, clusterName, clusterName, clusterName)
	}

	t.Run("concurrent temp file creation and cleanup", func(t *testing.T) {
		const numConcurrent = 50
		var wg sync.WaitGroup
		tempPaths := make(chan string, numConcurrent)
		errors := make(chan error, numConcurrent)

		// Create temp files concurrently
		for i := 0; i < numConcurrent; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				kubeconfig := createKubeconfig(fmt.Sprintf("concurrent%d", id))
				tempPath, err := handler.CreateTempKubeconfig(kubeconfig)
				if err != nil {
					errors <- err
					return
				}

				tempPaths <- tempPath
			}(i)
		}

		wg.Wait()
		close(tempPaths)
		close(errors)

		// Check for creation errors
		for err := range errors {
			t.Errorf("concurrent creation error: %v", err)
		}

		// Collect all temp paths
		var allPaths []string
		for path := range tempPaths {
			allPaths = append(allPaths, path)
		}

		// Verify all paths are unique
		pathSet := make(map[string]bool)
		for _, path := range allPaths {
			if pathSet[path] {
				t.Errorf("duplicate temp file path: %s", path)
			}
			pathSet[path] = true
		}

		// Clean up all files concurrently
		var cleanupWg sync.WaitGroup
		cleanupErrors := make(chan error, len(allPaths))

		for _, path := range allPaths {
			cleanupWg.Add(1)
			go func(p string) {
				defer cleanupWg.Done()
				if err := handler.CleanupTempKubeconfig(p); err != nil {
					cleanupErrors <- err
				}
			}(path)
		}

		cleanupWg.Wait()
		close(cleanupErrors)

		// Check for cleanup errors
		for err := range cleanupErrors {
			t.Errorf("concurrent cleanup error: %v", err)
		}
	})

	t.Run("concurrent validation", func(t *testing.T) {
		const numConcurrent = 100
		var wg sync.WaitGroup
		errors := make(chan error, numConcurrent)

		for i := 0; i < numConcurrent; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				kubeconfig := createKubeconfig(fmt.Sprintf("validate%d", id))
				if err := handler.ValidateKubeconfigContent(kubeconfig); err != nil {
					errors <- err
				}
			}(i)
		}

		wg.Wait()
		close(errors)

		// Check for validation errors
		for err := range errors {
			t.Errorf("concurrent validation error: %v", err)
		}
	})
}

func TestConcurrentExecutionWithTimeout(t *testing.T) {
	kubectl := &Kubectl{}

	kubeconfig := `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://kubernetes.example.com
  name: example-cluster
contexts:
- context:
    cluster: example-cluster
    user: example-user
  name: example-context
users:
- name: example-user
  user:
    token: example-token
current-context: example-context`

	ctx := context.Background()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	t.Run("concurrent executions with context timeout", func(t *testing.T) {
		const numConcurrent = 5
		var wg sync.WaitGroup
		results := make(chan bool, numConcurrent)

		for i := 0; i < numConcurrent; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				// Create a context with timeout for each execution
				execCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()

				args := map[string]any{
					"command":    "kubectl version --client",
					"kubeconfig": kubeconfig,
				}

				result, err := kubectl.Run(execCtx, args)
				if err != nil {
					results <- false
					return
				}

				_, ok := result.(*ExecResult)
				if !ok {
					results <- false
					return
				}

				// Consider it successful if no error or if it's a timeout/execution error
				// (since kubectl might not be available in test environment)
				results <- true
			}(i)
		}

		wg.Wait()
		close(results)

		// Count successful executions
		successCount := 0
		for success := range results {
			if success {
				successCount++
			}
		}

		// We expect all executions to complete (even if kubectl fails)
		if successCount != numConcurrent {
			t.Errorf("expected %d completed executions, got %d", numConcurrent, successCount)
		}
	})
}
