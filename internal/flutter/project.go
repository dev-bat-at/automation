package flutter

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type Project struct {
	Root string
}

func FindProject(start string) (*Project, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return nil, err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "pubspec.yaml")); err == nil {
			return &Project{Root: dir}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, fmt.Errorf("not a Flutter project (no pubspec.yaml found from %s)", start)
		}
		dir = parent
	}
}

func (p *Project) AndroidDir() string {
	return filepath.Join(p.Root, "android")
}

func (p *Project) IOSDir() string {
	return filepath.Join(p.Root, "ios")
}

func (p *Project) ApplicationID() (string, error) {
	gradle := filepath.Join(p.AndroidDir(), "app", "build.gradle")
	if data, err := os.ReadFile(gradle); err == nil {
		re := regexp.MustCompile(`applicationId\s*[=]?\s*["']([^"']+)["']`)
		if m := re.FindSubmatch(data); len(m) > 1 {
			return string(m[1]), nil
		}
	}
	gradleKts := filepath.Join(p.AndroidDir(), "app", "build.gradle.kts")
	if data, err := os.ReadFile(gradleKts); err == nil {
		re := regexp.MustCompile(`applicationId\s*=\s*"([^"]+)"`)
		if m := re.FindSubmatch(data); len(m) > 1 {
			return string(m[1]), nil
		}
	}
	return "", fmt.Errorf("could not detect applicationId in android/app/build.gradle")
}

func (p *Project) BundleID() (string, error) {
	plist := filepath.Join(p.IOSDir(), "Runner", "Info.plist")
	data, err := os.ReadFile(plist)
	if err != nil {
		return "", err
	}
	re := regexp.MustCompile(`<key>CFBundleIdentifier</key>\s*<string>([^<]+)</string>`)
	if m := re.FindSubmatch(data); len(m) > 1 {
		id := string(m[1])
		if strings.Contains(id, "$(") {
			pbx := filepath.Join(p.IOSDir(), "Runner.xcodeproj", "project.pbxproj")
			pbxData, err := os.ReadFile(pbx)
			if err == nil {
				re2 := regexp.MustCompile(`PRODUCT_BUNDLE_IDENTIFIER\s*=\s*([^;]+);`)
				if m2 := re2.FindSubmatch(pbxData); len(m2) > 1 {
					return strings.Trim(strings.TrimSpace(string(m2[1])), `"`), nil
				}
			}
		}
		return id, nil
	}
	return "", fmt.Errorf("could not detect iOS bundle identifier")
}

func (p *Project) FlutterBuild(args ...string) error {
	cmd := p.flutterCommand(args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func (p *Project) flutterCommand(args ...string) *exec.Cmd {
	if p.usesFVM() {
		fvmArgs := append([]string{"flutter"}, args...)
		cmd := exec.Command("fvm", fvmArgs...)
		cmd.Dir = p.Root
		return cmd
	}
	cmd := exec.Command("flutter", args...)
	cmd.Dir = p.Root
	return cmd
}

func FlutterVersion() (string, error) {
	return flutterVersionWith(nil)
}

// FlutterVersionForProject uses FVM when the project pins a Flutter SDK.
func FlutterVersionForProject(proj *Project) (string, error) {
	return flutterVersionWith(proj)
}

func flutterVersionWith(proj *Project) (string, error) {
	var cmd *exec.Cmd
	if proj != nil && proj.usesFVM() {
		cmd = exec.Command("fvm", "flutter", "--version")
		cmd.Dir = proj.Root
	} else {
		cmd = exec.Command("flutter", "--version")
	}
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	lines := strings.SplitN(string(out), "\n", 2)
	if len(lines) > 0 {
		return strings.TrimSpace(lines[0]), nil
	}
	return string(out), nil
}
