package flutter

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// PubspecVersion is the raw version line from pubspec.yaml (e.g. "1.0.0+5").
func PubspecVersion(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "pubspec.yaml"))
	if err != nil {
		return "", err
	}
	re := regexp.MustCompile(`(?m)^version:\s*(\S+)`)
	m := re.FindSubmatch(data)
	if len(m) < 2 {
		return "", nil
	}
	return strings.TrimSpace(string(m[1])), nil
}

func ParseVersionFromYAML(content string) string {
	re := regexp.MustCompile(`(?m)^version:\s*(\S+)`)
	m := re.FindSubmatch([]byte(content))
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(string(m[1]))
}
