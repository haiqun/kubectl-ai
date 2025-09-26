# Design Document

## Overview

This design modifies the kubectl-ai MCP service to accept kubeconfig content as a required string parameter for each tool invocation, rather than relying on file paths or environment variables. The system will create temporary kubeconfig files from the provided content and ensure proper cleanup after tool execution.

## Architecture

The solution involves modifying the MCP tool handling system to:

1. **Parameter Validation**: Add kubeconfig content validation to all kubectl and bash tools
2. **Temporary File Management**: Create secure temporary kubeconfig files from string content
3. **Context Propagation**: Pass temporary file paths through the existing context system
4. **Cleanup Management**: Ensure automatic cleanup of temporary files after tool execution

## Components and Interfaces

### 1. Tool Parameter Schema Updates

**Modified Components:**
- `pkg/tools/kubectl_tool.go` - Add kubeconfig parameter to FunctionDefinition
- `pkg/tools/bash_tool.go` - Add kubeconfig parameter to FunctionDefinition

**Changes:**
```go
// Add to both kubectl and bash tool FunctionDefinition
"kubeconfig": {
    Type: gollm.TypeString,
    Description: "The complete kubeconfig content as a YAML string. This parameter is required for all Kubernetes operations.",
}
```

### 2. Kubeconfig Content Handler

**New Component:** `pkg/tools/kubeconfig_handler.go`

**Responsibilities:**
- Validate kubeconfig YAML content
- Create temporary kubeconfig files with secure permissions (600)
- Generate unique temporary file names to avoid conflicts
- Provide cleanup functionality

**Interface:**
```go
type KubeconfigHandler interface {
    CreateTempKubeconfig(content string) (string, error)
    ValidateKubeconfigContent(content string) error
    CleanupTempKubeconfig(path string) error
}
```

### 3. Tool Execution Flow Updates

**Modified Components:**
- `pkg/tools/kubectl_tool.go` - Update Run method to handle kubeconfig parameter
- `pkg/tools/bash_tool.go` - Update Run method to handle kubeconfig parameter

**Execution Flow:**
1. Validate kubeconfig parameter exists and is non-empty
2. Validate kubeconfig YAML structure
3. Create temporary kubeconfig file from content
4. Set temporary file path in context
5. Execute tool with temporary kubeconfig
6. Clean up temporary file after execution

### 4. MCP Server Integration

**Modified Components:**
- `cmd/mcp.go` - Update tool call handling to support new parameter requirements

**Changes:**
- No changes needed to MCP server itself, as it already passes through tool parameters
- Tool schema changes will automatically be reflected in MCP tool definitions

## Data Models

### Kubeconfig Content Validation

```go
type KubeconfigValidator struct {
    // Validates basic YAML structure
    // Checks for required fields (clusters, contexts, users)
    // Ensures content is not empty
}
```

### Temporary File Management

```go
type TempKubeconfigManager struct {
    // Creates files in system temp directory
    // Uses secure file permissions (0600)
    // Generates unique filenames with kubectl-ai prefix
    // Tracks created files for cleanup
}
```

## Error Handling

### Parameter Validation Errors

1. **Missing kubeconfig parameter**: Return clear error message indicating required parameter
2. **Empty kubeconfig content**: Return error indicating content cannot be empty
3. **Invalid YAML structure**: Return error with YAML parsing details
4. **Invalid kubeconfig format**: Return error indicating missing required kubeconfig fields

### File System Errors

1. **Temporary file creation failure**: Return error with file system details
2. **Permission errors**: Return error indicating file permission issues
3. **Cleanup failures**: Log warnings but don't fail tool execution

### Error Response Format

```go
type ToolError struct {
    Type    string `json:"type"`    // "validation", "filesystem", "execution"
    Message string `json:"message"` // Human-readable error message
    Details string `json:"details"` // Technical details for debugging
}
```

## Testing Strategy

### Unit Tests

1. **Kubeconfig Validation Tests**
   - Test valid kubeconfig YAML content
   - Test invalid YAML structure
   - Test missing required fields
   - Test empty content handling

2. **Temporary File Management Tests**
   - Test file creation with correct permissions
   - Test unique filename generation
   - Test cleanup functionality
   - Test concurrent file creation

3. **Tool Parameter Tests**
   - Test kubectl tool with kubeconfig parameter
   - Test bash tool with kubeconfig parameter
   - Test error handling for missing parameters
   - Test error handling for invalid content

### Integration Tests

1. **MCP Service Tests**
   - Test tool invocation with valid kubeconfig
   - Test tool invocation with invalid kubeconfig
   - Test tool invocation without kubeconfig parameter
   - Test concurrent tool executions with different kubeconfigs

2. **End-to-End Tests**
   - Test complete kubectl command execution with kubeconfig content
   - Test bash command execution with kubectl using kubeconfig content
   - Test cleanup after successful execution
   - Test cleanup after failed execution

### Security Tests

1. **File Permission Tests**
   - Verify temporary files have 600 permissions
   - Test that other users cannot read temporary kubeconfig files

2. **Cleanup Tests**
   - Verify temporary files are removed after execution
   - Test cleanup in error scenarios
   - Test cleanup with concurrent executions

## Implementation Notes

### Backward Compatibility

- This change is only for MCP service mode (`--mcp-server`)
- Regular kubectl-ai usage (non-MCP) remains unchanged
- Existing MCP clients will need to update to provide kubeconfig parameter

### Security Considerations

- Temporary kubeconfig files use restrictive permissions (600)
- Files are created in system temp directory with unique names
- Automatic cleanup prevents credential leakage
- No kubeconfig content is logged or persisted

### Performance Considerations

- Temporary file creation adds minimal overhead
- File cleanup is performed synchronously to ensure security
- Concurrent executions use separate temporary files
- No caching of kubeconfig content for security reasons

### Deployment Considerations

- No additional dependencies required
- Works with existing MCP server modes (stdio, sse)
- Compatible with all existing kubectl-ai tool functionality
- Requires MCP clients to update their tool invocation patterns