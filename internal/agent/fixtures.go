package agent

import (
	"encoding/json"
	"os"
)

type PromptBundle struct {
	BundleID       string `json:"bundle_id"`
	SystemPrompt   string `json:"system_prompt"`
	MutationPrompt string `json:"mutation_prompt"`
	CodingPrompt   string `json:"coding_prompt"`
}

type ToolBundle struct {
	BundleID string     `json:"bundle_id"`
	Tools    []ToolSpec `json:"tools"`
}

type ToolSpec struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ReadOnly    bool   `json:"read_only"`
}

func LoadPromptBundle(path string) (PromptBundle, error) {
	var bundle PromptBundle
	if err := loadJSON(path, &bundle); err != nil {
		return PromptBundle{}, err
	}
	return bundle, nil
}

func LoadToolBundle(path string) (ToolBundle, error) {
	var bundle ToolBundle
	if err := loadJSON(path, &bundle); err != nil {
		return ToolBundle{}, err
	}
	return bundle, nil
}

func loadJSON(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}
