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

func TestKubectl_RunWithKubeconfigParameter(t *testing.T) {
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

	ctx := context.Background()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	tests := []struct {
		name        string
		args        map[string]any
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid command and kubeconfig",
			args: map[string]any{
				"command":    "kubectl version --client",
				"kubeconfig": validKubeconfig,
			},
			expectError: false,
		},
		{
			name: "missing command",
			args: map[string]any{
				"kubeconfig": validKubeconfig,
			},
			expectError: true,
			errorMsg:    "kubectl command not provided",
		},
		{
			name: "nil command",
			args: map[string]any{
				"command":    nil,
				"kubeconfig": validKubeconfig,
			},
			expectError: true,
			errorMsg:    "kubectl command not provided or is nil",
		},
		{
			name: "non-string command",
			args: map[string]any{
				"command":    123,
				"kubeconfig": validKubeconfig,
			},
			expectError: true,
			errorMsg:    "kubectl command must be a string",
		},
		{
			name: "missing kubeconfig",
			args: map[string]any{
				"command": "kubectl version --client",
			},
			expectError: true,
			errorMsg:    "kubeconfig content is required but not provided",
		},
		{
			name: "nil kubeconfig",
			args: map[string]any{
				"command":    "kubectl version --client",
				"kubeconfig": nil,
			},
			expectError: true,
			errorMsg:    "kubeconfig content is required but not provided",
		},
		{
			name: "non-string kubeconfig",
			args: map[string]any{
				"command":    "kubectl version --client",
				"kubeconfig": 123,
			},
			expectError: true,
			errorMsg:    "kubeconfig content must be a string",
		},
		{
			name: "empty kubeconfig",
			args: map[string]any{
				"command":    "kubectl version --client",
				"kubeconfig": "",
			},
			expectError: true,
			errorMsg:    "kubeconfig content cannot be empty",
		},
		{
			name: "invalid kubeconfig YAML",
			args: map[string]any{
				"command":    "kubectl version --client",
				"kubeconfig": "invalid: yaml: content: [",
			},
			expectError: true,
			errorMsg:    "invalid YAML format",
		},
		{
			name: "invalid kubeconfig structure",
			args: map[string]any{
				"command": "kubectl version --client",
				"kubeconfig": `apiVersion: v1
kind: Secret
data:
  key: value`,
			},
			expectError: true,
			errorMsg:    "kind must be 'Config'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := kubectl.Run(ctx, tt.args)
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

func TestKubectl_FunctionDefinitionHasKubeconfigParameter(t *testing.T) {
	kubectl := &Kubectl{}
	funcDef := kubectl.FunctionDefinition()

	// Check that kubeconfig parameter exists
	kubeconfigParam, exists := funcDef.Parameters.Properties["kubeconfig"]
	if !exists {
		t.Errorf("kubeconfig parameter not found in function definition")
		return
	}

	// Check that kubeconfig parameter is a string
	if kubeconfigParam.Type != "string" {
		t.Errorf("expected kubeconfig parameter type to be 'string', got %s", kubeconfigParam.Type)
	}

	// Check that kubeconfig parameter has description
	if kubeconfigParam.Description == "" {
		t.Errorf("kubeconfig parameter should have a description")
	}

	// Check that kubeconfig is in required parameters
	requiredParams := funcDef.Parameters.Required
	kubeconfigRequired := false
	for _, param := range requiredParams {
		if param == "kubeconfig" {
			kubeconfigRequired = true
			break
		}
	}
	if !kubeconfigRequired {
		t.Errorf("kubeconfig should be a required parameter")
	}

	// Check that command is still required
	commandRequired := false
	for _, param := range requiredParams {
		if param == "command" {
			commandRequired = true
			break
		}
	}
	if !commandRequired {
		t.Errorf("command should still be a required parameter")
	}
}
