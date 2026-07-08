package ios

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/submit-automation/cli/internal/config"
	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ui"
)

//go:embed codemagic.yaml.tpl
var codemagicTemplate string

const apiBase = "https://api.codemagic.io"

type CodemagicClient struct {
	Token string
	HTTP  *http.Client
}

type AppInfo struct {
	ID        string
	AppName   string
	Workflows []WorkflowInfo
}

type WorkflowInfo struct {
	ID   string
	Name string
}

func NewCodemagicClient(token string) *CodemagicClient {
	return &CodemagicClient{
		Token: token,
		HTTP:  &http.Client{Timeout: 60 * time.Second},
	}
}

type workflowMap map[string]struct {
	Name string `json:"name"`
}

type appListResponse struct {
	Apps []struct {
		ID          string      `json:"_id"`
		AppName     string      `json:"appName"`
		WorkflowIDs []string    `json:"workflowIds"`
		Workflows   workflowMap `json:"workflows"`
	} `json:"applications"`
}

type appDetailResponse struct {
	Application struct {
		ID          string      `json:"_id"`
		AppName     string      `json:"appName"`
		WorkflowIDs []string    `json:"workflowIds"`
		Workflows   workflowMap `json:"workflows"`
	} `json:"application"`
}

type buildResponse struct {
	BuildID string `json:"buildId"`
}

type buildStatusResponse struct {
	Build struct {
		ID     string `json:"_id"`
		Status string `json:"status"`
		Branch string `json:"branch"`
	} `json:"build"`
}

func (c *CodemagicClient) do(method, path string, body any) ([]byte, int, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, apiBase+path, r)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("x-auth-token", c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return data, resp.StatusCode, nil
}

func parseWorkflows(workflowIDs []string, workflows workflowMap) []WorkflowInfo {
	var out []WorkflowInfo
	seen := map[string]bool{}
	for _, id := range workflowIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		name := id
		if wf, ok := workflows[id]; ok && wf.Name != "" {
			name = wf.Name
		}
		out = append(out, WorkflowInfo{ID: id, Name: name})
	}
	for id, wf := range workflows {
		if seen[id] {
			continue
		}
		name := wf.Name
		if name == "" {
			name = id
		}
		out = append(out, WorkflowInfo{ID: id, Name: name})
	}
	return out
}

func (c *CodemagicClient) ListApps() ([]AppInfo, error) {
	data, code, err := c.do("GET", "/apps", nil)
	if err != nil {
		return nil, err
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("list apps failed (%d): %s", code, string(data))
	}
	var res appListResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	var out []AppInfo
	for _, a := range res.Apps {
		out = append(out, AppInfo{
			ID:        a.ID,
			AppName:   a.AppName,
			Workflows: parseWorkflows(a.WorkflowIDs, a.Workflows),
		})
	}
	return out, nil
}

func (c *CodemagicClient) GetApp(appID string) (*AppInfo, error) {
	data, code, err := c.do("GET", "/apps/"+appID, nil)
	if err != nil {
		return nil, err
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("get app failed (%d): %s", code, string(data))
	}
	var res appDetailResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	a := res.Application
	return &AppInfo{
		ID:        a.ID,
		AppName:   a.AppName,
		Workflows: parseWorkflows(a.WorkflowIDs, a.Workflows),
	}, nil
}

type StartBuildOpts struct {
	AppID      string
	WorkflowID string
	Branch     string
}

func (c *CodemagicClient) StartBuild(opts StartBuildOpts) (string, error) {
	payload := map[string]string{
		"appId":      opts.AppID,
		"workflowId": opts.WorkflowID,
		"branch":     opts.Branch,
	}
	data, code, err := c.do("POST", "/builds", payload)
	if err != nil {
		return "", err
	}
	if code != http.StatusOK && code != http.StatusCreated {
		return "", fmt.Errorf("start build failed (%d): %s", code, string(data))
	}
	var res buildResponse
	if err := json.Unmarshal(data, &res); err != nil {
		var alt struct {
			Build struct {
				ID string `json:"_id"`
			} `json:"build"`
		}
		if err2 := json.Unmarshal(data, &alt); err2 == nil && alt.Build.ID != "" {
			return alt.Build.ID, nil
		}
		return "", fmt.Errorf("parse build response: %s", string(data))
	}
	if res.BuildID == "" {
		var alt struct {
			Build struct {
				ID string `json:"_id"`
			} `json:"build"`
		}
		if err := json.Unmarshal(data, &alt); err == nil {
			return alt.Build.ID, nil
		}
	}
	return res.BuildID, nil
}

func (c *CodemagicClient) GetBuild(buildID string) (string, error) {
	data, code, err := c.do("GET", "/builds/"+buildID, nil)
	if err != nil {
		return "", err
	}
	if code != http.StatusOK {
		return "", fmt.Errorf("get build failed (%d): %s", code, string(data))
	}
	var res buildStatusResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return "", err
	}
	return res.Build.Status, nil
}

func pickApp(client *CodemagicClient) (string, error) {
	apps, err := client.ListApps()
	if err != nil {
		return "", err
	}
	if len(apps) == 0 {
		return "", fmt.Errorf("no Codemagic apps — connect your repo at codemagic.io first")
	}
	fmt.Println("Codemagic apps:")
	for i, a := range apps {
		fmt.Printf("  [%d] %s (%s)\n", i+1, a.AppName, a.ID)
	}
	choice := ui.Ask("Select app number")
	var idx int
	fmt.Sscanf(choice, "%d", &idx)
	if idx < 1 || idx > len(apps) {
		return "", fmt.Errorf("invalid selection")
	}
	return apps[idx-1].ID, nil
}

func pickWorkflow(client *CodemagicClient, appID, current string) (string, error) {
	if current != "" {
		return current, nil
	}
	app, err := client.GetApp(appID)
	if err != nil {
		return "", err
	}
	if len(app.Workflows) == 0 {
		return "", fmt.Errorf("no UI workflows found — configure a workflow in Codemagic Workflow Editor (not codemagic.yaml)")
	}
	fmt.Println("Codemagic workflows (from UI):")
	for i, w := range app.Workflows {
		fmt.Printf("  [%d] %s\n     id: %s\n", i+1, w.Name, w.ID)
	}
	choice := ui.Ask("Select workflow number")
	var idx int
	fmt.Sscanf(choice, "%d", &idx)
	if idx < 1 || idx > len(app.Workflows) {
		return "", fmt.Errorf("invalid selection")
	}
	return app.Workflows[idx-1].ID, nil
}

// InitOpts configures Codemagic via UI workflow (default) or optional codemagic.yaml.
type InitOpts struct {
	Token          string
	AppID          string
	WorkflowID     string
	WithYAML       bool
	ASCIntegration string
}

func InitCodemagic(proj *flutter.Project, bundleID string, opts InitOpts) (*config.GlobalConfig, error) {
	global, err := config.LoadGlobal()
	if err != nil {
		return nil, err
	}
	if opts.Token != "" {
		global.CodemagicToken = opts.Token
	}

	projCfg, err := config.LoadProject(proj.Root)
	if err != nil {
		return nil, err
	}
	if opts.AppID != "" {
		projCfg.CodemagicAppID = opts.AppID
	}
	if opts.WorkflowID != "" {
		projCfg.CodemagicWorkflowID = opts.WorkflowID
	}
	if bundleID != "" {
		projCfg.BundleID = bundleID
	}

	client := NewCodemagicClient(global.CodemagicToken)

	if projCfg.CodemagicAppID == "" && global.CodemagicToken != "" {
		ui.PrintStep("Select Codemagic app for this Flutter project:")
		appID, err := pickApp(client)
		if err != nil {
			return nil, err
		}
		projCfg.CodemagicAppID = appID
	}

	if projCfg.CodemagicWorkflowID == "" && global.CodemagicToken != "" && projCfg.CodemagicAppID != "" {
		ui.PrintStep("Select iOS workflow (configured in Codemagic UI):")
		wfID, err := pickWorkflow(client, projCfg.CodemagicAppID, "")
		if err != nil {
			return nil, err
		}
		projCfg.CodemagicWorkflowID = wfID
	}

	if err := config.SaveGlobal(global); err != nil {
		return nil, err
	}
	if err := config.SaveProject(proj.Root, projCfg); err != nil {
		return nil, err
	}
	ui.PrintOK("Saved Codemagic app + workflow to .automation/config.json (this project only)")

	if opts.WithYAML {
		if err := writeCodemagicYAML(proj, bundleID, opts.ASCIntegration); err != nil {
			return nil, err
		}
	} else {
		ui.PrintOK("Using Codemagic UI workflow (no codemagic.yaml in repo)")
		printUISetupGuide()
	}

	return global, nil
}

func printUISetupGuide() {
	ui.PrintStep("One-time setup on codemagic.io:")
	ui.PrintStep("  1. Applications → connect Git repo")
	ui.PrintStep("  2. Workflow Editor → Flutter → build ipa → Publish to TestFlight")
	ui.PrintStep("  3. Code signing → App Store Connect API (.p8 file)")
	ui.PrintStep("  4. Save workflow")
	ui.PrintStep("Then: git push → automation ios-release --branch <branch> --wait")
	ui.PrintWarn("If codemagic.yaml exists in repo, delete it or Codemagic may prefer yaml over UI workflow")
}

func writeCodemagicYAML(proj *flutter.Project, bundleID, ascIntegration string) error {
	if ascIntegration == "" {
		ui.PrintStep("App Store Connect integration name (Codemagic Team integrations):")
		ascIntegration = ui.Ask(`Name [codemagic] — e.g. "Hi Car"`)
		if ascIntegration == "" {
			ascIntegration = "codemagic"
		}
	}
	if strings.Contains(ascIntegration, " ") && !strings.HasPrefix(ascIntegration, `"`) {
		ascIntegration = `"` + ascIntegration + `"`
	}
	yamlPath := filepath.Join(proj.Root, "codemagic.yaml")
	content := renderCodemagicTemplate(proj, bundleID, ascIntegration)
	if err := os.WriteFile(yamlPath, []byte(content), 0o644); err != nil {
		return err
	}
	ui.PrintOK("Created codemagic.yaml (advanced / optional)")
	return nil
}

func renderCodemagicTemplate(proj *flutter.Project, bundleID, ascIntegration string) string {
	content := strings.ReplaceAll(codemagicTemplate, "{{BUNDLE_ID}}", bundleID)
	content = strings.ReplaceAll(content, "{{ASC_INTEGRATION}}", ascIntegration)

	flutterCmd := "flutter"
	fvmSetup := ""
	envFlutter := "      flutter: stable\n"

	if flutter.UsesFVM(proj.Root) {
		flutterCmd = "fvm flutter"
		envFlutter = ""
		fvmSetup = `      - name: Setup FVM
        script: |
          dart pub global activate fvm
          export PATH="$PATH:$HOME/.pub-cache/bin"
          fvm install
`
	}

	content = strings.ReplaceAll(content, "{{FLUTTER_CMD}}", flutterCmd)
	content = strings.ReplaceAll(content, "{{FVM_SETUP}}", fvmSetup)
	content = strings.ReplaceAll(content, "{{ENV_FLUTTER}}", envFlutter)
	return content
}

func DeployCodemagic(proj *flutter.Project, token, appID, workflowID, branch string, wait bool) (string, error) {
	client := NewCodemagicClient(token)

	if appID == "" {
		var err error
		appID, err = pickApp(client)
		if err != nil {
			return "", err
		}
	}

	workflowID, err := pickWorkflow(client, appID, workflowID)
	if err != nil {
		return "", err
	}

	if branch == "" {
		branch = "main"
	}

	ui.PrintStep(fmt.Sprintf("Codemagic UI build → app=%s workflow=%s branch=%s", appID, workflowID, branch))
	buildID, err := client.StartBuild(StartBuildOpts{
		AppID:      appID,
		WorkflowID: workflowID,
		Branch:     branch,
	})
	if err != nil {
		return workflowID, err
	}
	ui.PrintOK(fmt.Sprintf("Build started: %s", buildID))
	fmt.Printf("Track: https://codemagic.io/builds/%s\n", buildID)

	if !wait {
		return workflowID, nil
	}

	ui.PrintStep("Waiting for build (Ctrl+C to detach)...")
	for {
		status, err := client.GetBuild(buildID)
		if err != nil {
			return workflowID, err
		}
		fmt.Printf("  status: %s\n", status)
		switch strings.ToLower(status) {
		case "finished", "completed", "success":
			ui.PrintOK("Done — check TestFlight in App Store Connect")
			return workflowID, nil
		case "failed", "canceled", "cancelled":
			return workflowID, fmt.Errorf("build %s", status)
		}
		time.Sleep(15 * time.Second)
	}
}

// ConnectOpts links a private/internal Git repo to Codemagic.
type ConnectOpts struct {
	Token      string
	RepoURL    string
	SSHKeyPath string
	Passphrase string
	TeamID     string
}

type connectResponse struct {
	ID string `json:"_id"`
	Application struct {
		ID string `json:"_id"`
	} `json:"application"`
}

// ConnectRepository registers an internal/private Git repo on Codemagic via API.
func ConnectRepository(opts ConnectOpts) (appID string, err error) {
	if opts.RepoURL == "" {
		return "", fmt.Errorf("repository URL required")
	}
	client := NewCodemagicClient(opts.Token)

	if opts.SSHKeyPath == "" {
		return "", fmt.Errorf("SSH private key required for private internal Git — use --ssh-key or see: automation ios-connect --guide")
	}

	keyData, err := os.ReadFile(opts.SSHKeyPath)
	if err != nil {
		return "", fmt.Errorf("read SSH key: %w", err)
	}

	passphrase := any(nil)
	if opts.Passphrase != "" {
		passphrase = opts.Passphrase
	}

	payload := map[string]any{
		"repositoryUrl": opts.RepoURL,
		"projectType":     "flutter-app",
		"sshKey": map[string]any{
			"data":       base64.StdEncoding.EncodeToString(keyData),
			"passphrase": passphrase,
		},
	}
	if opts.TeamID != "" {
		payload["teamId"] = opts.TeamID
	}

	data, code, err := client.do("POST", "/apps/new", payload)
	if err != nil {
		return "", err
	}
	if code != http.StatusOK && code != http.StatusCreated {
		return "", fmt.Errorf("connect repo failed (%d): %s", code, string(data))
	}

	var res connectResponse
	if err := json.Unmarshal(data, &res); err != nil {
		return "", err
	}
	if res.Application.ID != "" {
		return res.Application.ID, nil
	}
	if res.ID != "" {
		return res.ID, nil
	}
	return "", fmt.Errorf("unexpected response: %s", string(data))
}

func PrintInternalGitGuide() {
	fmt.Println()
	fmt.Println("Connect internal Git to Codemagic (manual UI — recommended first time)")
	fmt.Println(strings.Repeat("─", 50))
	fmt.Println("1. codemagic.io → Add application → Other")
	fmt.Println("2. Repository URL:")
	fmt.Println("     SSH:  git@git.company.com:team/hi_car.git")
	fmt.Println("     HTTPS: https://git.company.com/team/hi_car.git")
	fmt.Println("3. SSH (khuyên dùng):")
	fmt.Println("     → Generate key pair trên Codemagic")
	fmt.Println("     → Copy public key → thêm Deploy Key trên Git nội bộ")
	fmt.Println("     → Admin Git mở port 22 (SSH) cho IP Codemagic")
	fmt.Println("4. HTTPS: username + Personal Access Token")
	fmt.Println("5. Project type: Flutter → Save workflow (build ipa + TestFlight + .p8)")
	fmt.Println("6. Trong project Flutter:")
	fmt.Println("     automation ios-init")
	fmt.Println("     automation ios-release --branch <branch> --wait")
	fmt.Println(strings.Repeat("─", 50))
	fmt.Println()
	fmt.Println("API (automation ios-connect --ssh-key) cần:")
	fmt.Println("  - Public key (.pub) đã add vào Git nội bộ trước")
	fmt.Println("  - Private key file trên máy bạn")
	fmt.Println()
}

func PrintSSHPublicKeyHint(privateKeyPath string) {
	fmt.Println("Add this public key to your internal Git (Deploy Keys):")
	cmd := execCommandHint(privateKeyPath)
	fmt.Printf("  %s\n", cmd)
}

func execCommandHint(privateKeyPath string) string {
	return fmt.Sprintf("ssh-keygen -y -f %q", privateKeyPath)
}
