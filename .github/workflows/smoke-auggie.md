---
emoji: "🧪"
description: Smoke test workflow that validates Auggie engine functionality
on:
  slash_command:
    name: smoke-auggie
    strategy: centralized
    events: [issues, issue_comment, pull_request, pull_request_comment]
  workflow_dispatch:
  pull_request:
    types: [labeled]
    names: ["smoke"]
  reaction: "eyes"
  status-comment: true
permissions:
  contents: read
  issues: read
  pull-requests: read
name: Smoke Auggie
engine:
  id: auggie
strict: true
imports:
  - shared/gh.md
  - shared/reporting.md
  - shared/otlp.md
network:
  allowed:
    - defaults
    - github
tools:
  cache-memory: true
  github:
    toolsets: [repos, pull_requests]
  edit:
  bash:
    - "*"
  web-fetch:
safe-outputs:
    add-comment:
      hide-older-comments: true
      max: 2
    create-issue:
      expires: 2h
      close-older-issues: true
      labels: [automation, testing]
    add-labels:
      allowed: [smoke-auggie]
    messages:
      footer: "> 🅰️ *[{workflow_name}]({run_url}) — Powered by Auggie*"
      run-started: "🅰️ Auggie initializing... [{workflow_name}]({run_url}) begins on this {event_type}..."
      run-success: "✅ [{workflow_name}]({run_url}) **MISSION COMPLETE!** Auggie has delivered. 🅰️"
      run-failure: "⚠️ [{workflow_name}]({run_url}) {status}. Auggie encountered unexpected challenges..."
timeout-minutes: 15

---

# Smoke Test: Auggie Engine Validation

**CRITICAL EFFICIENCY REQUIREMENTS:**
- Keep ALL outputs extremely short and concise. Use single-line responses.
- NO verbose explanations or unnecessary context.
- Minimize file reading - only read what is absolutely necessary for the task.

## Test Requirements

1. **GitHub MCP Testing**: Use GitHub MCP tools to fetch details of exactly 2 merged pull requests from ${{ github.repository }} (title and number only)
2. **Web Fetch Testing**: Use the web-fetch MCP tool to fetch https://github.com and verify the response contains "GitHub" (do NOT use bash or playwright for this test - use the web-fetch MCP tool directly)
3. **File Writing Testing**: Create a test file `/tmp/gh-aw/agent/smoke-test-auggie-${{ github.run_id }}.txt` with content "Smoke test passed for Auggie at $(date)" (create the directory if it doesn't exist)
4. **Bash Tool Testing**: Execute bash commands to verify file creation was successful (use `cat` to read the file back)
5. **Build gh-aw**: Run `GOCACHE=/tmp/gh-aw/agent/go-cache GOMODCACHE=/tmp/gh-aw/agent/go-mod make build` to verify the agent can successfully build the gh-aw project. If the command fails, mark this test as ❌ and report the failure.

## Output

Add a **very brief** comment (max 5-10 lines) to the current pull request with:
- ✅ or ❌ for each test result
- Overall status: PASS or FAIL

If all tests pass, use the `add_labels` safe-output tool to add the label `smoke-auggie` to the pull request.

{{#runtime-import shared/noop-reminder.md}}
