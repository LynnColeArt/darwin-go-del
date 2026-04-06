package workspace

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func LoadManifest(path string) (Manifest, error) {
	var manifest Manifest
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, err
	}
	if manifest.BootstrapSourceDir != "" && !filepath.IsAbs(manifest.BootstrapSourceDir) {
		manifest.BootstrapSourceDir = filepath.Clean(filepath.Join(filepath.Dir(path), manifest.BootstrapSourceDir))
	}
	return manifest, nil
}
