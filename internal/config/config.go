package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Storage   StorageConfig
	Provider  ProviderConfig
	Sandbox   SandboxConfig
	Benchmark BenchmarkConfig
}

type StorageConfig struct {
	ArchiveDBPath   string
	RunLogPath      string
	ArtifactDir     string
	SeedFixturePath string
}

type ProviderConfig struct {
	BaseURL        string
	APIKeyEnv      string
	DefaultModel   string
	MutationModel  string
	CodingModel    string
	DiagnosisModel string
	TimeoutSeconds int
	MaxRetries     int
}

type SandboxConfig struct {
	ImageName             string
	Enabled               bool
	NetworkEnabled        bool
	DefaultTimeoutSeconds int
	CPUCount              int
	MemoryMB              int
}

type BenchmarkConfig struct {
	DefaultSuite     string
	SmallSubsetName  string
	MediumSubsetName string
	Commands         []string
}

func Load() (Config, error) {
	root, err := os.Getwd()
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Storage: StorageConfig{
			ArchiveDBPath:   filepath.Join(root, "darwin-godel.db"),
			RunLogPath:      filepath.Join(root, "artifacts", "runlog.jsonl"),
			ArtifactDir:     filepath.Join(root, "artifacts"),
			SeedFixturePath: filepath.Join(root, "fixtures", "seed", "agent.json"),
		},
		Provider: ProviderConfig{
			BaseURL:        envString("DGM_PROVIDER_BASE_URL", "http://127.0.0.1:11434/v1"),
			APIKeyEnv:      envString("DGM_PROVIDER_API_KEY_ENV", "OPENAI_API_KEY"),
			DefaultModel:   envString("DGM_PROVIDER_MODEL", "gpt-4o-mini"),
			MutationModel:  envString("DGM_MUTATION_MODEL", "gpt-4o-mini"),
			CodingModel:    envString("DGM_CODING_MODEL", "gpt-4o-mini"),
			DiagnosisModel: envString("DGM_DIAGNOSIS_MODEL", "gpt-4o-mini"),
			TimeoutSeconds: envInt("DGM_PROVIDER_TIMEOUT_SECONDS", 60),
			MaxRetries:     envInt("DGM_PROVIDER_MAX_RETRIES", 2),
		},
		Sandbox: SandboxConfig{
			ImageName:             envString("DGM_SANDBOX_IMAGE", "golang:1.25.4"),
			Enabled:               envBool("DGM_SANDBOX_ENABLED", true),
			NetworkEnabled:        envBool("DGM_SANDBOX_NETWORK_ENABLED", false),
			DefaultTimeoutSeconds: envInt("DGM_SANDBOX_TIMEOUT_SECONDS", 600),
			CPUCount:              envInt("DGM_SANDBOX_CPU_COUNT", 2),
			MemoryMB:              envInt("DGM_SANDBOX_MEMORY_MB", 2048),
		},
		Benchmark: BenchmarkConfig{
			DefaultSuite:     envString("DGM_BENCHMARK_SUITE", "swebench-small"),
			SmallSubsetName:  envString("DGM_BENCHMARK_SMALL_SUBSET", "small"),
			MediumSubsetName: envString("DGM_BENCHMARK_MEDIUM_SUBSET", "medium"),
			Commands:         envList("DGM_BENCHMARK_COMMANDS", []string{"go test ./..."}),
		},
	}

	if value := os.Getenv("DGM_ARCHIVE_DB_PATH"); value != "" {
		cfg.Storage.ArchiveDBPath = value
	}
	if value := os.Getenv("DGM_RUNLOG_PATH"); value != "" {
		cfg.Storage.RunLogPath = value
	}
	if value := os.Getenv("DGM_ARTIFACT_DIR"); value != "" {
		cfg.Storage.ArtifactDir = value
	}
	if value := os.Getenv("DGM_SEED_FIXTURE_PATH"); value != "" {
		cfg.Storage.SeedFixturePath = value
	}

	return cfg, nil
}

func envString(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envInt(name string, fallback int) int {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envBool(name string, fallback bool) bool {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envList(name string, fallback []string) []string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	parts := strings.Split(value, ";;")
	var values []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			values = append(values, part)
		}
	}
	if len(values) == 0 {
		return fallback
	}
	return values
}
