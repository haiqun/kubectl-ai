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

	"github.com/GoogleCloudPlatform/kubectl-ai/gollm"
)

// TestMCPToolSchemaIntegration tests that the tool schemas are properly configured for MCP
func TestMCPToolSchemaIntegration(t *testing.T) {
	kubectl := &Kubectl{}
	bashTool := &BashTool{}

	t.Run("kubectl tool schema has required kubeconfig parameter", func(t *testing.T) {
		funcDef := kubectl.FunctionDefinition()

		// Verify kubeconfig parameter exists
		kubeconfigParam, exists := funcDef.Parameters.Properties["kubeconfig"]
		if !exists {
			t.Errorf("kubeconfig parameter not found in kubectl tool schema")
			return
		}

		// Verify parameter type
		if kubeconfigParam.Type != gollm.TypeString {
			t.Errorf("expected kubeconfig parameter type to be string, got %s", kubeconfigParam.Type)
		}

		// Verify parameter description
		if kubeconfigParam.Description == "" {
			t.Errorf("kubeconfig parameter should have a description")
		}

		// Verify kubeconfig is required
		kubeconfigRequired := false
		for _, param := range funcDef.Parameters.Required {
			if param == "kubeconfig" {
				kubeconfigRequired = true
				break
			}
		}
		if !kubeconfigRequired {
			t.Errorf("kubeconfig should be a required parameter")
		}

		// Verify command is still required
		commandRequired := false
		for _, param := range funcDef.Parameters.Required {
			if param == "command" {
				commandRequired = true
				break
			}
		}
		if !commandRequired {
			t.Errorf("command should still be a required parameter")
		}
	})

	t.Run("bash tool schema has required kubeconfig parameter", func(t *testing.T) {
		funcDef := bashTool.FunctionDefinition()

		// Verify kubeconfig parameter exists
		kubeconfigParam, exists := funcDef.Parameters.Properties["kubeconfig"]
		if !exists {
			t.Errorf("kubeconfig parameter not found in bash tool schema")
			return
		}

		// Verify parameter type
		if kubeconfigParam.Type != gollm.TypeString {
			t.Errorf("expected kubeconfig parameter type to be string, got %s", kubeconfigParam.Type)
		}

		// Verify parameter description
		if kubeconfigParam.Description == "" {
			t.Errorf("kubeconfig parameter should have a description")
		}

		// Verify kubeconfig is required
		kubeconfigRequired := false
		for _, param := range funcDef.Parameters.Required {
			if param == "kubeconfig" {
				kubeconfigRequired = true
				break
			}
		}
		if !kubeconfigRequired {
			t.Errorf("kubeconfig should be a required parameter")
		}

		// Verify command is still required
		commandRequired := false
		for _, param := range funcDef.Parameters.Required {
			if param == "command" {
				commandRequired = true
				break
			}
		}
		if !commandRequired {
			t.Errorf("command should still be a required parameter")
		}
	})
}

// TestMCPToolInvocationWithValidKubeconfig tests tool invocation with valid kubeconfig
func TestMCPToolInvocationWithValidKubeconfig(t *testing.T) {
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

	t.Run("kubectl tool invocation with valid kubeconfig", func(t *testing.T) {
		args := map[string]any{
			"command":    "kubectl version --client",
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

		// The command might fail (kubectl not available), but it should not fail due to kubeconfig issues
		if execResult.Error != "" && strings.Contains(execResult.Error, "kubeconfig") {
			t.Errorf("unexpected kubeconfig-related error: %s", execResult.Error)
		}
	})

	t.Run("bash tool invocation with valid kubeconfig", func(t *testing.T) {
		args := map[string]any{
			"command":    "echo 'MCP test successful'",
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

		if !strings.Contains(execResult.Stdout, "MCP test successful") {
			t.Errorf("expected output to contain 'MCP test successful', got: %s", execResult.Stdout)
		}
	})
}

// TestMCPToolInvocationWithInvalidKubeconfig tests tool invocation with invalid kubeconfig
func TestMCPToolInvocationWithInvalidKubeconfig(t *testing.T) {
	kubectl := &Kubectl{}
	bashTool := &BashTool{}

	ctx := context.Background()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	invalidKubeconfigTests := []struct {
		name        string
		kubeconfig  string
		expectedErr string
	}{
		{
			name:        "empty kubeconfig",
			kubeconfig:  "",
			expectedErr: "kubeconfig content cannot be empty",
		},
		{
			name:        "invalid YAML",
			kubeconfig:  "invalid: yaml: content: [",
			expectedErr: "invalid YAML format",
		},
		{
			name: "missing kind",
			kubeconfig: `apiVersion: v1
clusters:
- cluster:
    server: https://kubernetes.example.com
  name: example-cluster`,
			expectedErr: "missing required field: kind",
		},
		{
			name: "wrong kind",
			kubeconfig: `apiVersion: v1
kind: Secret
data:
  key: value`,
			expectedErr: "kind must be 'Config'",
		},
	}

	for _, tt := range invalidKubeconfigTests {
		t.Run("kubectl_"+tt.name, func(t *testing.T) {
			args := map[string]any{
				"command":    "kubectl version --client",
				"kubeconfig": tt.kubeconfig,
			}

			result, err := kubectl.Run(ctx, args)
			if err != nil {
				t.Fatalf("unexpected error from kubectl.Run: %v", err)
			}

			execResult, ok := result.(*ExecResult)
			if !ok {
				t.Fatalf("expected *ExecResult, got %T", result)
			}

			if execResult.Error == "" {
				t.Errorf("expected error but got none")
				return
			}

			if !strings.Contains(execResult.Error, tt.expectedErr) {
				t.Errorf("expected error to contain %q, got %q", tt.expectedErr, execResult.Error)
			}
		})

		t.Run("bash_"+tt.name, func(t *testing.T) {
			args := map[string]any{
				"command":    "echo 'test'",
				"kubeconfig": tt.kubeconfig,
			}

			result, err := bashTool.Run(ctx, args)
			if err != nil {
				t.Fatalf("unexpected error from bashTool.Run: %v", err)
			}

			execResult, ok := result.(*ExecResult)
			if !ok {
				t.Fatalf("expected *ExecResult, got %T", result)
			}

			if execResult.Error == "" {
				t.Errorf("expected error but got none")
				return
			}

			if !strings.Contains(execResult.Error, tt.expectedErr) {
				t.Errorf("expected error to contain %q, got %q", tt.expectedErr, execResult.Error)
			}
		})
	}
}

// TestMCPToolInvocationWithoutKubeconfig tests tool invocation without kubeconfig parameter
func TestMCPToolInvocationWithoutKubeconfig(t *testing.T) {
	kubectl := &Kubectl{}
	bashTool := &BashTool{}

	ctx := context.Background()
	ctx = context.WithValue(ctx, WorkDirKey, "/tmp")

	t.Run("kubectl tool invocation without kubeconfig", func(t *testing.T) {
		args := map[string]any{
			"command": "kubectl version --client",
		}

		result, err := kubectl.Run(ctx, args)
		if err != nil {
			t.Fatalf("unexpected error from kubectl.Run: %v", err)
		}

		execResult, ok := result.(*ExecResult)
		if !ok {
			t.Fatalf("expected *ExecResult, got %T", result)
		}

		if execResult.Error == "" {
			t.Errorf("expected error but got none")
			return
		}

		expectedErr := "kubeconfig content is required but not provided"
		if !strings.Contains(execResult.Error, expectedErr) {
			t.Errorf("expected error to contain %q, got %q", expectedErr, execResult.Error)
		}
	})

	t.Run("bash tool invocation without kubeconfig", func(t *testing.T) {
		args := map[string]any{
			"command": "echo 'test'",
		}

		result, err := bashTool.Run(ctx, args)
		if err != nil {
			t.Fatalf("unexpected error from bashTool.Run: %v", err)
		}

		execResult, ok := result.(*ExecResult)
		if !ok {
			t.Fatalf("expected *ExecResult, got %T", result)
		}

		if execResult.Error == "" {
			t.Errorf("expected error but got none")
			return
		}

		expectedErr := "kubeconfig content is required but not provided"
		if !strings.Contains(execResult.Error, expectedErr) {
			t.Errorf("expected error to contain %q, got %q", expectedErr, execResult.Error)
		}
	})
}

// TestMCPToolParameterValidation tests parameter validation for MCP tool invocations
func TestMCPToolParameterValidation(t *testing.T) {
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

	parameterTests := []struct {
		name        string
		args        map[string]any
		expectedErr string
	}{
		{
			name:        "nil command",
			args:        map[string]any{"command": nil, "kubeconfig": validKubeconfig},
			expectedErr: "command not provided or is nil",
		},
		{
			name:        "non-string command",
			args:        map[string]any{"command": 123, "kubeconfig": validKubeconfig},
			expectedErr: "command must be a string",
		},
		{
			name:        "nil kubeconfig",
			args:        map[string]any{"command": "test", "kubeconfig": nil},
			expectedErr: "kubeconfig content is required but not provided",
		},
		{
			name:        "non-string kubeconfig",
			args:        map[string]any{"command": "test", "kubeconfig": 123},
			expectedErr: "kubeconfig content must be a string",
		},
	}

	for _, tt := range parameterTests {
		t.Run("kubectl_"+tt.name, func(t *testing.T) {
			result, err := kubectl.Run(ctx, tt.args)
			if err != nil {
				t.Fatalf("unexpected error from kubectl.Run: %v", err)
			}

			execResult, ok := result.(*ExecResult)
			if !ok {
				t.Fatalf("expected *ExecResult, got %T", result)
			}

			if execResult.Error == "" {
				t.Errorf("expected error but got none")
				return
			}

			if !strings.Contains(execResult.Error, tt.expectedErr) {
				t.Errorf("expected error to contain %q, got %q", tt.expectedErr, execResult.Error)
			}
		})

		t.Run("bash_"+tt.name, func(t *testing.T) {
			result, err := bashTool.Run(ctx, tt.args)
			if err != nil {
				t.Fatalf("unexpected error from bashTool.Run: %v", err)
			}

			execResult, ok := result.(*ExecResult)
			if !ok {
				t.Fatalf("expected *ExecResult, got %T", result)
			}

			if execResult.Error == "" {
				t.Errorf("expected error but got none")
				return
			}

			if !strings.Contains(execResult.Error, tt.expectedErr) {
				t.Errorf("expected error to contain %q, got %q", tt.expectedErr, execResult.Error)
			}
		})
	}
}

// TestMCPToolEnvironmentVariableSetup tests that KUBECONFIG environment variable is properly set
func TestMCPToolEnvironmentVariableSetup(t *testing.T) {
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

	t.Run("KUBECONFIG environment variable is set correctly", func(t *testing.T) {
		args := map[string]any{
			"command":    "env | grep KUBECONFIG || echo 'KUBECONFIG not found'",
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
			return
		}

		// Check that KUBECONFIG environment variable is set
		if !strings.Contains(execResult.Stdout, "KUBECONFIG=") {
			t.Errorf("expected KUBECONFIG environment variable to be set, got output: %s", execResult.Stdout)
		}

		// Check that it points to a temporary file with our pattern
		if !strings.Contains(execResult.Stdout, "kubectl-ai-kubeconfig-") {
			t.Errorf("expected KUBECONFIG to point to temporary file with kubectl-ai pattern, got: %s", execResult.Stdout)
		}
	})
}
