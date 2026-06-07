# Megalisk

Run multiple web services on a single server — no Kubernetes, no cloud complexity.

Megalisk uses Docker Compose + Nginx to orchestrate your apps behind a single host. You declare your services in a `megalisk.yml` file; Megalisk handles routing, SSL, and startup.

---

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/nickdill/megalisk-cli/main/install.sh | bash
```

Works on macOS and Linux (Intel and Apple Silicon). The installer places the `megalisk` binary in `~/.local/bin` and updates your shell config automatically — no manual PATH changes needed.

To verify:

```sh
megalisk --version
```

---

## Quick start

**Start a new project:**

```sh
megalisk new myproject
cd myproject
```

**Add your services to `megalisk.yml`:**

```yaml
version: "0.1"
name: "myproject"
type: megalisk
modules:
  api:
    image: myorg/api:latest
    port: 3000
    domain: api.example.com
  web:
    image: myorg/web:latest
    port: 8080
    domain: example.com
```

**Start everything:**

```sh
megalisk run
```

---

## Commands

| Command | Description |
|---|---|
| `megalisk new <name>` | Create a new megalisk project directory |
| `megalisk init` | Initialize the current directory as a megalisk project |
| `megalisk create <name>` | Add a new module to an existing project |
| `megalisk run` | Start all services locally |
| `megalisk build` | Build docker images *(coming soon)* |
| `megalisk deploy` | Deploy to EC2 *(coming soon)* |

---

## Configuration

Megalisk reads `megalisk.yml` from the project root. If `megalisk.local.yml` exists, it takes precedence — use it for environment-specific overrides without touching the committed config.

**Module options:**

| Field | Required | Description |
|---|---|---|
| `image` | Yes | Docker image to run |
| `port` | Yes | Port the container listens on |
| `domain` | No | Domain name for Nginx routing |
| `git_source` | No | Git URL — clone and build instead of pulling an image |
| `env` | No | Environment variables passed to the container |

**Example with all options:**

```yaml
modules:
  api:
    image: myorg/api:latest
    port: 3000
    domain: api.example.com
    env:
      NODE_ENV: production
      DATABASE_URL: postgres://...
```

**AWS / ECR:** Copy `.env.example` to `.env` and fill in your AWS credentials if your images are in ECR.

---

## How it works

Each megalisk project has a `.megalisk/` directory with two shell scripts:

- **`setup.sh`** — runs once on first deploy: pulls images, clones modules, installs dependencies
- **`run.sh`** — starts Docker Compose, generates Nginx configs, reloads routing

`megalisk run` calls these scripts directly. On a remote server, they're triggered by AWS CodeDeploy (see `appspec.yml`).

---

## Requirements

- Docker
- Docker Compose
- `yq` (installed automatically by setup scripts if missing)

---

## Contributing

See [NOTES.md](NOTES.md) for project internals, release process, and development setup.
