package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize current directory as a megalisk project",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	megaliskDir := filepath.Join(cwd, ".megalisk")
	if err := os.MkdirAll(megaliskDir, 0755); err != nil {
		return fmt.Errorf("could not create .megalisk/: %w", err)
	}

	files := map[string]string{
		"megalisk.yml": megaliskYMLTemplate,
		filepath.Join(".megalisk", "setup.sh"): setupSHTemplate,
		filepath.Join(".megalisk", "run.sh"):   runSHTemplate,
	}

	for path, content := range files {
		full := filepath.Join(cwd, path)
		if _, err := os.Stat(full); err == nil {
			fmt.Printf("  skip  %s (already exists)\n", path)
			continue
		}
		if err := os.WriteFile(full, []byte(content), 0755); err != nil {
			return fmt.Errorf("could not write %s: %w", path, err)
		}
		fmt.Printf("  create %s\n", path)
	}

	fmt.Println("\nProject initialized. Edit megalisk.yml to configure your modules.")
	return nil
}

const megaliskYMLTemplate = `version: "0.1"
name: "my-megalisk"
type: megalisk
modules:
  # example:
  #   image: nginx:latest
  #   port: 80
  #   domain: example.com
`

const setupSHTemplate = `#!/bin/sh
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$SCRIPT_DIR"

# Install yq if not present
if ! command -v yq > /dev/null 2>&1; then
    echo "[Megalisk] Installing yq..."
    wget -qO /usr/local/bin/yq https://github.com/mikefarah/yq/releases/latest/download/yq_linux_amd64
    chmod +x /usr/local/bin/yq
fi

# Load environment
[ -f .env ] && . ./.env

if [ -f megalisk.local.yml ]; then
    CONFIG_FILE=megalisk.local.yml
else
    CONFIG_FILE=megalisk.yml
fi
export CONFIG_FILE

echo "[Megalisk] Setup complete."
`

const runSHTemplate = `#!/bin/sh
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$SCRIPT_DIR"

if [ -f megalisk.local.yml ]; then
    CONFIG_FILE=megalisk.local.yml
else
    CONFIG_FILE=megalisk.yml
fi
export CONFIG_FILE

echo "[Megalisk] Generating docker-compose override..."
sh scripts/generate-compose.sh

echo "[Megalisk] Generating nginx configs..."
sh scripts/generate-nginx.sh

echo "[Megalisk] Starting services..."
docker compose up -d

docker exec nginx-webserver nginx -s reload 2>/dev/null || true

echo "[Megalisk] Running."
`
