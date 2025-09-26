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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKubeconfigHandler_ValidateKubeconfigContent(t *testing.T) {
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

	tests := []struct {
		name        string
		content     string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid kubeconfig",
			content:     validKubeconfig,
			expectError: false,
		},
		{
			name:        "empty content",
			content:     "",
			expectError: true,
			errorMsg:    "kubeconfig content cannot be empty",
		},
		{
			name:        "whitespace only content",
			content:     "   \n\t  ",
			expectError: true,
			errorMsg:    "kubeconfig content cannot be empty",
		},
		{
			name:        "invalid YAML",
			content:     "invalid: yaml: content: [",
			expectError: true,
			errorMsg:    "invalid YAML format",
		},
		{
			name: "missing apiVersion",
			content: `kind: Config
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
    token: example-token`,
			expectError: true,
			errorMsg:    "missing required field: apiVersion",
		},
		{
			name: "missing kind",
			content: `apiVersion: v1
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
    token: example-token`,
			expectError: true,
			errorMsg:    "missing required field: kind",
		},
		{
			name: "wrong kind",
			content: `apiVersion: v1
kind: Secret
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
    token: example-token`,
			expectError: true,
			errorMsg:    "kind must be 'Config'",
		},
		{
			name: "missing clusters",
			content: `apiVersion: v1
kind: Config
contexts:
- context:
    cluster: example-cluster
    user: example-user
  name: example-context
users:
- name: example-user
  user:
    token: example-token`,
			expectError: true,
			errorMsg:    "must contain at least one cluster",
		},
		{
			name: "missing contexts",
			content: `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://kubernetes.example.com
  name: example-cluster
users:
- name: example-user
  user:
    token: example-token`,
			expectError: true,
			errorMsg:    "must contain at least one context",
		},
		{
			name: "missing users",
			content: `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://kubernetes.example.com
  name: example-cluster
contexts:
- context:
    cluster: example-cluster
    user: example-user
  name: example-context`,
			expectError: true,
			errorMsg:    "must contain at least one user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := handler.ValidateKubeconfigContent(tt.content)
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error message to contain %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestKubeconfigHandler_CreateTempKubeconfig(t *testing.T) {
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

	t.Run("create temp file with valid content", func(t *testing.T) {
		tempPath, err := handler.CreateTempKubeconfig(validKubeconfig)
		if err != nil {
			t.Fatalf("expected no error but got: %v", err)
		}
		defer handler.CleanupTempKubeconfig(tempPath)

		// Verify file exists
		if _, err := os.Stat(tempPath); os.IsNotExist(err) {
			t.Errorf("temporary file was not created: %s", tempPath)
		}

		// Verify file permissions
		info, err := os.Stat(tempPath)
		if err != nil {
			t.Fatalf("failed to stat temporary file: %v", err)
		}
		if info.Mode().Perm() != 0600 {
			t.Errorf("expected file permissions 0600, got %o", info.Mode().Perm())
		}

		// Verify file content
		content, err := os.ReadFile(tempPath)
		if err != nil {
			t.Fatalf("failed to read temporary file: %v", err)
		}
		if string(content) != validKubeconfig {
			t.Errorf("file content doesn't match expected content")
		}

		// Verify filename pattern
		if !strings.Contains(filepath.Base(tempPath), "kubectl-ai-kubeconfig-") {
			t.Errorf("temporary file name doesn't match expected pattern: %s", tempPath)
		}
	})

	t.Run("fail with invalid content", func(t *testing.T) {
		_, err := handler.CreateTempKubeconfig("invalid yaml content")
		if err == nil {
			t.Errorf("expected error but got none")
		}
	})

	t.Run("fail with empty content", func(t *testing.T) {
		_, err := handler.CreateTempKubeconfig("")
		if err == nil {
			t.Errorf("expected error but got none")
		}
	})
}

func TestKubeconfigHandler_CleanupTempKubeconfig(t *testing.T) {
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

	t.Run("cleanup existing file", func(t *testing.T) {
		tempPath, err := handler.CreateTempKubeconfig(validKubeconfig)
		if err != nil {
			t.Fatalf("failed to create temp file: %v", err)
		}

		// Verify file exists
		if _, err := os.Stat(tempPath); os.IsNotExist(err) {
			t.Errorf("temporary file was not created: %s", tempPath)
		}

		// Cleanup file
		err = handler.CleanupTempKubeconfig(tempPath)
		if err != nil {
			t.Errorf("cleanup failed: %v", err)
		}

		// Verify file is gone
		if _, err := os.Stat(tempPath); !os.IsNotExist(err) {
			t.Errorf("temporary file still exists after cleanup: %s", tempPath)
		}
	})

	t.Run("cleanup non-existent file", func(t *testing.T) {
		err := handler.CleanupTempKubeconfig("/tmp/kubectl-ai-kubeconfig-nonexistent.yaml")
		if err != nil {
			t.Errorf("cleanup of non-existent file should not error: %v", err)
		}
	})

	t.Run("cleanup empty path", func(t *testing.T) {
		err := handler.CleanupTempKubeconfig("")
		if err != nil {
			t.Errorf("cleanup of empty path should not error: %v", err)
		}
	})

	t.Run("refuse to cleanup non-temp file", func(t *testing.T) {
		err := handler.CleanupTempKubeconfig("/etc/passwd")
		if err == nil {
			t.Errorf("expected error when trying to cleanup non-temp file")
		}
		if !strings.Contains(err.Error(), "refusing to delete") {
			t.Errorf("expected 'refusing to delete' error message, got: %v", err)
		}
	})
}
