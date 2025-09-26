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
	"strings"
	"testing"
)

func TestComprehensiveErrorHandling(t *testing.T) {
	kubectl := &Kubectl{}
	bashTool := &BashTool{}

	ctx := context.Background()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	tests := []struct {
		name        string
		tool        Tool
		args        map[string]any
		expectError bool
		errorType   string
		errorMsg    string
	}{
		// Parameter validation errors
		{
			name:        "kubectl missing command parameter",
			tool:        kubectl,
			args:        map[string]any{"kubeconfig": validKubeconfig()},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubectl command not provided",
		},
		{
			name:        "kubectl missing kubeconfig parameter",
			tool:        kubectl,
			args:        map[string]any{"command": "kubectl version"},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubeconfig content is required but not provided",
		},
		{
			name:        "bash missing command parameter",
			tool:        bashTool,
			args:        map[string]any{"kubeconfig": validKubeconfig()},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "bash command not provided",
		},
		{
			name:        "bash missing kubeconfig parameter",
			tool:        bashTool,
			args:        map[string]any{"command": "echo test"},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubeconfig content is required but not provided",
		},

		// Type validation errors
		{
			name:        "kubectl non-string command",
			tool:        kubectl,
			args:        map[string]any{"command": 123, "kubeconfig": validKubeconfig()},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubectl command must be a string",
		},
		{
			name:        "kubectl non-string kubeconfig",
			tool:        kubectl,
			args:        map[string]any{"command": "kubectl version", "kubeconfig": 123},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubeconfig content must be a string",
		},
		{
			name:        "bash non-string command",
			tool:        bashTool,
			args:        map[string]any{"command": 123, "kubeconfig": validKubeconfig()},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "bash command must be a string",
		},
		{
			name:        "bash non-string kubeconfig",
			tool:        bashTool,
			args:        map[string]any{"command": "echo test", "kubeconfig": 123},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubeconfig content must be a string",
		},

		// Kubeconfig content validation errors
		{
			name:        "kubectl empty kubeconfig",
			tool:        kubectl,
			args:        map[string]any{"command": "kubectl version", "kubeconfig": ""},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubeconfig content cannot be empty",
		},
		{
			name:        "kubectl whitespace-only kubeconfig",
			tool:        kubectl,
			args:        map[string]any{"command": "kubectl version", "kubeconfig": "   \n\t  "},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubeconfig content cannot be empty",
		},
		{
			name:        "kubectl invalid YAML kubeconfig",
			tool:        kubectl,
			args:        map[string]any{"command": "kubectl version", "kubeconfig": "invalid: yaml: content: ["},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "invalid YAML format",
		},
		{
			name:        "bash empty kubeconfig",
			tool:        bashTool,
			args:        map[string]any{"command": "echo test", "kubeconfig": ""},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kubeconfig content cannot be empty",
		},
		{
			name:        "bash invalid YAML kubeconfig",
			tool:        bashTool,
			args:        map[string]any{"command": "echo test", "kubeconfig": "invalid: yaml: content: ["},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "invalid YAML format",
		},

		// Kubeconfig structure validation errors
		{
			name: "kubectl missing apiVersion",
			tool: kubectl,
			args: map[string]any{
				"command": "kubectl version",
				"kubeconfig": `kind: Config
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
			},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "missing required field: apiVersion",
		},
		{
			name: "kubectl wrong kind",
			tool: kubectl,
			args: map[string]any{
				"command": "kubectl version",
				"kubeconfig": `apiVersion: v1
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
			},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "kind must be 'Config'",
		},
		{
			name: "kubectl missing clusters",
			tool: kubectl,
			args: map[string]any{
				"command": "kubectl version",
				"kubeconfig": `apiVersion: v1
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
			},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "must contain at least one cluster",
		},
		{
			name: "kubectl missing contexts",
			tool: kubectl,
			args: map[string]any{
				"command": "kubectl version",
				"kubeconfig": `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://kubernetes.example.com
  name: example-cluster
users:
- name: example-user
  user:
    token: example-token`,
			},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "must contain at least one context",
		},
		{
			name: "kubectl missing users",
			tool: kubectl,
			args: map[string]any{
				"command": "kubectl version",
				"kubeconfig": `apiVersion: v1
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
			},
			expectError: true,
			errorType:   "validation",
			errorMsg:    "must contain at least one user",
		},

		// Interactive command blocking
		{
			name:        "kubectl edit command blocked",
			tool:        kubectl,
			args:        map[string]any{"command": "kubectl edit deployment myapp", "kubeconfig": validKubeconfig()},
			expectError: true,
			errorType:   "execution",
			errorMsg:    "interactive mode not supported",
		},
		{
			name:        "bash kubectl edit command blocked",
			tool:        bashTool,
			args:        map[string]any{"command": "kubectl edit deployment myapp", "kubeconfig": validKubeconfig()},
			expectError: true,
			errorType:   "execution",
			errorMsg:    "interactive mode not supported",
		},
		{
			name:        "bash kubectl port-forward command blocked",
			tool:        bashTool,
			args:        map[string]any{"command": "kubectl port-forward pod/mypod 8080:80", "kubeconfig": validKubeconfig()},
			expectError: true,
			errorType:   "execution",
			errorMsg:    "port-forwarding is not allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.tool.Run(ctx, tt.args)
			if err != nil {
				t.Fatalf("unexpected error from Run method: %v", err)
			}

			execResult, ok := result.(*ExecResult)
			if !ok {
				t.Fatalf("expected *ExecResult, got %T", result)
			}

			if tt.expectError {
				if execResult.Error == "" {
					t.Errorf("expected error but got none")
					return
				}
				if !strings.Contains(execResult.Error, tt.errorMsg) {
					t.Errorf("expected error message to contain %q, got %q", tt.errorMsg, execResult.Error)
				}
			} else {
				if execResult.Error != "" {
					t.Errorf("expected no error but got: %s", execResult.Error)
				}
			}
		})
	}
}

func TestErrorMessageConsistency(t *testing.T) {
	kubectl := &Kubectl{}
	bashTool := &BashTool{}

	ctx := context.Background()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	// Test that both tools return consistent error messages for similar scenarios
	testCases := []struct {
		name     string
		args     map[string]any
		errorMsg string
	}{
		{
			name:     "missing kubeconfig",
			args:     map[string]any{"command": "test"},
			errorMsg: "kubeconfig content is required but not provided",
		},
		{
			name:     "non-string kubeconfig",
			args:     map[string]any{"command": "test", "kubeconfig": 123},
			errorMsg: "kubeconfig content must be a string",
		},
		{
			name:     "empty kubeconfig",
			args:     map[string]any{"command": "test", "kubeconfig": ""},
			errorMsg: "kubeconfig content cannot be empty",
		},
		{
			name:     "invalid YAML kubeconfig",
			args:     map[string]any{"command": "test", "kubeconfig": "invalid: yaml: ["},
			errorMsg: "invalid YAML format",
		},
	}

	for _, tc := range testCases {
		t.Run("kubectl_"+tc.name, func(t *testing.T) {
			result, err := kubectl.Run(ctx, tc.args)
			if err != nil {
				t.Fatalf("unexpected error from Run method: %v", err)
			}

			execResult, ok := result.(*ExecResult)
			if !ok {
				t.Fatalf("expected *ExecResult, got %T", result)
			}

			if !strings.Contains(execResult.Error, tc.errorMsg) {
				t.Errorf("expected kubectl error to contain %q, got %q", tc.errorMsg, execResult.Error)
			}
		})

		t.Run("bash_"+tc.name, func(t *testing.T) {
			result, err := bashTool.Run(ctx, tc.args)
			if err != nil {
				t.Fatalf("unexpected error from Run method: %v", err)
			}

			execResult, ok := result.(*ExecResult)
			if !ok {
				t.Fatalf("expected *ExecResult, got %T", result)
			}

			if !strings.Contains(execResult.Error, tc.errorMsg) {
				t.Errorf("expected bash error to contain %q, got %q", tc.errorMsg, execResult.Error)
			}
		})
	}
}

func TestValidationEdgeCases(t *testing.T) {
	handler := NewKubeconfigHandler()

	tests := []struct {
		name        string
		content     string
		expectError bool
		errorMsg    string
	}{
		{
			name:        "kubeconfig with extra fields",
			content:     validKubeconfig() + "\nextraField: value",
			expectError: false,
		},
		{
			name: "kubeconfig with minimal valid structure",
			content: `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://k8s.example.com
  name: test
contexts:
- context:
    cluster: test
    user: test
  name: test
users:
- name: test
  user: {}`,
			expectError: false,
		},
		{
			name: "kubeconfig with empty user object",
			content: `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://k8s.example.com
  name: test
contexts:
- context:
    cluster: test
    user: test
  name: test
users:
- name: test
  user: {}`,
			expectError: false,
		},
		{
			name: "kubeconfig with complex nested structure",
			content: `apiVersion: v1
kind: Config
clusters:
- cluster:
    certificate-authority-data: LS0tLS1CRUdJTi...
    server: https://k8s.example.com
  name: test
contexts:
- context:
    cluster: test
    namespace: default
    user: test
  name: test
users:
- name: test
  user:
    client-certificate-data: LS0tLS1CRUdJTi...
    client-key-data: LS0tLS1CRUdJTi...
current-context: test
preferences:
  colors: true`,
			expectError: false,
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

// Helper function to create a valid kubeconfig for testing
func validKubeconfig() string {
	return `apiVersion: v1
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
}
