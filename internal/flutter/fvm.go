package flutter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// PreferGlobalFlutter forces global `flutter` even when the project uses FVM.
var PreferGlobalFlutter bool

// UsesFVM reports whether the project pins Flutter via FVM.
func UsesFVM(root string) bool {
	if PreferGlobalFlutter {
		return false
	}
	if _, err := os.Stat(filepath.Join(root, ".fvm", "fvm_config.json")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(root, ".fvmrc")); err == nil {
		return true
	}
	return false
}

// FVMVersion returns the pinned Flutter version when detectable.
func FVMVersion(root string) string {
	cfgPath := filepath.Join(root, ".fvm", "fvm_config.json")
	if data, err := os.ReadFile(cfgPath); err == nil {
		var cfg struct {
			FlutterSdkVersion string `json:"flutterSdkVersion"`
		}
		if json.Unmarshal(data, &cfg) == nil && cfg.FlutterSdkVersion != "" {
			return cfg.FlutterSdkVersion
		}
	}

	rcPath := filepath.Join(root, ".fvmrc")
	if data, err := os.ReadFile(rcPath); err == nil {
		trimmed := strings.TrimSpace(string(data))
		var rc struct {
			Flutter string `json:"flutter"`
		}
		if json.Unmarshal(data, &rc) == nil && rc.Flutter != "" {
			return rc.Flutter
		}
		if trimmed != "" && !strings.HasPrefix(trimmed, "{") {
			return trimmed
		}
	}
	return ""
}

func (p *Project) usesFVM() bool {
	return UsesFVM(p.Root)
}

// FlutterLabel describes which Flutter invocation will be used.
func (p *Project) FlutterLabel() string {
	if !p.usesFVM() {
		return "flutter"
	}
	if v := FVMVersion(p.Root); v != "" {
		return "fvm flutter (" + v + ")"
	}
	return "fvm flutter"
}
