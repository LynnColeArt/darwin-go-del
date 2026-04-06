package workspace

type Manifest struct {
	ManifestID         string   `json:"manifest_id"`
	RootPath           string   `json:"root_path"`
	ReadOnlyPaths      []string `json:"read_only_paths,omitempty"`
	WritablePaths      []string `json:"writable_paths,omitempty"`
	BootstrapSourceDir string   `json:"bootstrap_source_dir,omitempty"`
	BootstrapFiles     []string `json:"bootstrap_files,omitempty"`
}
