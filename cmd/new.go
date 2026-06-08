package cmd

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

const templateTarballURL = "https://codeload.github.com/nickdill/megalisk-template/tar.gz/refs/heads/main"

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

	fmt.Println("Downloading template from github.com/nickdill/megalisk-template...")

	resp, err := http.Get(templateTarballURL)
	if err != nil {
		return fmt.Errorf("could not download template: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("could not download template: HTTP %d", resp.StatusCode)
	}

	if err := extractTarGz(resp.Body, projectDir, name); err != nil {
		return fmt.Errorf("could not extract template: %w", err)
	}

	if err := setProjectName(filepath.Join(projectDir, "megalisk.yml"), name); err != nil {
		return fmt.Errorf("could not set project name: %w", err)
	}

	fmt.Printf("\nProject '%s' created. Next steps:\n", name)
	fmt.Printf("  cd %s\n", name)
	fmt.Printf("  # Edit megalisk.yml to add your modules\n")
	fmt.Printf("  mega run\n")
	return nil
}

// extractTarGz decompresses a GitHub tarball into destDir, stripping the
// top-level directory prefix that GitHub adds (e.g. "owner-repo-sha/").
func extractTarGz(r io.Reader, destDir, projectName string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		// Strip the first path component and skip .git entries.
		parts := strings.SplitN(hdr.Name, "/", 2)
		if len(parts) < 2 || parts[1] == "" {
			continue
		}
		rel := parts[1]
		if strings.HasPrefix(rel, ".git/") || rel == ".git" {
			continue
		}

		// Guard against path traversal.
		full := filepath.Join(destDir, rel)
		if !strings.HasPrefix(full, destDir+string(os.PathSeparator)) {
			return fmt.Errorf("invalid path in archive: %s", hdr.Name)
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(full, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
				return err
			}
			perm := os.FileMode(hdr.Mode).Perm()
			f, err := os.OpenFile(full, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			f.Close()
			fmt.Printf("  create %s/%s\n", projectName, rel)
		}
	}
	return nil
}

// setProjectName patches the `name:` field in megalisk.yml.
func setProjectName(ymlPath, name string) error {
	data, err := os.ReadFile(ymlPath)
	if err != nil {
		return err
	}
	var cfg map[string]any
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return err
	}
	cfg["name"] = name
	out, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(ymlPath, out, 0644)
}
