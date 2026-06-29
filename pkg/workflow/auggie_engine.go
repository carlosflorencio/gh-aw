package workflow

import (
	"fmt"
	"maps"

	"github.com/github/gh-aw/pkg/constants"
	"github.com/github/gh-aw/pkg/logger"
	"github.com/github/gh-aw/pkg/workflow/compilerenv"
)

var auggieLog = logger.New("workflow:auggie_engine")

// AuggieEngine represents the Augment Code Auggie CLI agentic engine.
// Auggie is a single-provider hosted agent: authentication happens via a session
// JSON (AUGMENT_SESSION_AUTH) issued by `auggie login`, and the model is selected
// by Augment Code's backend unless overridden with --model.
type AuggieEngine struct {
	BaseEngine
}

func NewAuggieEngine() *AuggieEngine {
	return &AuggieEngine{
		BaseEngine: BaseEngine{
			id:           "auggie",
			displayName:  "Auggie CLI",
			description:  "Augment Code Auggie CLI with print mode for automation",
			experimental: true,
			capabilities: EngineCapabilities{
				ToolsAllowlist:   false, // Auggie manages its own tool permissions
				MaxTurns:         false, // Auggie does not expose a native max-turns flag
				WebSearch:        true,  // Auggie ships with built-in web-fetch / web-search tools
				MaxContinuations: false,
				NativeAgentFile:  false,
			},
		},
	}
}

// GetRequiredSecretNames returns the list of secrets required by the Auggie engine.
func (e *AuggieEngine) GetRequiredSecretNames(workflowData *WorkflowData) []string {
	auggieLog.Print("Collecting required secrets for Auggie engine")
	secrets := []string{constants.AuggieSessionAuthEnvVar}
	secrets = append(secrets, collectCommonMCPSecrets(workflowData)...)
	if hasGitHubTool(workflowData.ParsedTools) {
		secrets = append(secrets, "GITHUB_MCP_SERVER_TOKEN")
	}
	for varName := range collectHTTPMCPHeaderSecrets(workflowData.Tools) {
		secrets = append(secrets, varName)
	}
	return secrets
}

// GetSecretValidationStep returns the secret validation step for the Auggie engine.
func (e *AuggieEngine) GetSecretValidationStep(workflowData *WorkflowData) GitHubActionStep {
	return BuildDefaultSecretValidationStep(
		workflowData,
		[]string{constants.AuggieSessionAuthEnvVar},
		"Auggie CLI",
		"https://docs.augmentcode.com/cli/overview",
	)
}

// GetInstallationSteps returns the GitHub Actions steps needed to install the Auggie CLI.
func (e *AuggieEngine) GetInstallationSteps(workflowData *WorkflowData) []GitHubActionStep {
	auggieLog.Printf("Generating installation steps for Auggie engine: workflow=%s", workflowData.Name)

	if workflowData.EngineConfig != nil && workflowData.EngineConfig.Command != "" {
		auggieLog.Printf("Skipping installation steps: custom command specified (%s)", workflowData.EngineConfig.Command)
		return []GitHubActionStep{}
	}

	version := string(constants.DefaultAuggieVersion)
	if workflowData.EngineConfig != nil && workflowData.EngineConfig.Version != "" {
		version = workflowData.EngineConfig.Version
	}

	npmSteps := GenerateNpmInstallSteps(
		"@augmentcode/auggie",
		version,
		"Install Auggie CLI",
		"auggie",
		true,  // Include Node.js setup
		false, // Engine CLI installs must never run install scripts
		false, // No npm release-age cooldown for agentic engine installs
	)

	commandName := "auggie"
	if workflowData.EngineConfig != nil && workflowData.EngineConfig.Command != "" {
		commandName = workflowData.EngineConfig.Command
	}
	versionStep := GitHubActionStep{
		"      - name: Verify Auggie CLI installation",
		"        run: " + commandName + " --version",
	}
	npmSteps = append(npmSteps, versionStep)

	return BuildNpmEngineInstallStepsWithAWF(npmSteps, workflowData)
}

// GetDeclaredOutputFiles returns the output files that Auggie may produce.
func (e *AuggieEngine) GetDeclaredOutputFiles() []string {
	return []string{}
}

// GetAgentManifestFiles returns Auggie-specific instruction files that should be
// treated as security-sensitive manifests. AGENTS.md is the cross-engine instruction
// file that Auggie reads at startup.
func (e *AuggieEngine) GetAgentManifestFiles() []string {
	return []string{"AGENTS.md"}
}

// GetAgentManifestPathPrefixes returns Auggie-specific config directory prefixes
// that must be protected from fork PR injection. The .augment/ directory contains
// settings.json and other Auggie configuration that could alter agent behaviour.
func (e *AuggieEngine) GetAgentManifestPathPrefixes() []string {
	return []string{".augment/"}
}

// GetExecutionSteps returns the GitHub Actions steps for executing the Auggie CLI.
func (e *AuggieEngine) GetExecutionSteps(workflowData *WorkflowData, logFile string) []GitHubActionStep {
	auggieLog.Printf("Generating execution steps for Auggie engine: workflow=%s, firewall=%v",
		workflowData.Name, isFirewallEnabled(workflowData))

	commandName := "auggie"
	if workflowData.EngineConfig != nil && workflowData.EngineConfig.Command != "" {
		commandName = workflowData.EngineConfig.Command
	}

	modelConfigured := workflowData.EngineConfig != nil && workflowData.EngineConfig.Model != ""

	// Build Auggie CLI arguments. --print runs non-interactively and exits after one
	// turn. --quiet suppresses intermediate tool output so the stdout log stays compact.
	auggieArgs := []string{"--print", "--quiet"}

	if modelConfigured {
		auggieArgs = append(auggieArgs, "--model", workflowData.EngineConfig.Model)
	}

	if workflowData.EngineConfig != nil && len(workflowData.EngineConfig.Args) > 0 {
		auggieArgs = append(auggieArgs, workflowData.EngineConfig.Args...)
	}

	// --mcp-config is appended raw so ${RUNNER_TEMP} expands at runtime.
	mcpConfigArg := ""
	if HasMCPServers(workflowData) {
		mcpConfigArg = ` --mcp-config "${RUNNER_TEMP}/gh-aw/mcp-config/mcp-servers.json"`
	}

	// The prompt is read from prompt.txt at runtime; keep $(cat ...) outside shellJoinArgs.
	promptArg := `"$(cat /tmp/gh-aw/aw-prompts/prompt.txt)"`
	auggieCommand := fmt.Sprintf("%s %s%s %s", commandName, shellJoinArgs(auggieArgs), mcpConfigArg, promptArg)

	firewallEnabled := isFirewallEnabled(workflowData)
	var command string
	if firewallEnabled {
		var allowedDomains string
		if workflowData.CachedAllowedDomainsComputed {
			allowedDomains = workflowData.CachedAllowedDomainsStr
		} else {
			allowedDomains = GetAllowedDomainsForEngine(constants.AuggieEngine,
				workflowData.NetworkPermissions, workflowData.Tools, workflowData.Runtimes)
		}
		if workflowData.EngineConfig != nil && workflowData.EngineConfig.APITarget != "" {
			allowedDomains = mergeAPITargetDomains(allowedDomains, workflowData.EngineConfig.APITarget)
		}

		npmPathSetup := GetNpmBinPathSetup()
		auggieCommandWithPath := fmt.Sprintf("%s && %s", npmPathSetup, auggieCommand)
		if mcpCLIPath := GetMCPCLIPathSetup(workflowData); mcpCLIPath != "" {
			auggieCommandWithPath = fmt.Sprintf("%s && %s", mcpCLIPath, auggieCommandWithPath)
		}

		command = BuildAWFCommand(AWFCommandConfig{
			EngineName:         "auggie",
			EngineCommand:      auggieCommandWithPath,
			LogFile:            logFile,
			WorkflowData:       workflowData,
			UsesTTY:            false,
			AllowedDomains:     allowedDomains,
			ExcludeEnvVarNames: ComputeAWFExcludeEnvVarNames(workflowData, []string{constants.AuggieSessionAuthEnvVar}),
		})
	} else {
		command = fmt.Sprintf(`set -o pipefail
printf '%%s' "$(date +%%s%%3N)" > %s
%s 2>&1 | tee -a %s`, AgentCLIStartMsPath, auggieCommand, logFile)
	}

	env := map[string]string{
		constants.AuggieSessionAuthEnvVar: "${{ secrets." + constants.AuggieSessionAuthEnvVar + " }}",
		"GH_AW_PROMPT":                    "/tmp/gh-aw/aw-prompts/prompt.txt",
		"GITHUB_AW":                       "true",
		"GITHUB_WORKSPACE":                "${{ github.workspace }}",
		"RUNNER_TEMP":                     "${{ runner.temp }}",
		"NO_PROXY":                        "localhost,127.0.0.1",
	}
	injectWorkflowCallNetworkAllowedEnv(env, workflowData)

	if workflowData.IsDetectionRun {
		env["GH_AW_PHASE"] = "detection"
	} else {
		env["GH_AW_PHASE"] = "agent"
	}
	if IsRelease() {
		env["GH_AW_VERSION"] = GetVersion()
	} else {
		env["GH_AW_VERSION"] = "dev"
	}

	if HasMCPServers(workflowData) {
		env["GH_AW_MCP_CONFIG"] = "${{ runner.temp }}/gh-aw/mcp-config/mcp-servers.json"
	}

	if firewallEnabled {
		maps.Copy(env, getGitIdentityEnvVars())
	}

	applySafeOutputEnvToMap(env, workflowData)
	applyTraceContextEnvToMap(env)

	if workflowData.EngineConfig != nil && workflowData.EngineConfig.MaxTurns != "" {
		env["GH_AW_MAX_TURNS"] = workflowData.EngineConfig.MaxTurns
	} else {
		env["GH_AW_MAX_TURNS"] = compilerenv.BuildDefaultMaxTurnsExpression()
	}

	if workflowData.EngineConfig != nil && len(workflowData.EngineConfig.Env) > 0 {
		maps.Copy(env, workflowData.EngineConfig.Env)
	}

	agentConfig := getAgentConfig(workflowData)
	if agentConfig != nil && len(agentConfig.Env) > 0 {
		maps.Copy(env, agentConfig.Env)
	}

	stepLines := []string{
		"      - name: Execute Auggie CLI",
		"        id: agentic_execution",
	}
	allowedSecrets := e.GetRequiredSecretNames(workflowData)
	filteredEnv := FilterEnvForSecrets(env, allowedSecrets)
	addCliProxyGHTokenToEnv(filteredEnv, workflowData)
	stepLines = FormatStepWithCommandAndEnv(stepLines, command, filteredEnv)

	return []GitHubActionStep{GitHubActionStep(stepLines)}
}

// Compile-time assertion: AuggieEngine satisfies the CodingAgentEngine interface.
var _ CodingAgentEngine = (*AuggieEngine)(nil)
