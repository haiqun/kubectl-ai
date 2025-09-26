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
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sigs.k8s.io/yaml"
)

// KubeconfigHandler manages temporary kubeconfig files from string content
type KubeconfigHandler interface {
	CreateTempKubeconfig(content string) (string, error)
	ValidateKubeconfigContent(content string) error
	CleanupTempKubeconfig(path string) error
}

// kubeconfigHandler implements KubeconfigHandler interface
type kubeconfigHandler struct{}

// NewKubeconfigHandler creates a new kubeconfig handler instance
func NewKubeconfigHandler() KubeconfigHandler {
	return &kubeconfigHandler{}
}

// KubeconfigStructure represents the basic structure of a kubeconfig file
type KubeconfigStructure struct {
	APIVersion     string           `yaml:"apiVersion"`
	Kind           string           `yaml:"kind"`
	Clusters       []map[string]any `yaml:"clusters"`
	Contexts       []map[string]any `yaml:"contexts"`
	Users          []map[string]any `yaml:"users"`
	CurrentContext string           `yaml:"current-context"`
	Preferences    map[string]any   `yaml:"preferences,omitempty"`
}

// ValidateKubeconfigContent validates that the provided content is valid kubeconfig YAML
func (h *kubeconfigHandler) ValidateKubeconfigContent(content string) error {
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("kubeconfig content cannot be empty")
	}

	// First, validate that it's valid YAML
	var rawConfig map[string]any
	if err := yaml.Unmarshal([]byte(content), &rawConfig); err != nil {
		return fmt.Errorf("invalid YAML format in kubeconfig: %w", err)
	}

	// Then validate kubeconfig structure
	var config KubeconfigStructure
	if err := yaml.Unmarshal([]byte(content), &config); err != nil {
		return fmt.Errorf("invalid kubeconfig structure: %w", err)
	}

	// Validate required fields
	if config.APIVersion == "" {
		return fmt.Errorf("kubeconfig missing required field: apiVersion")
	}

	if config.Kind == "" {
		return fmt.Errorf("kubeconfig missing required field: kind")
	}

	if config.Kind != "Config" {
		return fmt.Errorf("kubeconfig kind must be 'Config', got: %s", config.Kind)
	}

	if len(config.Clusters) == 0 {
		return fmt.Errorf("kubeconfig must contain at least one cluster")
	}

	if len(config.Contexts) == 0 {
		return fmt.Errorf("kubeconfig must contain at least one context")
	}

	if len(config.Users) == 0 {
		return fmt.Errorf("kubeconfig must contain at least one user")
	}

	return nil
}

// CreateTempKubeconfig creates a temporary kubeconfig file from the provided content
func (h *kubeconfigHandler) CreateTempKubeconfig(content string) (string, error) {
	// Validate content first
	if err := h.ValidateKubeconfigContent(content); err != nil {
		return "", err
	}

	// Create temporary file with secure permissions
	tempFile, err := os.CreateTemp("", "kubectl-ai-kubeconfig-*.yaml")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary kubeconfig file: %w", err)
	}

	// Set restrictive permissions (readable/writable by owner only)
	if err := tempFile.Chmod(0600); err != nil {
		tempFile.Close()
		os.Remove(tempFile.Name())
		return "", fmt.Errorf("failed to set kubeconfig file permissions: %w", err)
	}

	// Write kubeconfig content to file
	if _, err := tempFile.WriteString(content); err != nil {
		tempFile.Close()
		os.Remove(tempFile.Name())
		return "", fmt.Errorf("failed to write kubeconfig content: %w", err)
	}

	// Close the file
	if err := tempFile.Close(); err != nil {
		os.Remove(tempFile.Name())
		return "", fmt.Errorf("failed to close temporary kubeconfig file: %w", err)
	}

	return tempFile.Name(), nil
}

// CleanupTempKubeconfig removes the temporary kubeconfig file
func (h *kubeconfigHandler) CleanupTempKubeconfig(path string) error {
	if path == "" {
		return nil // Nothing to clean up
	}

	// Verify this looks like a temporary file we created
	if !strings.Contains(filepath.Base(path), "kubectl-ai-kubeconfig-") {
		return fmt.Errorf("refusing to delete file that doesn't appear to be a kubectl-ai temporary kubeconfig: %s", path)
	}

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove temporary kubeconfig file %s: %w", path, err)
	}

	return nil
}
