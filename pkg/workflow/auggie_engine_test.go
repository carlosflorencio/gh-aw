//go:build !integration

package workflow

import (
	"strings"
	"testing"

	"github.com/github/gh-aw/pkg/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAuggieEngine(t *testing.T) {
	engine := NewAuggieEngine()
	require.NotNil(t, engine, "NewAuggieEngine should return a non-nil engine")
	assert.Equal(t, "auggie", engine.GetID(), "Engine ID should be 'auggie'")
	assert.Equal(t, "Auggie CLI", engine.GetDisplayName(), "Display name should be 'Auggie CLI'")
	assert.True(t, engine.IsExperimental(), "Auggie engine should be experimental")
	capabilities := engine.GetCapabilities()
	assert.False(t, capabilities.ToolsAllowlist, "Auggie should not advertise a generic tools allowlist")
	assert.False(t, capabilities.MaxTurns, "Auggie has no native max-turns flag")
	assert.True(t, capabilities.WebSearch, "Auggie has built-in web-search/web-fetch tools")
}

func TestAuggieEngine_GetRequiredSecretNames(t *testing.T) {
	engine := NewAuggieEngine()
	workflowData := &WorkflowData{Name: "test-workflow"}
	secrets := engine.GetRequiredSecretNames(workflowData)
	assert.Contains(t, secrets, constants.AuggieSessionAuthEnvVar,
		"Required secrets should include AUGMENT_SESSION_AUTH")
}

func TestAuggieEngine_GetAgentManifestFiles(t *testing.T) {
	engine := NewAuggieEngine()
	files := engine.GetAgentManifestFiles()
	assert.Contains(t, files, "AGENTS.md", "Manifest files should include AGENTS.md")
}

func TestAuggieEngine_GetAgentManifestPathPrefixes(t *testing.T) {
	engine := NewAuggieEngine()
	prefixes := engine.GetAgentManifestPathPrefixes()
	assert.Contains(t, prefixes, ".augment/", "Path prefixes should include .augment/")
}

func TestAuggieEngine_GetDeclaredOutputFiles(t *testing.T) {
	engine := NewAuggieEngine()
	files := engine.GetDeclaredOutputFiles()
	assert.Empty(t, files, "Declared output files should be empty by default")
}

func TestAuggieEngine_GetInstallationSteps_NoCustomCommand(t *testing.T) {
	engine := NewAuggieEngine()
	workflowData := &WorkflowData{
		Name:         "test-workflow",
		EngineConfig: &EngineConfig{ID: "auggie"},
	}
	steps := engine.GetInstallationSteps(workflowData)
	require.NotEmpty(t, steps, "Installation steps should not be empty")

	var rendered strings.Builder
	for _, step := range steps {
		rendered.WriteString(strings.Join(step, "\n"))
		rendered.WriteString("\n")
	}
	out := rendered.String()
	assert.Contains(t, out, "@augmentcode/auggie",
		"Installation steps should install @augmentcode/auggie")
	assert.Contains(t, out, "Verify Auggie CLI installation",
		"Installation steps should include a version-verification step")
	assert.NotContains(t, out, "NPM_CONFIG_MIN_RELEASE_AGE",
		"Auggie installation should not set the npm release-age cooldown")
}

func TestAuggieEngine_GetInstallationSteps_WithCustomCommand(t *testing.T) {
	engine := NewAuggieEngine()
	workflowData := &WorkflowData{
		Name:         "test-workflow",
		EngineConfig: &EngineConfig{ID: "auggie", Command: "/custom/auggie"},
	}
	steps := engine.GetInstallationSteps(workflowData)
	assert.Empty(t, steps, "Installation steps should be skipped when custom command is set")
}

func TestAuggieEngine_GetExecutionSteps_Basic(t *testing.T) {
	engine := NewAuggieEngine()
	workflowData := &WorkflowData{
		Name:         "test-workflow",
		EngineConfig: &EngineConfig{ID: "auggie"},
		ParsedTools:  NewTools(map[string]any{}),
	}
	steps := engine.GetExecutionSteps(workflowData, "/tmp/gh-aw/agent-stdio.log")
	require.Len(t, steps, 1, "Should produce exactly one execution step")

	stepText := strings.Join(steps[0], "\n")
	assert.Contains(t, stepText, "Execute Auggie CLI", "Step should be named 'Execute Auggie CLI'")
	assert.Contains(t, stepText, "--print", "Step should use --print for non-interactive mode")
	assert.Contains(t, stepText, "--quiet", "Step should use --quiet to suppress intermediate output")
	assert.Contains(t, stepText, "agentic_execution", "Step should have agentic_execution id")
	assert.Contains(t, stepText, constants.AuggieSessionAuthEnvVar,
		"Step env should reference AUGMENT_SESSION_AUTH")
	assert.NotContains(t, stepText, "--mcp-config",
		"Step should not pass --mcp-config when no MCP servers are configured")
}

func TestAuggieEngine_GetExecutionSteps_WithModel(t *testing.T) {
	engine := NewAuggieEngine()
	workflowData := &WorkflowData{
		Name:         "test-workflow",
		EngineConfig: &EngineConfig{ID: "auggie", Model: "sonnet"},
		ParsedTools:  NewTools(map[string]any{}),
	}
	steps := engine.GetExecutionSteps(workflowData, "/tmp/gh-aw/agent-stdio.log")
	require.Len(t, steps, 1)
	stepText := strings.Join(steps[0], "\n")
	assert.Contains(t, stepText, "--model", "Step should pass --model when engine.model is set")
	assert.Contains(t, stepText, "sonnet", "Step should pass the configured model value")
}

func TestAuggieEngine_GetSecretValidationStep(t *testing.T) {
	engine := NewAuggieEngine()
	workflowData := &WorkflowData{Name: "test-workflow"}
	step := engine.GetSecretValidationStep(workflowData)
	require.NotEmpty(t, step, "Secret validation step should be emitted by default")
	stepText := strings.Join(step, "\n")
	assert.Contains(t, stepText, constants.AuggieSessionAuthEnvVar,
		"Secret validation step should reference AUGMENT_SESSION_AUTH")
}

func TestAuggieEngine_RegisteredInRegistry(t *testing.T) {
	registry := NewEngineRegistry()
	engine, err := registry.GetEngine("auggie")
	require.NoError(t, err, "auggie should resolve via the engine registry")
	require.NotNil(t, engine, "registry should return a non-nil engine")
	assert.Equal(t, "auggie", engine.GetID(), "registered engine should keep its id")
}
