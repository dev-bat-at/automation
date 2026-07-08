package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// ProjectConfig stores per-Flutter-project settings (Codemagic app/workflow).
type ProjectConfig struct {
	CodemagicAppID      string `json:"codemagic_app_id,omitempty"`
	CodemagicWorkflowID string `json:"codemagic_workflow_id,omitempty"`
	BundleID            string `json:"bundle_id,omitempty"`
}

func projectConfigPath(projRoot string) (string, error) {
	root, err := filepath.Abs(projRoot)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, ".automation")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func LoadProject(projRoot string) (*ProjectConfig, error) {
	path, err := projectConfigPath(projRoot)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &ProjectConfig{}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg ProjectConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func SaveProject(projRoot string, cfg *ProjectConfig) error {
	path, err := projectConfigPath(projRoot)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
