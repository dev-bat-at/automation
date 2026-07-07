package android

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/submit-automation/cli/internal/flutter"
	"github.com/submit-automation/cli/internal/ui"
)

const signingBlockMarker = "// automation signing"

type SigningConfig struct {
	KeystorePath string
	Alias        string
	StorePass    string
	KeyPass      string
}

func KeyPropertiesPath(proj *flutter.Project) string {
	return filepath.Join(proj.AndroidDir(), "key.properties")
}

func HasSigningKey(proj *flutter.Project) (bool, error) {
	kp := KeyPropertiesPath(proj)
	if _, err := os.Stat(kp); os.IsNotExist(err) {
		return false, nil
	}
	if _, err := os.Stat(kp); err != nil {
		return false, err
	}
	cfg, err := LoadKeyProperties(kp)
	if err != nil {
		return false, err
	}
	storePath := cfg.StoreFile
	if !filepath.IsAbs(storePath) {
		storePath = filepath.Join(proj.AndroidDir(), storePath)
	}
	if _, err := os.Stat(storePath); os.IsNotExist(err) {
		return false, nil
	}
	return true, nil
}

type keyProps struct {
	StorePassword string
	KeyPassword   string
	KeyAlias      string
	StoreFile     string
}

func LoadKeyProperties(path string) (*keyProps, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	props := &keyProps{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k, v := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		switch k {
		case "storePassword":
			props.StorePassword = v
		case "keyPassword":
			props.KeyPassword = v
		case "keyAlias":
			props.KeyAlias = v
		case "storeFile":
			props.StoreFile = v
		}
	}
	return props, nil
}

func InitSigning(proj *flutter.Project, force bool) error {
	ok, err := HasSigningKey(proj)
	if err != nil {
		return err
	}
	if ok && !force {
		ui.PrintOK("Signing key already configured at android/key.properties")
		return EnsureGradleSigning(proj)
	}

	if !ui.Confirm("No signing key found. Create a new upload keystore?") {
		return fmt.Errorf("signing key required for release builds")
	}

	alias := ui.Ask("Key alias [upload]")
	if alias == "" {
		alias = "upload"
	}
	storePass := ui.AskSecret("Keystore password")
	keyPass := ui.AskSecret("Key password (Enter = same as keystore)")
	if keyPass == "" {
		keyPass = storePass
	}

	keystoreName := "upload-keystore.jks"
	appDir := filepath.Join(proj.AndroidDir(), "app")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return err
	}
	keystorePath := filepath.Join(appDir, keystoreName)

	ui.PrintStep("Generating keystore with keytool...")
	dname := ui.Ask("Certificate CN/Org [Flutter App]")
	if dname == "" {
		dname = "Flutter App"
	}

	args := []string{
		"-genkey", "-v",
		"-keystore", keystorePath,
		"-alias", alias,
		"-keyalg", "RSA",
		"-keysize", "2048",
		"-validity", "10000",
		"-storepass", storePass,
		"-keypass", keyPass,
		"-dname", fmt.Sprintf("CN=%s, OU=Mobile, O=%s, L=City, ST=State, C=US", dname, dname),
	}
	cmd := exec.Command("keytool", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("keytool failed: %w (is JDK installed?)", err)
	}

	relStore := filepath.ToSlash(filepath.Join("app", keystoreName))
	content := fmt.Sprintf(`storePassword=%s
keyPassword=%s
keyAlias=%s
storeFile=%s
`, storePass, keyPass, alias, relStore)

	kpPath := KeyPropertiesPath(proj)
	if err := os.WriteFile(kpPath, []byte(content), 0o600); err != nil {
		return err
	}
	ui.PrintOK("Created android/key.properties and android/app/" + keystoreName)

	if err := EnsureGradleSigning(proj); err != nil {
		return err
	}

	ui.PrintWarn("BACKUP your keystore and passwords! Loss = cannot update app on Play Store.")
	return nil
}

func EnsureGradleSigning(proj *flutter.Project) error {
	gradlePath := filepath.Join(proj.AndroidDir(), "app", "build.gradle")
	data, err := os.ReadFile(gradlePath)
	if err != nil {
		return fmt.Errorf("read build.gradle: %w", err)
	}
	content := string(data)
	if strings.Contains(content, signingBlockMarker) {
		ui.PrintOK("build.gradle already has signing config")
		return nil
	}

	block := `
` + signingBlockMarker + `
def keystoreProperties = new Properties()
def keystorePropertiesFile = rootProject.file('key.properties')
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(new FileInputStream(keystorePropertiesFile))
}
`

	signingConfigs := `
    signingConfigs {
        release {
            keyAlias keystoreProperties['keyAlias']
            keyPassword keystoreProperties['keyPassword']
            storeFile keystoreProperties['storeFile'] ? rootProject.file(keystoreProperties['storeFile']) : null
            storePassword keystoreProperties['storePassword']
        }
    }
`

	// Insert keystore properties before android {
	if strings.Contains(content, "android {") {
		content = strings.Replace(content, "android {", block+"android {", 1)
	} else {
		return fmt.Errorf("could not find 'android {' block in build.gradle")
	}

	// Add signingConfigs inside android block
	if strings.Contains(content, "signingConfigs {") {
		ui.PrintOK("signingConfigs already present")
	} else if strings.Contains(content, "defaultConfig {") {
		content = strings.Replace(content, "defaultConfig {", signingConfigs+"\n    defaultConfig {", 1)
	} else {
		return fmt.Errorf("could not find defaultConfig in build.gradle")
	}

	// Set release signingConfig
	if strings.Contains(content, "signingConfig signingConfigs.release") {
		// already set
	} else if strings.Contains(content, "buildTypes {") {
		// Try to add inside release block
		if strings.Contains(content, "release {") {
			content = strings.Replace(content, "release {", "release {\n            signingConfig signingConfigs.release", 1)
		}
	}

	if err := os.WriteFile(gradlePath, []byte(content), 0o644); err != nil {
		return err
	}
	ui.PrintOK("Updated android/app/build.gradle with release signing")
	return nil
}

func BuildAppBundle(proj *flutter.Project) error {
	ok, err := HasSigningKey(proj)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no signing key — run: automation init")
	}
	ui.PrintStep(fmt.Sprintf("Building release app bundle (%s)...", proj.FlutterLabel()))
	return proj.FlutterBuild("build", "appbundle", "--release")
}

func FindAAB(proj *flutter.Project) (string, error) {
	pattern := filepath.Join(proj.Root, "build", "app", "outputs", "bundle", "release", "app-release.aab")
	if _, err := os.Stat(pattern); err != nil {
		return "", fmt.Errorf("AAB not found at %s — run: automation build", pattern)
	}
	return pattern, nil
}
