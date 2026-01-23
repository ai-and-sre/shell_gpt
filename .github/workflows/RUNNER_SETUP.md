# Self-Hosted Runner Setup for AI-Assisted Sync

This document explains how to set up a self-hosted GitHub Actions runner with Claude CLI for automatic Python-to-Go porting.

## Overview

The `sync-upstream-ai.yml` workflow requires a self-hosted runner with:
1. GitHub Actions runner software
2. Claude CLI installed
3. Go toolchain (1.21+)
4. Git

## Prerequisites

- A machine (Linux/macOS recommended) that can run 24/7 or on-demand
- GitHub repository admin access
- Claude API key (from anthropic.com)

## Runner Setup

### 1. Install GitHub Actions Runner

Follow GitHub's official guide for your platform:
https://docs.github.com/en/actions/hosting-your-own-runners/managing-self-hosted-runners/adding-self-hosted-runners

**Quick steps for Linux/macOS:**

```bash
# Create runner directory
mkdir ~/actions-runner && cd ~/actions-runner

# Download latest runner (check GitHub for current version)
curl -o actions-runner-linux-x64-2.311.0.tar.gz -L \
  https://github.com/actions/runner/releases/download/v2.311.0/actions-runner-linux-x64-2.311.0.tar.gz

# Extract
tar xzf ./actions-runner-linux-x64-2.311.0.tar.gz

# Configure (get token from GitHub repo settings -> Actions -> Runners)
./config.sh --url https://github.com/YOUR_USERNAME/shell_gpt --token YOUR_TOKEN

# Add label "claude-cli" when prompted for labels
# Labels: claude-cli

# Start runner
./run.sh
```

### 2. Install Claude CLI

```bash
# Install Claude CLI globally
npm install -g @anthropic-ai/claude-cli
# OR
brew install anthropic-ai/tap/claude-cli

# Verify installation
claude --version
```

### 3. Configure Claude CLI

```bash
# Set API key
export ANTHROPIC_API_KEY="sk-ant-..."

# Add to runner's shell profile (~/.bashrc or ~/.zshrc)
echo 'export ANTHROPIC_API_KEY="sk-ant-..."' >> ~/.bashrc
```

### 4. Install Go Toolchain

```bash
# Install Go 1.21 or later
# Linux
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc

# macOS
brew install go@1.21

# Verify
go version
```

### 5. Test Runner

Create a test workflow to verify the runner works:

```yaml
name: Test Self-Hosted Runner
on: workflow_dispatch

jobs:
  test:
    runs-on: [self-hosted, claude-cli]
    steps:
      - name: Check Claude CLI
        run: claude --version

      - name: Check Go
        run: go version

      - name: Check Git
        run: git --version
```

## Runner as a Service (Recommended)

For production use, run the runner as a system service:

### Linux (systemd)

```bash
# Install as service
cd ~/actions-runner
sudo ./svc.sh install

# Start service
sudo ./svc.sh start

# Check status
sudo ./svc.sh status
```

### macOS (launchd)

```bash
# Install as service
cd ~/actions-runner
./svc.sh install

# Start service
./svc.sh start

# Check status
./svc.sh status
```

## Security Considerations

### 1. API Key Protection

**NEVER** commit the Claude API key to the repository. Store it securely:

```bash
# Set in runner's environment
export ANTHROPIC_API_KEY="sk-ant-..."

# OR use systemd environment file (Linux)
sudo systemctl edit github-actions-runner
# Add:
# [Service]
# Environment="ANTHROPIC_API_KEY=sk-ant-..."
```

### 2. Runner Isolation

Consider running the runner in:
- A dedicated VM or container
- An isolated user account with limited permissions
- With rate limiting on API usage

### 3. Network Security

- Restrict outbound connections to:
  - github.com (runner communication)
  - api.anthropic.com (Claude API)
  - proxy.golang.org (Go dependencies)
- Use firewall rules to block unnecessary traffic

### 4. Resource Limits

Set resource limits to prevent runaway processes:

```bash
# Linux systemd service
sudo systemctl edit github-actions-runner

[Service]
MemoryMax=4G
CPUQuota=200%
TasksMax=100
```

## Monitoring

### Check Runner Health

```bash
# Runner status
systemctl status github-actions-runner  # Linux
./svc.sh status                         # macOS

# Check logs
journalctl -u github-actions-runner -f  # Linux
tail -f ~/actions-runner/_diag/*.log    # macOS
```

### Monitor Claude API Usage

Track usage via Anthropic dashboard:
https://console.anthropic.com/settings/usage

Set up billing alerts to avoid unexpected costs.

### GitHub Actions Logs

Monitor workflow runs in GitHub:
- Actions tab → Workflows → Sync Upstream with AI-Assisted Porting
- Check artifacts for detailed logs
- Review PR comments for status

## Troubleshooting

### Runner Not Picking Up Jobs

```bash
# Check runner status on GitHub
# Settings → Actions → Runners

# Restart runner service
sudo systemctl restart github-actions-runner  # Linux
./svc.sh restart                              # macOS

# Check labels match workflow
# Workflow requires: [self-hosted, claude-cli]
```

### Claude CLI Not Found

```bash
# Check if in PATH
which claude

# If not, add to PATH
echo 'export PATH=$PATH:/path/to/claude' >> ~/.bashrc

# Reload shell
source ~/.bashrc
```

### API Key Issues

```bash
# Verify key is set
echo $ANTHROPIC_API_KEY

# Test Claude CLI
claude <<< "test prompt"

# If fails, check key validity at console.anthropic.com
```

### Permission Errors

```bash
# Check runner user permissions
ls -la ~/actions-runner

# Ensure runner can write to repo checkout
chmod -R u+w ~/actions-runner/_work
```

## Cost Management

### Estimate Costs

Claude API usage for typical sync:
- Sonnet 3.5: ~$3-5 per million tokens
- Average porting task: ~50K-100K tokens
- Estimated cost per sync: $0.15-$0.50

**Monthly estimate** (daily syncs):
- 30 syncs/month × $0.30 = ~$9/month

### Reduce Costs

1. **Use scheduled runs** instead of continuous monitoring
2. **Filter changes**: Only trigger on meaningful Python changes
3. **Use Haiku model** for simple ports (cheaper)
4. **Set API rate limits** in runner environment

```bash
# Add to runner environment
export ANTHROPIC_MAX_REQUESTS_PER_DAY=10
```

## Alternative: On-Demand Runner

For lower costs, run the runner on-demand:

### AWS/GCP/Azure

Use spot instances that start when workflow triggers:

```yaml
jobs:
  start-runner:
    runs-on: ubuntu-latest
    steps:
      - name: Start EC2 instance
        run: aws ec2 start-instances --instance-ids i-xxxxx

  ai-assisted-port:
    needs: start-runner
    runs-on: [self-hosted, claude-cli]
    # ... port logic

  stop-runner:
    needs: ai-assisted-port
    runs-on: ubuntu-latest
    steps:
      - name: Stop EC2 instance
        run: aws ec2 stop-instances --instance-ids i-xxxxx
```

### GitHub Codespaces

Run runner in a Codespace (auto-sleeps when idle):

```bash
# In Codespace terminal
cd ~/actions-runner
./run.sh
```

## Upgrading

### Update Runner Software

```bash
cd ~/actions-runner
sudo ./svc.sh stop
./config.sh remove
# Download new version and reconfigure
sudo ./svc.sh start
```

### Update Claude CLI

```bash
npm update -g @anthropic-ai/claude-cli
# OR
brew upgrade anthropic-ai/tap/claude-cli
```

### Update Go

```bash
# Download new version
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz
```

## Support

- GitHub Actions Runner: https://docs.github.com/actions
- Claude CLI: https://github.com/anthropics/claude-code
- Go: https://go.dev/doc/install

## Security Disclosure

If you discover security issues with the runner setup, please email:
YOUR_EMAIL@example.com (replace with actual contact)
