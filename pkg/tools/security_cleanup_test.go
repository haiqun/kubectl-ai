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
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTempFilePermissions(t *testing.T) {
	handler := NewKubeconfigHandler()

	validKubeconfig := `apiVersion: v1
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

	t.Run("temporary kubeconfig files have correct permissions", func(t *testing.T) {
		tempPath, err := handler.CreateTempKubeconfig(validKubeconfig)
		if err != nil {
			t.Fatalf("failed to create temp kubeconfig: %v", err)
		}
		defer handler.CleanupTempKubeconfig(tempPath)

		// Check file permissions
		info, err := os.Stat(tempPath)
		if err != nil {
			t.Fatalf("failed to stat temp file: %v", err)
		}

		expectedPerm := os.FileMode(0600)
		if info.Mode().Perm() != expectedPerm {
			t.Errorf("expected file permissions %o, got %o", expectedPerm, info.Mode().Perm())
		}
	})

	t.Run("temporary files are created in secure location", func(t *testing.T) {
		tempPath, err := handler.CreateTempKubeconfig(validKubeconfig)
		if err != nil {
			t.Fatalf("failed to create temp kubeconfig: %v", err)
		}
		defer handler.CleanupTempKubeconfig(tempPath)

		// Verify file is in temp directory
		tempDir := os.TempDir()
		if !strings.HasPrefix(tempPath, tempDir) {
			t.Errorf("expected temp file to be in %s, got %s", tempDir, tempPath)
		}

		// Verify filename pattern
		filename := filepath.Base(tempPath)
		if !strings.HasPrefix(filename, "kubectl-ai-kubeconfig-") {
			t.Errorf("expected filename to start with 'kubectl-ai-kubeconfig-', got %s", filename)
		}

		if !strings.HasSuffix(filename, ".yaml") {
			t.Errorf("expected filename to end with '.yaml', got %s", filename)
		}
	})

	t.Run("multiple temp files have unique names", func(t *testing.T) {
		const numFiles = 10
		var tempPaths []string

		// Create multiple temp files
		for i := 0; i < numFiles; i++ {
			tempPath, err := handler.CreateTempKubeconfig(validKubeconfig)
			if err != nil {
				t.Fatalf("failed to create temp kubeconfig %d: %v", i, err)
			}
			tempPaths = append(tempPaths, tempPath)
		}

		// Clean up all files
		defer func() {
			for _, path := range tempPaths {
				handler.CleanupTempKubeconfig(path)
			}
		}()

		// Verify all paths are unique
		pathSet := make(map[string]bool)
		for _, path := range tempPaths {
			if pathSet[path] {
				t.Errorf("duplicate temp file path: %s", path)
			}
			pathSet[path] = true
		}

		// Verify all files exist and have correct permissions
		for i, path := range tempPaths {
			info, err := os.Stat(path)
			if err != nil {
				t.Errorf("temp file %d does not exist: %v", i, err)
				continue
			}

			if info.Mode().Perm() != 0600 {
				t.Errorf("temp file %d has incorrect permissions: %o", i, info.Mode().Perm())
			}
		}
	})
}

func TestAutomaticCleanup(t *testing.T) {
	kubectl := &Kubectl{}
	bashTool := &BashTool{}

	validKubeconfig := `apiVersion: v1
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

	t.Run("kubectl tool cleans up temp files after successful execution", func(t *testing.T) {
		// Count temp files before execution
		tempDir := os.TempDir()
		beforeCount := countKubectlAITempFiles(t, tempDir)

		args := map[string]any{
			"command":    "kubectl version --client",
			"kubeconfig": validKubeconfig,
		}

		result, err := kubectl.Run(ctx, args)
		if err != nil {
			t.Fatalf("unexpected error from kubectl.Run: %v", err)
		}

		// Verify we got a result
		_, ok := result.(*ExecResult)
		if !ok {
			t.Fatalf("expected *ExecResult, got %T", result)
		}

		// Count temp files after execution
		afterCount := countKubectlAITempFiles(t, tempDir)

		if afterCount != beforeCount {
			t.Errorf("temp file count changed from %d to %d, cleanup may have failed", beforeCount, afterCount)
		}
	})

	t.Run("bash tool cleans up temp files after successful execution", func(t *testing.T) {
		// Count temp files before execution
		tempDir := os.TempDir()
		beforeCount := countKubectlAITempFiles(t, tempDir)

		args := map[string]any{
			"command":    "echo 'cleanup test'",
			"kubeconfig": validKubeconfig,
		}

		result, err := bashTool.Run(ctx, args)
		if err != nil {
			t.Fatalf("unexpected error from bashTool.Run: %v", err)
		}

		execResult, ok := result.(*ExecResult)
		if !ok {
			t.Fatalf("expected *ExecResult, got %T", result)
		}

		if execResult.Error != "" {
			t.Errorf("expected no error but got: %s", execResult.Error)
		}

		// Count temp files after execution
		afterCount := countKubectlAITempFiles(t, tempDir)

		if afterCount != beforeCount {
			t.Errorf("temp file count changed from %d to %d, cleanup may have failed", beforeCount, afterCount)
		}
	})

	t.Run("temp files are cleaned up after failed execution", func(t *testing.T) {
		// Count temp files before execution
		tempDir := os.TempDir()
		beforeCount := countKubectlAITempFiles(t, tempDir)

		args := map[string]any{
			"command":    "kubectl edit deployment invalid", // This should fail
			"kubeconfig": validKubeconfig,
		}

		result, err := kubectl.Run(ctx, args)
		if err != nil {
			t.Fatalf("unexpected error from kubectl.Run: %v", err)
		}

		execResult, ok := result.(*ExecResult)
		if !ok {
			t.Fatalf("expected *ExecResult, got %T", result)
		}

		// This should fail due to interactive command blocking
		if execResult.Error == "" {
			t.Errorf("expected error but got none")
		}

		// Count temp files after execution
		afterCount := countKubectlAITempFiles(t, tempDir)

		if afterCount != beforeCount {
			t.Errorf("temp file count changed from %d to %d, cleanup may have failed after error", beforeCount, afterCount)
		}
	})
}

func TestCleanupSafety(t *testing.T) {
	handler := NewKubeconfigHandler()

	t.Run("cleanup refuses to delete non-temp files", func(t *testing.T) {
		// Try to cleanup a system file
		err := handler.CleanupTempKubeconfig("/etc/passwd")
		if err == nil {
			t.Errorf("expected error when trying to cleanup system file")
		}

		if !strings.Contains(err.Error(), "refusing to delete") {
			t.Errorf("expected 'refusing to delete' error message, got: %v", err)
		}
	})

	t.Run("cleanup handles non-existent files gracefully", func(t *testing.T) {
		// Try to cleanup a non-existent temp file
		err := handler.CleanupTempKubeconfig("/tmp/kubectl-ai-kubeconfig-nonexistent.yaml")
		if err != nil {
			t.Errorf("cleanup of non-existent file should not error: %v", err)
		}
	})

	t.Run("cleanup handles empty path gracefully", func(t *testing.T) {
		err := handler.CleanupTempKubeconfig("")
		if err != nil {
			t.Errorf("cleanup of empty path should not error: %v", err)
		}
	})

	t.Run("cleanup validates file path pattern", func(t *testing.T) {
		// Create a temp file with wrong pattern
		tempFile, err := os.CreateTemp("", "wrong-pattern-*.yaml")
		if err != nil {
			t.Fatalf("failed to create temp file: %v", err)
		}
		tempFile.Close()
		defer os.Remove(tempFile.Name()) // Clean up manually

		// Try to cleanup file with wrong pattern
		err = handler.CleanupTempKubeconfig(tempFile.Name())
		if err == nil {
			t.Errorf("expected error when trying to cleanup file with wrong pattern")
		}

		if !strings.Contains(err.Error(), "refusing to delete") {
			t.Errorf("expected 'refusing to delete' error message, got: %v", err)
		}
	})
}

func TestNoCredentialLeakage(t *testing.T) {
	kubectl := &Kubectl{}

	// Create kubeconfig with sensitive data
	sensitiveKubeconfig := `apiVersion: v1
kind: Config
clusters:
- cluster:
    certificate-authority-data: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t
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
    client-certificate-data: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t
    client-key-data: LS0tLS1CRUdJTiBQUklWQVRFIEtFWS0tLS0t
    token: super-secret-token-12345
current-context: example-context`

	ctx := context.Background()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	t.Run("sensitive kubeconfig data is not leaked in error messages", func(t *testing.T) {
		// Test with invalid command to trigger error
		args := map[string]any{
			"command":    "", // Empty command should trigger error
			"kubeconfig": sensitiveKubeconfig,
		}

		result, err := kubectl.Run(ctx, args)
		if err != nil {
			// Check that error doesn't contain sensitive data
			if strings.Contains(err.Error(), "super-secret-token-12345") {
				t.Errorf("error message contains sensitive token data: %v", err)
			}
			if strings.Contains(err.Error(), "LS0tLS1CRUdJTi") {
				t.Errorf("error message contains sensitive certificate data: %v", err)
			}
		}

		if result != nil {
			execResult, ok := result.(*ExecResult)
			if ok && execResult.Error != "" {
				// Check that error doesn't contain sensitive data
				if strings.Contains(execResult.Error, "super-secret-token-12345") {
					t.Errorf("error result contains sensitive token data: %s", execResult.Error)
				}
				if strings.Contains(execResult.Error, "LS0tLS1CRUdJTi") {
					t.Errorf("error result contains sensitive certificate data: %s", execResult.Error)
				}
			}
		}
	})

	t.Run("temp files are not accessible by other users", func(t *testing.T) {
		handler := NewKubeconfigHandler()
		tempPath, err := handler.CreateTempKubeconfig(sensitiveKubeconfig)
		if err != nil {
			t.Fatalf("failed to create temp kubeconfig: %v", err)
		}
		defer handler.CleanupTempKubeconfig(tempPath)

		// Check file permissions
		info, err := os.Stat(tempPath)
		if err != nil {
			t.Fatalf("failed to stat temp file: %v", err)
		}

		// File should only be readable/writable by owner (0600)
		perm := info.Mode().Perm()
		if perm&0077 != 0 {
			t.Errorf("temp file has permissions accessible by group/others: %o", perm)
		}
	})
}

func TestCleanupTimeout(t *testing.T) {
	kubectl := &Kubectl{}

	validKubeconfig := `apiVersion: v1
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

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	t.Run("cleanup works even with context timeout", func(t *testing.T) {
		tempDir := os.TempDir()
		beforeCount := countKubectlAITempFiles(t, tempDir)

		args := map[string]any{
			"command":    "kubectl version --client",
			"kubeconfig": validKubeconfig,
		}

		result, err := kubectl.Run(ctx, args)
		if err != nil {
			t.Fatalf("unexpected error from kubectl.Run: %v", err)
		}

		_, ok := result.(*ExecResult)
		if !ok {
			t.Fatalf("expected *ExecResult, got %T", result)
		}

		// Even with timeout, cleanup should still work
		afterCount := countKubectlAITempFiles(t, tempDir)
		if afterCount != beforeCount {
			t.Errorf("temp file count changed from %d to %d, cleanup may have failed with timeout", beforeCount, afterCount)
		}
	})
}

// Helper function to count kubectl-ai temp files in a directory
func countKubectlAITempFiles(t *testing.T, dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("failed to read temp directory: %v", err)
	}

	count := 0
	for _, entry := range entries {
		if strings.Contains(entry.Name(), "kubectl-ai-kubeconfig-") {
			count++
		}
	}
	return count
}
