package git

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/submit-automation/cli/internal/config"
)

type aiSuggestion struct {
	Branch  string `json:"branch"`
	Commit  string `json:"commit"`
}

func GenerateWithAI(cfg *config.GlobalConfig, repo *Repo, platform string) (branch, commit string, err error) {
	stat, err := repo.DiffStatCached()
	if err != nil {
		return "", "", err
	}
	files, err := repo.ChangedFiles()
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(files) == "" && strings.TrimSpace(stat) == "" {
		return defaultBranch(platform), fmt.Sprintf("chore: pre-%s release", platform), nil
	}

	prompt := fmt.Sprintf(`You help prepare a Flutter app release. Platform: %s.
From the git changes below, output ONLY valid JSON with two keys:
- "branch": kebab-case branch name, prefix release/ (max 60 chars)
- "commit": one-line conventional commit message (max 72 chars)

Changed files:
%s

Diff stat:
%s`, platform, files, stat)

	baseURL := cfg.AIBaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	model := cfg.AIModel
	if model == "" {
		model = "gpt-4o-mini"
	}

	body := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.3,
	}
	raw, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.AIAPIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("AI API %d: %s", resp.StatusCode, truncate(string(data), 200))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", "", err
	}
	if len(parsed.Choices) == 0 {
		return "", "", fmt.Errorf("empty AI response")
	}

	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var sug aiSuggestion
	if err := json.Unmarshal([]byte(content), &sug); err != nil {
		return "", "", fmt.Errorf("parse AI JSON: %w", err)
	}
	if sug.Branch == "" || sug.Commit == "" {
		return "", "", fmt.Errorf("AI returned incomplete suggestion")
	}
	return sug.Branch, sug.Commit, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
