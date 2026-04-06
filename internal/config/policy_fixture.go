package config

import (
	"encoding/json"
	"os"
)

type PolicyFixture struct {
	PolicyVersion         string   `json:"policy_version"`
	MutationTierAllowlist []string `json:"mutation_tier_allowlist"`
	FrozenSurfaces        []string `json:"frozen_surfaces"`
	SandboxProfile        string   `json:"sandbox_profile"`
}

func LoadPolicyFixture(path string) (PolicyFixture, error) {
	var fixture PolicyFixture
	data, err := os.ReadFile(path)
	if err != nil {
		return PolicyFixture{}, err
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		return PolicyFixture{}, err
	}
	return fixture, nil
}
