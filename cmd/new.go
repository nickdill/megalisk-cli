package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new <name>",
	Short: "Create a new megalisk project directory",
	Args:  cobra.ExactArgs(1),
	RunE:  runNew,
}

func runNew(cmd *cobra.Command, args []string) error {
	name := args[0]
	base, err := os.Getwd()
	if err != nil {
		return err
	}

	projectDir := filepath.Join(base, name)
	megaliskDir := filepath.Join(projectDir, ".megalisk")
	scriptsDir := filepath.Join(projectDir, "scripts")
	modulesDir := filepath.Join(projectDir, "modules")

	for _, dir := range []string{megaliskDir, scriptsDir, modulesDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("could not create directory: %w", err)
		}
	}

	files := map[string]string{
		"megalisk.yml":            newProjectYMLTemplate(name),
		".megalisk/setup.sh":      setupSHTemplate,
		".megalisk/run.sh":        runSHTemplate,
		"scripts/generate-compose.sh": generateComposeSHTemplate,
		"scripts/generate-nginx.sh":   generateNginxSHTemplate,
		".gitignore":              gitignoreTemplate,
		".env.example":            envExampleTemplate,
	}

	for rel, content := range files {
		full := filepath.Join(projectDir, rel)
		if err := os.WriteFile(full, []byte(content), 0755); err != nil {
			return fmt.Errorf("could not write %s: %w", rel, err)
		}
		fmt.Printf("  create %s/%s\n", name, rel)
	}

	fmt.Printf("\nProject '%s' created. Next steps:\n", name)
	fmt.Printf("  cd %s\n", name)
	fmt.Printf("  # Edit megalisk.yml to add your modules\n")
	fmt.Printf("  megalisk run\n")
	return nil
}

func newProjectYMLTemplate(name string) string {
	return fmt.Sprintf(`version: "0.1"
name: "%s"
type: megalisk
modules:
  # Add your modules here:
  # myapp:
  #   image: myorg/myapp:latest
  #   port: 3000
  #   domain: myapp.example.com
  #   env:
  #     NODE_ENV: production
`, name)
}

const generateComposeSHTemplate = `#!/bin/sh
set -e
# Generate docker-compose.override.yml from megalisk.yml
# See megalisk-template for a full implementation
echo "services:" > docker-compose.override.yml

port=4000
yq '.modules | to_entries | .[]' "$CONFIG_FILE" | while read -r entry; do
    name=$(echo "$entry" | yq '.key')
    image=$(echo "$entry" | yq '.value.image')
    internal_port=$(echo "$entry" | yq '.value.port')
    echo "  ${name}:" >> docker-compose.override.yml
    echo "    image: ${image}" >> docker-compose.override.yml
    echo "    ports:" >> docker-compose.override.yml
    echo "      - \"${port}:${internal_port}\"" >> docker-compose.override.yml
    port=$((port + 1))
done
`

const generateNginxSHTemplate = `#!/bin/sh
set -e
# Generate nginx configs from megalisk.yml
mkdir -p nginx/conf.d

yq '.modules | to_entries | .[]' "$CONFIG_FILE" | while read -r entry; do
    name=$(echo "$entry" | yq '.key')
    domain=$(echo "$entry" | yq '.value.domain')
    echo "server { server_name ${domain}; location / { proxy_pass http://${name}; } }" \
        > "nginx/conf.d/${name}.conf"
done
`

const gitignoreTemplate = `.env
modules/
docker-compose.override.yml
nginx/conf.d/
`

const envExampleTemplate = `# Copy to .env and fill in values
AWS_REGION=us-east-2
AWS_ACCESS_KEY_ID=
AWS_SECRET_ACCESS_KEY=
REGISTRY=
`
