package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

type GlobalConfig struct {
	CodemagicToken       string `json:"codemagic_token,omitempty"`
	CodemagicAppID       string `json:"codemagic_app_id,omitempty"`
	CodemagicWorkflowID  string `json:"codemagic_workflow_id,omitempty"`
	PlayServiceAccount   string `json:"play_service_account_path,omitempty"`
	AIAPIKey             string `json:"ai_api_key,omitempty"`
	AIModel              string `json:"ai_model,omitempty"`
	AIBaseURL            string `json:"ai_base_url,omitempty"`
}

func globalDir() (string, error) {
	var base string
	switch runtime.GOOS {
	case "darwin":
		base = os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, "Library", "Application Support")
		}
	case "windows":
		base = os.Getenv("APPDATA")
		if base == "" {
			base = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming")
		}
	default:
		base = os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".config")
		}
	}
	dir := filepath.Join(base, "automation")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

func configPath() (string, error) {
	dir, err := globalDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func LoadGlobal() (*GlobalConfig, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &GlobalConfig{}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg GlobalConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func SaveGlobal(cfg *GlobalConfig) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
