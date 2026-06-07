# Megalisk CLI

The `megalisk` command is the developer interface for the Megalisk platform — a Docker + Nginx monolithic orchestration system that deploys multiple services from a single host.

## Commands

| Command | Status | Description |
|---|---|---|
| `megalisk init` | ✅ | Scaffold `.megalisk/` + `megalisk.yml` in current dir |
| `megalisk new <name>` | ✅ | Create a full new megalisk project directory |
| `megalisk create <name>` | ✅ | Add a new module to an existing project |
| `megalisk run` | ✅ | Run `.megalisk/run.sh` (starts Docker services) |
| `megalisk build` | 🚧 | Build docker images (stub) |
| `megalisk deploy` | 🚧 | Push to ECR + trigger CodeDeploy (stub) |

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/nickdill/megalisk-cli/main/install.sh | bash
```

## Releasing

Push a version tag to trigger a GitHub Actions build:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The workflow builds four binaries (`darwin-amd64`, `darwin-arm64`, `linux-amd64`, `linux-arm64`) and attaches them to the GitHub Release.

## Tech

- Language: Go 1.22
- CLI framework: [cobra](https://github.com/spf13/cobra)
- Config parsing: [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3)

## Project structure

```
cmd/           cobra commands
internal/      shared packages
  config/      megalisk.yml parsing
install.sh     curl-installable bootstrap
.github/       CI/CD workflows
```
