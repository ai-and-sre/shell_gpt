# GitHub Actions Workflows

This directory contains GitHub Actions workflows for building, testing, and releasing ShellGPT.

## Workflows

### 1. `build.yml` - Continuous Integration

**Triggers:**
- Push to `main` or `master` branch
- Pull requests to `main` or `master`

**What it does:**
- Runs tests with race detector
- Generates coverage report
- Runs `go vet` and `go fmt` checks
- Cross-compiles for all platforms
- Uploads build artifacts

**Platforms built:**
- Linux: amd64, arm64
- macOS: amd64 (Intel), arm64 (Apple Silicon)
- Windows: amd64

**Artifacts:** Available for 90 days in the Actions tab

### 2. `release.yml` - Automated Releases (GoReleaser)

**Triggers:**
- Push tags matching `v*` (e.g., `v1.0.0`)
- Manual workflow dispatch

**What it does:**
- Runs all tests
- Uses GoReleaser for professional releases
- Creates GitHub release with binaries
- Generates checksums
- Creates archives (tar.gz for Unix, zip for Windows)

**Platforms:**
- Linux: amd64, arm64
- macOS: amd64, arm64
- Windows: amd64, arm64

**Usage:**
```bash
# Create and push a tag
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0

# Or manually trigger from Actions tab
```

### 3. `cross-compile.yml` - Manual Cross-Compilation

**Triggers:**
- Manual workflow dispatch (from Actions tab)
- Weekly schedule (Sundays at midnight UTC)

**What it does:**
- Builds for all platforms including 386
- Creates SHA256 checksums
- Uploads artifacts
- Optionally creates draft release

**Platforms:**
- Linux: amd64, arm64, 386
- macOS: amd64, arm64
- Windows: amd64, arm64, 386

**Usage:**
Go to Actions tab → Cross-Compile → Run workflow

## Configuration

### GoReleaser Config (`.goreleaser.yaml`)

Already configured for:
- Cross-platform builds
- Archive generation
- Checksum creation
- GitHub release integration

### Customization

#### Change Go version
Edit all workflow files:
```yaml
- name: Set up Go
  uses: actions/setup-go@v5
  with:
    go-version: '1.21'  # Change this
```

#### Add more platforms
Edit the matrix in any workflow:
```yaml
strategy:
  matrix:
    include:
      - goos: freebsd
        goarch: amd64
        platform: freebsd-amd64
```

#### Change binary name
Update the `go build` command:
```yaml
go build -o my-binary-name ./cmd/sgpt
```

## Secrets Required

### GITHUB_TOKEN
- Automatically provided by GitHub Actions
- No setup needed
- Used for creating releases and uploading assets

### Optional: CODECOV_TOKEN
If using Codecov for coverage reports:
1. Go to https://codecov.io
2. Add your repository
3. Get the token
4. Add to GitHub Secrets as `CODECOV_TOKEN`

## Local Testing

Test workflows locally with [act](https://github.com/nektos/act):

```bash
# Install act
brew install act  # macOS
# or
curl https://raw.githubusercontent.com/nektos/act/master/install.sh | sudo bash

# Run build workflow
act push

# Run release workflow
act -j goreleaser --secret-file .secrets
```

## Release Process

### Method 1: Tag-based (Recommended)

```bash
# 1. Update version
git commit -am "Prepare v1.0.0 release"

# 2. Create annotated tag
git tag -a v1.0.0 -m "Release v1.0.0"

# 3. Push tag (triggers release workflow)
git push origin v1.0.0

# 4. Check Actions tab for progress
# 5. Release appears automatically on Releases page
```

### Method 2: Manual Trigger

```bash
# 1. Go to Actions tab
# 2. Select "Release" workflow
# 3. Click "Run workflow"
# 4. Select branch
# 5. Click "Run workflow" button
```

### Method 3: GoReleaser CLI (Local)

```bash
# Install GoReleaser
brew install goreleaser

# Test release (doesn't publish)
goreleaser release --snapshot --clean

# Create actual release
export GITHUB_TOKEN="ghp_..."
goreleaser release --clean
```

## Build Matrix Details

### Platform Support

| Platform | GOOS | GOARCH | Notes |
|----------|------|--------|-------|
| Linux x64 | linux | amd64 | Most common |
| Linux ARM64 | linux | arm64 | Raspberry Pi 4+, ARM servers |
| Linux 32-bit | linux | 386 | Legacy systems |
| macOS Intel | darwin | amd64 | Pre-2020 Macs |
| macOS Apple Silicon | darwin | arm64 | M1/M2/M3 Macs |
| Windows x64 | windows | amd64 | Most Windows PCs |
| Windows ARM | windows | arm64 | Surface Pro X, etc. |
| Windows 32-bit | windows | 386 | Legacy Windows |

### Build Flags

All builds use:
```bash
CGO_ENABLED=0          # Static linking
-ldflags="-s -w"       # Strip symbols (smaller binary)
-ldflags="-X main.version=..." # Embed version info
```

## Troubleshooting

### Build fails on specific platform

Check if the platform combination is valid:
```bash
go tool dist list | grep platform
```

### Missing artifacts

Check workflow logs:
- Actions tab → Select run → Select job
- Look for "Upload artifact" step

### Release not created

Verify:
1. Tag pushed: `git tag -l`
2. Workflow triggered: Actions tab
3. GITHUB_TOKEN has write permissions
4. No test failures

### GoReleaser fails

Local test:
```bash
goreleaser check          # Validate config
goreleaser release --snapshot --clean  # Test build
```

## Performance

### Build Times (Approximate)

| Workflow | Duration | Cost (minutes) |
|----------|----------|----------------|
| build.yml | 5-8 min | 8-12 (parallel) |
| release.yml | 3-5 min | 3-5 |
| cross-compile.yml | 8-12 min | 15-20 (parallel) |

**Note:** GitHub provides 2,000 free minutes/month for public repos.

## Best Practices

1. **Use release workflow for versions**: Tag-based releases are clean
2. **Use build workflow for CI**: Catches issues on PRs
3. **Use cross-compile for testing**: Manual verification of all platforms
4. **Add checksums**: Always verify downloaded binaries
5. **Keep artifacts short**: Set retention-days to save storage
6. **Test locally first**: Use GoReleaser snapshots

## Advanced: Matrix Optimization

For faster builds, you can split the matrix:

```yaml
# Fast platforms (parallel)
strategy:
  matrix:
    platform: [linux-amd64, darwin-amd64, windows-amd64]

# Slow platforms (separate job)
strategy:
  matrix:
    platform: [linux-arm64, darwin-arm64]
```

## Links

- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [GoReleaser Documentation](https://goreleaser.com/)
- [Go Cross-Compilation](https://go.dev/doc/install/source#environment)
