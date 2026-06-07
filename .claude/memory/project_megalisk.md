---
name: project-megalisk
description: What megalisk is, the CLI's purpose, tech stack, commands, and hosting setup
metadata:
  type: project
---

Megalisk is a monolithic container orchestration platform. A single EC2 instance runs multiple services via Docker Compose + Nginx. Configuration is declared in `megalisk.yml`; modules are either Docker images (pulled from ECR) or git repos (cloned and built).

The CLI (`megalisk-cli`) gives developers a clean interface for init, scaffolding, and running — it wraps the shell scripts that live in `.megalisk/` inside each project.

**Tech stack:** Go 1.22, cobra CLI framework, yaml.v3 for config parsing.

**Commands implemented:** `init`, `new`, `create`, `run`
**Commands stubbed (not yet implemented):** `build`, `deploy`

**Why:** Replace raw shell script usage with a curl-installable binary. Easy onboarding, no PATH issues, mac+linux.

**How to apply:** When adding new commands, follow the cobra pattern in `cmd/`. Check `internal/config` for config parsing utilities. Binaries are released via GitHub Actions on `v*` tags.

**Hosting:** GitHub releases at `github.com/nickdill/megalisk-cli`. Install via:
`curl -fsSL https://raw.githubusercontent.com/nickdill/megalisk-cli/main/install.sh | bash`

Install script drops binary to `~/.local/bin` and patches `.zshrc`/`.bashrc` if needed.

**Config format (megalisk.yml):**
```yaml
version: "0.1"
name: "my-project"
type: megalisk
modules:
  myapp:
    image: org/image:tag
    port: 3000
    domain: example.com
    env:
      KEY: value
```
