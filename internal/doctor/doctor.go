package doctor

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ui"
)

func runWithTimeout(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.Output()
}

type Check struct {
	Name    string
	OK      bool
	Detail  string
	Warning bool
}

func Run(startDir string) []Check {
	var checks []Check

	var proj *flutter.Project
	if p, err := flutter.FindProject(startDir); err == nil {
		proj = p
	}

	usesFVM := proj != nil && flutter.UsesFVM(proj.Root)

	if usesFVM {
		if _, err := exec.LookPath("fvm"); err != nil {
			checks = append(checks, Check{
				Name:   "FVM",
				OK:     false,
				Detail: "project uses FVM but fvm not in PATH — run: dart pub global activate fvm",
			})
		} else {
			detail := "detected in project"
			if v := flutter.FVMVersion(proj.Root); v != "" {
				detail = "pinned " + v
			}
			checks = append(checks, Check{Name: "FVM", OK: true, Detail: detail})
		}

		if ver, err := flutter.FlutterVersionForProject(proj); err != nil {
			checks = append(checks, Check{Name: "Flutter", OK: false, Detail: "fvm flutter unavailable — run: fvm install"})
		} else {
			checks = append(checks, Check{Name: "Flutter", OK: true, Detail: ver + " (via FVM)"})
		}
	} else {
		if ver, err := flutter.FlutterVersion(); err != nil {
			checks = append(checks, Check{Name: "Flutter", OK: false, Detail: "not found — install from https://flutter.dev or use FVM"})
		} else {
			checks = append(checks, Check{Name: "Flutter", OK: true, Detail: ver})
		}
	}

	// Java / keytool
	if out, err := exec.Command("keytool", "-help").CombinedOutput(); err != nil {
		_ = out
		checks = append(checks, Check{Name: "keytool (JDK)", OK: false, Detail: "not found — install JDK 17+"})
	} else {
		checks = append(checks, Check{Name: "keytool (JDK)", OK: true, Detail: "available"})
	}

	// flutter doctor summary (quick, with timeout)
	doctorName := "flutter"
	doctorArgs := []string{"doctor"}
	if usesFVM {
		doctorName = "fvm"
		doctorArgs = []string{"flutter", "doctor"}
	}
	if out, err := runWithTimeout(doctorName, doctorArgs...); err == nil {
		s := string(out)
		if strings.Contains(s, "[✓]") || strings.Contains(s, "[√]") || strings.Contains(s, "No issues found") {
			label := "flutter doctor"
			if usesFVM {
				label = "fvm flutter doctor"
			}
			checks = append(checks, Check{Name: label, OK: true, Detail: "no blocking issues"})
		} else {
			label := "flutter doctor"
			if usesFVM {
				label = "fvm flutter doctor"
			}
			checks = append(checks, Check{Name: label, OK: false, Warning: true, Detail: "run for details"})
		}
	}

	switch runtime.GOOS {
	case "darwin":
		if _, err := exec.LookPath("xcodebuild"); err != nil {
			checks = append(checks, Check{Name: "Xcode", OK: false, Warning: true, Detail: "not found — needed for local iOS builds"})
		} else {
			out, _ := exec.Command("xcodebuild", "-version").Output()
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			detail := "installed"
			if len(lines) > 0 {
				detail = lines[0]
			}
			checks = append(checks, Check{Name: "Xcode", OK: true, Detail: detail})
		}
	case "windows", "linux":
		checks = append(checks, Check{
			Name:    "iOS local build",
			OK:      true,
			Warning: true,
			Detail:  fmt.Sprintf("%s — use 'automation ios-deploy' via Codemagic for iOS", runtime.GOOS),
		})
	}

	return checks
}

func Print(checks []Check) {
	fmt.Println()
	fmt.Println("automation doctor")
	fmt.Println(strings.Repeat("─", 40))
	allOK := true
	for _, c := range checks {
		icon := "✓"
		if !c.OK {
			icon = "✗"
			allOK = false
		} else if c.Warning {
			icon = "!"
		}
		fmt.Printf("  %s %-22s %s\n", icon, c.Name+":", c.Detail)
	}
	fmt.Println(strings.Repeat("─", 40))
	if allOK {
		ui.PrintOK("Toolchain ready")
	} else {
		ui.PrintWarn("Fix issues above before building")
	}
	fmt.Println()
}
