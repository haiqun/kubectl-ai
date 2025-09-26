# Requirements Document

## Introduction

This feature aims to modify the kubectl-ai project to support passing kubeconfig content as a required string parameter when running as an MCP service. Currently, the project uses fixed kubeconfig paths or environment variables, but when used as an MCP service, it should accept kubeconfig content directly as a mandatory parameter for each tool invocation.

## Requirements

### Requirement 1

**User Story:** As a developer using kubectl-ai as an MCP service, I want to pass kubeconfig content as a string parameter to each tool call, so that I can specify the exact Kubernetes cluster configuration without relying on file system paths.

#### Acceptance Criteria

1. WHEN any kubectl or bash tool is invoked through the MCP service THEN the system SHALL require a `kubeconfig` parameter containing the kubeconfig content as a string
2. WHEN the `kubeconfig` parameter is provided THEN the system SHALL create a temporary kubeconfig file with the provided content for the tool execution
3. IF the `kubeconfig` parameter is missing or empty THEN the system SHALL return an error and refuse to execute the tool

### Requirement 2

**User Story:** As a developer calling MCP tools, I want to receive clear error messages when kubeconfig is not provided, so that I can understand what parameters are required for successful tool execution.

#### Acceptance Criteria

1. WHEN a tool is called without the `kubeconfig` parameter THEN the system SHALL return an error message indicating that kubeconfig content is required
2. WHEN the `kubeconfig` parameter contains invalid YAML content THEN the system SHALL return an error message indicating the kubeconfig format is invalid
3. WHEN the `kubeconfig` parameter is an empty string THEN the system SHALL return an error message indicating that kubeconfig content cannot be empty

### Requirement 3

**User Story:** As a system administrator, I want the MCP service to securely handle kubeconfig content, so that sensitive cluster credentials are properly managed during tool execution.

#### Acceptance Criteria

1. WHEN kubeconfig content is received THEN the system SHALL create a temporary file with appropriate permissions (600) to store the kubeconfig
2. WHEN tool execution is complete THEN the system SHALL automatically clean up the temporary kubeconfig file
3. WHEN multiple tools are executed concurrently THEN each SHALL use its own isolated temporary kubeconfig file

### Requirement 4

**User Story:** As a developer using the MCP service, I want all kubectl and bash tools to consistently use the provided kubeconfig content, so that all Kubernetes operations target the correct cluster.

#### Acceptance Criteria

1. WHEN kubectl tools are invoked THEN they SHALL use the temporary kubeconfig file created from the provided content
2. WHEN bash tools are invoked THEN they SHALL have the KUBECONFIG environment variable set to the temporary kubeconfig file path
3. WHEN tools validate kubeconfig content THEN they SHALL verify the YAML structure before creating the temporary file