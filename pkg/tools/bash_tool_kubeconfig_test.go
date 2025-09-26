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

func TestBashTool_RunWithKubeconfigParameter(t *testing.T) {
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

	tests := []struct {
		name        string
		args        map[string]any
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid command and kubeconfig",
			args: map[string]any{
				"command":    "echo 'test'",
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
			errorMsg:    "bash command not provided",
		},
		{
			name: "nil command",
			args: map[string]any{
				"command":    nil,
				"kubeconfig": validKubeconfig,
			},
			expectError: true,
			errorMsg:    "bash command not provided or is nil",
		},
		{
			name: "non-string command",
			args: map[string]any{
				"command":    123,
				"kubeconfig": validKubeconfig,
			},
			expectError: true,
			errorMsg:    "bash command must be a string",
		},
		{
			name: "missing kubeconfig",
			args: map[string]any{
				"command": "echo 'test'",
			},
			expectError: true,
			errorMsg:    "kubeconfig content is required but not provided",
		},
		{
			name: "nil kubeconfig",
			args: map[string]any{
				"command":    "echo 'test'",
				"kubeconfig": nil,
			},
			expectError: true,
			errorMsg:    "kubeconfig content is required but not provided",
		},
		{
			name: "non-string kubeconfig",
			args: map[string]any{
				"command":    "echo 'test'",
				"kubeconfig": 123,
			},
			expectError: true,
			errorMsg:    "kubeconfig content must be a string",
		},
		{
			name: "empty kubeconfig",
			args: map[string]any{
				"command":    "echo 'test'",
				"kubeconfig": "",
			},
			expectError: true,
			errorMsg:    "kubeconfig content cannot be empty",
		},
		{
			name: "invalid kubeconfig YAML",
			args: map[string]any{
				"command":    "echo 'test'",
				"kubeconfig": "invalid: yaml: content: [",
			},
			expectError: true,
			errorMsg:    "invalid YAML format",
		},
		{
			name: "invalid kubeconfig structure",
			args: map[string]any{
				"command": "echo 'test'",
				"kubeconfig": `apiVersion: v1
kind: Secret
data:
  key: value`,
			},
			expectError: true,
			errorMsg:    "kind must be 'Config'",
		},
		{
			name: "kubectl edit command blocked",
			args: map[string]any{
				"command":    "kubectl edit deployment myapp",
				"kubeconfig": validKubeconfig,
			},
			expectError: true,
			errorMsg:    "interactive mode not supported for kubectl",
		},
		{
			name: "kubectl port-forward command blocked",
			args: map[string]any{
				"command":    "kubectl port-forward pod/mypod 8080:80",
				"kubeconfig": validKubeconfig,
			},
			expectError: true,
			errorMsg:    "port-forwarding is not allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := bashTool.Run(ctx, tt.args)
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

func TestBashTool_FunctionDefinitionHasKubeconfigParameter(t *testing.T) {
	bashTool := &BashTool{}
	funcDef := bashTool.FunctionDefinition()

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

func TestBashTool_KubeconfigEnvironmentVariable(t *testing.T) {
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

	args := map[string]any{
		"command":    "env | grep KUBECONFIG",
		"kubeconfig": validKubeconfig,
	}

	result, err := bashTool.Run(ctx, args)
	if err != nil {
		t.Fatalf("unexpected error from Run method: %v", err)
	}

	execResult, ok := result.(*ExecResult)
	if !ok {
		t.Fatalf("expected *ExecResult, got %T", result)
	}

	if execResult.Error != "" {
		t.Errorf("expected no error but got: %s", execResult.Error)
		return
	}

	// Check that KUBECONFIG environment variable is set
	if !strings.Contains(execResult.Stdout, "KUBECONFIG=") {
		t.Errorf("expected KUBECONFIG environment variable to be set in command output, got: %s", execResult.Stdout)
	}

	// Check that the KUBECONFIG path contains our temporary file pattern
	if !strings.Contains(execResult.Stdout, "kubectl-ai-kubeconfig-") {
		t.Errorf("expected KUBECONFIG to point to temporary file with kubectl-ai pattern, got: %s", execResult.Stdout)
	}
}
