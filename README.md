<div align="center">

# 🚀 automation

### Build & Deploy Flutter apps to Google Play + TestFlight — straight from your terminal

<br/>

![Flutter](https://img.shields.io/badge/Flutter-02569B?style=for-the-badge&logo=flutter&logoColor=white)
![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Android](https://img.shields.io/badge/Android-3DDC84?style=for-the-badge&logo=android&logoColor=white)
![iOS](https://img.shields.io/badge/iOS-000000?style=for-the-badge&logo=apple&logoColor=white)
![Codemagic](https://img.shields.io/badge/Codemagic-F45E3F?style=for-the-badge&logo=codemagic&logoColor=white)

![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-blue?style=flat-square)
![License](https://img.shields.io/badge/license-MIT-green?style=flat-square)
![Secrets](https://img.shields.io/badge/secrets-100%25%20local-brightgreen?style=flat-square)

<br/>

**🌐 Language / Ngôn ngữ**

### [🇬🇧 English](#-english) &nbsp;•&nbsp; [🇻🇳 Tiếng Việt](#-tiếng-việt)

</div>

<br/>

| Platform / Nền tảng | Build | Store |
|:---:|:---:|:---:|
| 🤖 **Android** | Local machine / Máy local | 🟢 Google Play (closed testing → production) |
| 🍎 **iOS** | ☁️ Cloud via [Codemagic](https://codemagic.io) | 🔵 TestFlight (App Store Connect) |

> 🔒 **Security / Bảo mật:** All tokens, keystores and API keys stay **only on your machine**. No middle-man server, no telemetry.
> Mọi token, keystore và API key chỉ lưu **trên máy bạn**. Không có server trung gian, không telemetry.

<br/>

---

<br/>

# 🇬🇧 English

<br/>

## 📑 Table of Contents

<table>
<tr>
<td>

1. [✅ Requirements](#-requirements)
2. [📦 Installation](#-installation)
3. [🔄 Updating](#-updating)
4. [🗂️ Where config is stored](#️-where-config-is-stored)
5. [⌨️ Command reference](#️-command-reference)
6. [🤖 Android — setup & deploy](#-android--setup--deploy)

</td>
<td>

7. [🍎 iOS — setup & deploy to TestFlight](#-ios--setup--deploy-to-testflight)
8. [🌿 Git workflow (optional)](#-git-workflow-optional)
9. [📌 FVM](#-fvm)
10. [🛠️ Troubleshooting](#️-troubleshooting)
11. [🚀 Quick release cheat-sheet](#-quick-release-cheat-sheet)
12. [👷 For maintainers](#-for-maintainers)

</td>
</tr>
</table>

<br/>

## ✅ Requirements

<table>
<tr><th align="left">Scope</th><th align="left">You need</th></tr>
<tr>
<td>🌍 <b>Everything</b></td>
<td>

- [Flutter](https://flutter.dev) (or [FVM](https://fvm.app))
- [Git](https://git-scm.com)
- A terminal (Windows PowerShell / macOS / Linux)

</td>
</tr>
<tr>
<td>🔧 <b>Build from source</b></td>
<td>

- [Go 1.21+](https://go.dev/dl/)

</td>
</tr>
<tr>
<td>🤖 <b>Android</b><br/><sub><code>build</code> · <code>deploy</code> · <code>release</code></sub></td>
<td>

- JDK 17+ (`keytool` on PATH)
- [Google Play Developer](https://play.google.com/console) account (one-time $25)
- Service account JSON (for Play Store upload)

</td>
</tr>
<tr>
<td>🍎 <b>iOS</b><br/><sub><code>ios-init</code> · <code>ios-deploy</code> · <code>ios-release</code></sub></td>
<td>

- [Apple Developer](https://developer.apple.com) account ($99/yr)
- [Codemagic](https://codemagic.io) account (free tier available)
- App Store Connect API key (`.p8` file)
- ✨ **No Mac required** — builds run on Codemagic cloud

</td>
</tr>
</table>

<br/>

## 📦 Installation

### Option 1 — Git clone (recommended)

```powershell
git clone <repo-url> submit-automation
cd submit-automation
.\scripts\install.ps1
```

**macOS / Linux:**

```bash
git clone <repo-url> submit-automation
cd submit-automation
go build -o ~/go/bin/automation .
```

### Option 2 — Manual build

```powershell
cd submit-automation
go build -o "$env:USERPROFILE\go\bin\automation.exe" .
```

### ✔️ Verify

Open a **new** terminal, go to any Flutter project:

```powershell
automation --version
automation doctor
```

> 💡 `automation` works **anywhere** — no `./` or full path needed (as long as `%USERPROFILE%\go\bin` is on your PATH).

<br/>

## 🔄 Updating

Inside the cloned folder:

```powershell
cd path\to\submit-automation
.\scripts\update.ps1
automation --version
```

- `git pull` → rebuild → overwrite the binary
- ✅ Your personal config (`%APPDATA%\automation\config.json`) is **never lost**

<br/>

## 🗂️ Where config is stored

| Data | Location |
|------|----------|
| 🔑 Codemagic token, AI key, service-account path | **Windows:** `%APPDATA%\automation\config.json` |
| | **macOS:** `~/Library/Application Support/automation/config.json` |
| | **Linux:** `~/.config/automation/config.json` |
| 🔐 Android keystore | `android/app/upload-keystore.jks` *(in project, gitignored)* |
| ⚙️ Android signing config | `android/key.properties` *(gitignored)* |

### Save config via CLI

```powershell
automation config set codemagic-token YOUR_TOKEN
automation config set play-service-account C:\path\play-sa.json
automation config set ai-api-key sk-...                       # optional, for --git-ai
automation config set ai-model gpt-4o-mini                    # optional
automation config set ai-base-url https://api.openai.com/v1   # optional
```

<br/>

## ⌨️ Command reference

### Help & version

```powershell
automation -h            # also: --help, --h
automation build -h      # per-command help
automation --version     # also: -v
```

### Commands

| Command | Description |
|---------|-------------|
| 🩺 `automation doctor` | Check Flutter, JDK, FVM, Xcode (if present) |
| 🔐 `automation init` | Create Android signing key + configure Gradle |
| 🏗️ `automation build` | Build Android App Bundle (`.aab`) |
| ⬆️ `automation deploy` | Upload `.aab` to Google Play |
| 🎯 `automation release` | Git check → build → deploy (Android, one shot) |
| 🔗 `automation ios-connect` | Connect an internal/private Git repo to Codemagic |
| 🍏 `automation ios-init` | Save token + pick Codemagic UI workflow |
| 📲 `automation ios-deploy` | Trigger UI build → TestFlight |
| 🚀 `automation ios-release` | Git check → Codemagic → TestFlight |
| 🛠️ `automation config set <key> <value>` | Save token / API key locally |

### Shared flags

| Flag | Description |
|------|-------------|
| `--no-fvm` | Use global `flutter`, ignore FVM |
| `--git-auto` | Auto commit + create branch + push before running |
| `--git-ai` | AI-generated commit message & branch name (needs `ai-api-key`) |
| `--branch <name>` | Git branch to push / build on Codemagic |

<br/>

## 🤖 Android — setup & deploy

```mermaid
flowchart LR
    A[automation init] -->|key + gradle| B[automation build]
    B -->|.aab| C[automation deploy]
    C --> D[🟢 Play Store]
```

### Step 1 — Signing key (first time)

Inside your Flutter project:

```powershell
automation init
```

This will:

1. Create `android/app/upload-keystore.jks`
2. Create `android/key.properties`
3. Patch `android/app/build.gradle` with release signing config

```
android/
├── key.properties          ← passwords + keystore path
└── app/
    └── upload-keystore.jks  ← signing key (NEVER commit)
```

> ⚠️ **Back up your keystore & passwords.** Losing them means you can never update the app on Play Store.

Recreate the key if needed:

```powershell
automation init --force
```

### Step 2 — Build the App Bundle

```powershell
automation build
```

Output → `build/app/outputs/bundle/release/app-release.aab`

### Step 3 — Configure Google Play (one time)

1. [Google Cloud Console](https://console.cloud.google.com) → create a **Service Account** → download JSON
2. [Play Console](https://play.google.com/console) → **Users and permissions** → link API access
3. Grant **Release to testing tracks** (or Admin during setup)
4. Create the app on Play Console (if not yet), matching `applicationId`

```powershell
automation config set play-service-account C:\path\play-service-account.json
```

### Step 4 — Upload to Play Store

```powershell
automation deploy
# or specify track / service account:
automation deploy --track alpha --service-account C:\path\sa.json
```

| Track | Meaning |
|-------|---------|
| `internal` | Internal testing |
| `alpha` | Closed testing *(default)* |
| `beta` | Open / closed beta |
| `production` | Production |

### One command for the whole Android flow

```powershell
automation release --git-auto
```

### 📌 App version

The tool **does not auto-bump** the version. Increase it in `pubspec.yaml` before deploying:

```yaml
version: 1.0.6+10   # version name + build number (must increase every upload)
```

<br/>

## 🍎 iOS — setup & deploy to TestFlight

iOS **cannot build locally on Windows**. You configure everything on **Codemagic web** — `automation` just **triggers the build** from your terminal.

```mermaid
flowchart LR
    A[Codemagic UI<br/>workflow + .p8] --> B[automation ios-init]
    B --> C[git push]
    C --> D[automation ios-release]
    D --> E[🔵 TestFlight]
```

> ✅ **No `codemagic.yaml` required** in your repo. If one exists and causes errors, delete it.

### Step 1 — Apple Developer (one time)

1. Join the [Apple Developer Program](https://developer.apple.com/programs/)
2. [App Store Connect](https://appstoreconnect.apple.com) → create an **App** (Bundle ID matching your project)
3. Create an **API key `.p8`** (Users and Access → Integrations → App Store Connect API)

### Step 2 — Connect Git to Codemagic

Codemagic **cannot see internal Git automatically** — connect it once.

<details>
<summary><b>Option A — UI (easiest, recommended)</b></summary>

<br/>

```powershell
automation ios-connect --guide
```

Then on [codemagic.io](https://codemagic.io):

1. **Add application** → **Other** (not GitHub/GitLab cloud)
2. **Repository URL** — your internal clone URL:
   - SSH: `git@git.company.com:team/hi_car.git`
   - HTTPS: `https://git.company.com/team/hi_car.git`
3. **SSH (recommended):**
   - Click **Generate key pair** on Codemagic
   - Copy the **public key** → add as **Deploy Key** on your internal Git
   - Ask your Git admin to open **port 22** so Codemagic can clone
4. **HTTPS:** username + Personal Access Token
5. Project type: **Flutter** → create workflow (build ipa + `.p8` + TestFlight)

</details>

<details>
<summary><b>Option B — API from terminal</b></summary>

<br/>

```powershell
# Create an SSH key pair and add the public key (.pub) to your internal Git first
automation ios-connect `
  --repo git@git.company.com:team/hi_car.git `
  --ssh-key C:\Users\you\.ssh\codemagic_hi_car
```

> 🔒 No permission on the Git server? You **cannot add a deploy key yourself** — ask an admin to add the key, or use HTTPS + a token they provide.

</details>

### Step 3 — Codemagic workflow + Apple `.p8`

1. [codemagic.io](https://codemagic.io) — app already connected (Step 2)
2. **Workflow Editor** (no yaml):
   - Flutter project
   - `flutter pub get` → `pod install` → `flutter build ipa` (or `fvm flutter` if using FVM)
   - **Code signing** → App Store Connect API → upload `.p8` (Key ID + Issuer ID)
   - **Publishing** → TestFlight
3. **Save** the workflow
4. **User settings** → **Codemagic API** → create a token (for `automation`)

### Step 4 — `automation ios-init` (once per machine)

```powershell
cd D:\path\to\your-flutter-project
automation ios-init
```

Saves your Codemagic token and lets you pick the **app + workflow** from the UI (stored in config, no yaml created).

### Step 5 — Remove `codemagic.yaml` if present (recommended)

```powershell
git rm codemagic.yaml
git commit -m "chore: use Codemagic UI workflow only"
git push
```

### Step 6 — Release to TestFlight

```powershell
git push origin 1.0.6
automation ios-release --branch 1.0.6 --wait
```

Or auto commit + push:

```powershell
automation ios-release --git-auto --branch 1.0.6 --wait
```

Track builds → https://codemagic.io/builds/

### iOS commands

| Command | Description |
|---------|-------------|
| `automation ios-connect --guide` | Guide for connecting internal Git |
| `automation ios-connect --repo ... --ssh-key ...` | Connect repo via API |
| `automation ios-init` | Save token + pick UI app/workflow |
| `automation ios-deploy --branch X --wait` | Trigger build (code already pushed) |
| `automation ios-release --git-auto --branch X --wait` | Git + build + TestFlight |

Saved config (no need to retype):

```powershell
automation config set codemagic-token ...
automation config set codemagic-app-id ...
automation config set codemagic-workflow ...
```

<details>
<summary><b>Advanced — still want a <code>codemagic.yaml</code>?</b></summary>

<br/>

```powershell
automation ios-init --with-yaml
```

Only use this when your team wants config-as-code. By default **no** file is created.

</details>

<br/>

## 🌿 Git workflow (optional)

Before `build`, `deploy`, `release`, `ios-deploy`, `ios-release`, the tool auto-checks:

| Check | Behavior |
|-------|----------|
| Uncommitted files | Warns; iOS **blocks** unless `--git-auto` |
| Unpushed commits | Warns (iOS cloud won't see new code) |
| `pubspec.yaml` version equals remote | Warns — store may reject |

### Examples

```powershell
# Warn only, ask to continue
automation build

# Auto commit + branch + push, then continue
automation release --git-auto

# AI-generated commit message & branch
automation config set ai-api-key sk-...
automation ios-release --git-auto --git-ai --branch 1.0.6 --wait
```

<br/>

## 📌 FVM

If your project has `.fvmrc` or `.fvm/fvm_config.json`, the tool automatically runs `fvm flutter` instead of global `flutter`.

```powershell
automation doctor     # shows FVM + pinned version
automation build      # fvm flutter build appbundle --release
```

Ignore FVM:

```powershell
automation --no-fvm build
```

Install FVM (if missing):

```powershell
dart pub global activate fvm
fvm install
```

<br/>

## 🛠️ Troubleshooting

<details>
<summary>❌ <code>blocked by git checks</code> / <code>iOS deploy needs committed code on Git</code></summary>

<br/>

**Cause:** Uncommitted or unpushed files.

```powershell
git add -A && git commit -m "release" && git push
automation ios-release --branch your-branch --wait
# or:
automation ios-release --git-auto --branch your-branch --wait
```

</details>

<details>
<summary>❌ <code>No valid code signing certificates</code> / <code>No matching profiles</code></summary>

<br/>

Usually a `codemagic.yaml` in the repo conflicts with the UI workflow.

```powershell
git rm codemagic.yaml
git commit -m "chore: remove codemagic.yaml, use UI workflow"
git push
automation ios-init    # pick the UI workflow again
automation ios-release --branch your-branch --wait
```

Signing + TestFlight are configured in the **Codemagic Workflow Editor** + `.p8` file.

</details>

<details>
<summary>❌ <code>App Store Connect integration ... does not exist</code></summary>

<br/>

**Cause:** The integration name in `codemagic.yaml` doesn't match the Codemagic UI.

**Fix:** Change `app_store_connect:` in `codemagic.yaml` to the name you set when adding the key (e.g. `"Hi Car"`) → commit → push → rebuild. Or just drop the yaml and use the UI workflow.

</details>

<details>
<summary>❌ <code>no Codemagic apps found</code></summary>

<br/>

**Cause:** Repo not connected on codemagic.io.

**Fix:** Codemagic → Applications → Add application → connect Git repo.

</details>

<details>
<summary>❌ <code>no signing key</code> / <code>AAB not found</code></summary>

<br/>

```powershell
automation init     # create signing key
automation build    # then build
automation deploy
```

</details>

<details>
<summary>⚠️ <code>pubspec version unchanged</code></summary>

<br/>

Bump the build number in `pubspec.yaml` (the tool won't auto-bump):

```yaml
version: 1.0.6+11
```

</details>

<br/>

## 🚀 Quick release cheat-sheet

**Android**

```powershell
cd your-flutter-project
# bump version in pubspec.yaml first
automation release --git-auto --track alpha
```

**iOS**

```powershell
git rm codemagic.yaml   # if present
git push
automation ios-init
automation ios-release --git-auto --branch 1.0.6 --wait
```

<br/>

## 👷 For maintainers

### Release a new version

1. Edit `cmd/version.go` (e.g. `0.1.0` → `0.1.1`)
2. Commit + push
3. Optional: `git tag v0.1.1 && git push origin v0.1.1`
4. Tell users: run `.\scripts\update.ps1` in their clone

### Repo structure

```
submit-automation/
├── cmd/                 # CLI commands (cobra)
├── internal/
│   ├── android/         # Signing, Play Store API
│   ├── ios/             # Codemagic client, yaml template
│   ├── git/             # Preflight, auto commit/push, AI
│   ├── flutter/         # Project detection, FVM
│   └── config/          # Local config storage
├── scripts/
│   ├── install.ps1      # Install globally
│   └── update.ps1       # git pull + reinstall
└── main.go
```

<br/>

<div align="center">

[⬆️ Back to top](#-automation) &nbsp;•&nbsp; [🇻🇳 Chuyển sang Tiếng Việt](#-tiếng-việt)

</div>

<br/>

---

<br/>

# 🇻🇳 Tiếng Việt

<br/>

CLI mã nguồn mở giúp **build & deploy app Flutter** lên Google Play và TestFlight ngay từ terminal.

## 📑 Mục lục

<table>
<tr>
<td>

1. [✅ Yêu cầu hệ thống](#-yêu-cầu-hệ-thống)
2. [📦 Cài đặt](#-cài-đặt)
3. [🔄 Cập nhật bản mới](#-cập-nhật-bản-mới)
4. [🗂️ Cấu hình lưu ở đâu](#️-cấu-hình-lưu-ở-đâu)
5. [⌨️ Danh sách lệnh](#️-danh-sách-lệnh)
6. [🤖 Android — cấu hình & deploy](#-android--cấu-hình--deploy)

</td>
<td>

7. [🍎 iOS — cấu hình & deploy TestFlight](#-ios--cấu-hình--deploy-testflight)
8. [🌿 Git workflow (tùy chọn)](#-git-workflow-tùy-chọn)
9. [📌 FVM](#-fvm-1)
10. [🛠️ Xử lý lỗi thường gặp](#️-xử-lý-lỗi-thường-gặp)
11. [🚀 Quy trình release nhanh](#-quy-trình-release-nhanh)
12. [👷 Dành cho maintainer](#-dành-cho-maintainer)

</td>
</tr>
</table>

<br/>

## ✅ Yêu cầu hệ thống

<table>
<tr><th align="left">Phạm vi</th><th align="left">Cần có</th></tr>
<tr>
<td>🌍 <b>Mọi lệnh</b></td>
<td>

- [Flutter](https://flutter.dev) (hoặc [FVM](https://fvm.app))
- [Git](https://git-scm.com)
- Terminal (Windows PowerShell / macOS / Linux)

</td>
</tr>
<tr>
<td>🔧 <b>Build từ source</b></td>
<td>

- [Go 1.21+](https://go.dev/dl/)

</td>
</tr>
<tr>
<td>🤖 <b>Android</b><br/><sub><code>build</code> · <code>deploy</code> · <code>release</code></sub></td>
<td>

- JDK 17+ (`keytool` trong PATH)
- Tài khoản [Google Play Developer](https://play.google.com/console) (một lần $25)
- Service account JSON (khi upload Play Store)

</td>
</tr>
<tr>
<td>🍎 <b>iOS</b><br/><sub><code>ios-init</code> · <code>ios-deploy</code> · <code>ios-release</code></sub></td>
<td>

- Tài khoản [Apple Developer](https://developer.apple.com) ($99/năm)
- Tài khoản [Codemagic](https://codemagic.io) (có free tier)
- App Store Connect API key (file `.p8`)
- ✨ **Không cần Mac** — build chạy trên cloud Codemagic

</td>
</tr>
</table>

<br/>

## 📦 Cài đặt

### Cách 1 — Git clone (khuyên dùng)

```powershell
git clone <repo-url> submit-automation
cd submit-automation
.\scripts\install.ps1
```

**macOS / Linux:**

```bash
git clone <repo-url> submit-automation
cd submit-automation
go build -o ~/go/bin/automation .
```

### Cách 2 — Build thủ công

```powershell
cd submit-automation
go build -o "$env:USERPROFILE\go\bin\automation.exe" .
```

### ✔️ Kiểm tra

Mở terminal **mới**, vào bất kỳ project Flutter:

```powershell
automation --version
automation doctor
```

> 💡 `automation` dùng được **mọi nơi** — không cần `./` hay đường dẫn đầy đủ (miễn `%USERPROFILE%\go\bin` có trong PATH).

<br/>

## 🔄 Cập nhật bản mới

Trong thư mục đã clone:

```powershell
cd path\to\submit-automation
.\scripts\update.ps1
automation --version
```

- `git pull` → build lại → ghi đè binary
- ✅ Config cá nhân (`%APPDATA%\automation\config.json`) **không bị mất**

<br/>

## 🗂️ Cấu hình lưu ở đâu

| Dữ liệu | Vị trí |
|---------|--------|
| 🔑 Token Codemagic, AI key, path service account | **Windows:** `%APPDATA%\automation\config.json` |
| | **macOS:** `~/Library/Application Support/automation/config.json` |
| | **Linux:** `~/.config/automation/config.json` |
| 🔐 Android keystore | `android/app/upload-keystore.jks` *(trong project, gitignored)* |
| ⚙️ Android signing config | `android/key.properties` *(gitignored)* |

### Lưu config qua CLI

```powershell
automation config set codemagic-token YOUR_TOKEN
automation config set play-service-account C:\path\play-sa.json
automation config set ai-api-key sk-...                       # tùy chọn, cho --git-ai
automation config set ai-model gpt-4o-mini                    # tùy chọn
automation config set ai-base-url https://api.openai.com/v1   # tùy chọn
```

<br/>

## ⌨️ Danh sách lệnh

### Help & version

```powershell
automation -h            # hoặc: --help, --h
automation build -h      # help từng lệnh
automation --version     # hoặc: -v
```

### Các lệnh

| Lệnh | Mô tả |
|------|-------|
| 🩺 `automation doctor` | Kiểm tra Flutter, JDK, FVM, Xcode (nếu có) |
| 🔐 `automation init` | Tạo Android signing key + cấu hình Gradle |
| 🏗️ `automation build` | Build Android App Bundle (`.aab`) |
| ⬆️ `automation deploy` | Upload `.aab` lên Google Play |
| 🎯 `automation release` | Git check → build → deploy (Android, một lượt) |
| 🔗 `automation ios-connect` | Connect Git nội bộ / private với Codemagic |
| 🍏 `automation ios-init` | Lưu token + chọn Codemagic UI workflow |
| 📲 `automation ios-deploy` | Trigger build UI → TestFlight |
| 🚀 `automation ios-release` | Git check → Codemagic → TestFlight |
| 🛠️ `automation config set <key> <value>` | Lưu token / API key local |

### Flags dùng chung

| Flag | Mô tả |
|------|-------|
| `--no-fvm` | Dùng `flutter` global, bỏ qua FVM |
| `--git-auto` | Tự commit + tạo nhánh + push trước khi chạy |
| `--git-ai` | AI sinh commit message & tên nhánh (cần `ai-api-key`) |
| `--branch <tên>` | Nhánh Git để push / Codemagic build |

<br/>

## 🤖 Android — cấu hình & deploy

```mermaid
flowchart LR
    A[automation init] -->|key + gradle| B[automation build]
    B -->|.aab| C[automation deploy]
    C --> D[🟢 Play Store]
```

### Bước 1 — Signing key (lần đầu)

Trong thư mục project Flutter:

```powershell
automation init
```

Tool sẽ:

1. Tạo `android/app/upload-keystore.jks`
2. Tạo `android/key.properties`
3. Patch `android/app/build.gradle` với cấu hình signing release

```
android/
├── key.properties          ← mật khẩu + đường dẫn keystore
└── app/
    └── upload-keystore.jks  ← file key (KHÔNG commit lên Git)
```

> ⚠️ **Backup keystore và mật khẩu.** Mất key = không update được app trên Play Store.

Tạo lại key (nếu cần):

```powershell
automation init --force
```

### Bước 2 — Build App Bundle

```powershell
automation build
```

Output → `build/app/outputs/bundle/release/app-release.aab`

### Bước 3 — Cấu hình Google Play (một lần)

1. [Google Cloud Console](https://console.cloud.google.com) → tạo **Service Account** → tải file JSON
2. [Play Console](https://play.google.com/console) → **Users and permissions** → liên kết API access
3. Cấp quyền **Release to testing tracks** (hoặc Admin lúc setup)
4. Tạo app trên Play Console (nếu chưa có), `applicationId` khớp project

```powershell
automation config set play-service-account C:\path\play-service-account.json
```

### Bước 4 — Upload Play Store

```powershell
automation deploy
# hoặc chỉ định track / service account:
automation deploy --track alpha --service-account C:\path\sa.json
```

| Track | Ý nghĩa |
|-------|---------|
| `internal` | Internal testing |
| `alpha` | Closed testing *(mặc định)* |
| `beta` | Open / closed beta |
| `production` | Production |

### Một lệnh cho cả flow Android

```powershell
automation release --git-auto
```

### 📌 Version app

Tool **không tự bump** version. Bạn tự tăng trong `pubspec.yaml` trước khi deploy:

```yaml
version: 1.0.6+10   # tên version + build number (phải tăng mỗi lần upload)
```

<br/>

## 🍎 iOS — cấu hình & deploy TestFlight

iOS **không build local trên Windows**. Bạn cấu hình trên **Codemagic web** → `automation` chỉ **trigger build** từ terminal.

```mermaid
flowchart LR
    A[Codemagic UI<br/>workflow + .p8] --> B[automation ios-init]
    B --> C[git push]
    C --> D[automation ios-release]
    D --> E[🔵 TestFlight]
```

> ✅ **Không cần `codemagic.yaml`** trong repo. Nếu file đó đang có và gây lỗi → xóa đi.

### Bước 1 — Apple Developer (một lần)

1. Đăng ký [Apple Developer Program](https://developer.apple.com/programs/)
2. [App Store Connect](https://appstoreconnect.apple.com) → tạo **App** (Bundle ID khớp project)
3. Tạo **API key `.p8`** (Users and Access → Integrations → App Store Connect API)

### Bước 2 — Connect Git với Codemagic

Codemagic **không tự thấy** Git nội bộ — phải connect thủ công **một lần**.

<details>
<summary><b>Cách A — UI (dễ nhất, khuyên dùng)</b></summary>

<br/>

```powershell
automation ios-connect --guide
```

Rồi trên [codemagic.io](https://codemagic.io):

1. **Add application** → **Other** (không phải GitHub/GitLab cloud)
2. **Repository URL** — URL clone Git nội bộ:
   - SSH: `git@git.congty.com:team/hi_car.git`
   - HTTPS: `https://git.congty.com/team/hi_car.git`
3. **SSH (khuyên dùng):**
   - Bấm **Generate key pair** trên Codemagic
   - Copy **public key** → thêm **Deploy Key** trên Git nội bộ (GitLab/Gitea/…)
   - Nhờ admin Git mở **port 22** cho Codemagic clone được
4. **HTTPS:** username + Personal Access Token
5. Project type: **Flutter** → tạo workflow (build ipa + `.p8` + TestFlight)

</details>

<details>
<summary><b>Cách B — API từ terminal</b></summary>

<br/>

```powershell
# Tạo SSH key pair, add public key (.pub) vào Git nội bộ trước
automation ios-connect `
  --repo git@git.congty.com:team/hi_car.git `
  --ssh-key C:\Users\you\.ssh\codemagic_hi_car
```

> 🔒 Không có quyền trên Git server? Bạn **không thể tự add deploy key** — nhờ admin add key giúp, hoặc dùng HTTPS + token do admin cấp.

</details>

### Bước 3 — Codemagic workflow + Apple `.p8`

1. [codemagic.io](https://codemagic.io) — app đã connect Git (bước 2)
2. **Workflow Editor** (không dùng yaml):
   - Flutter project
   - `flutter pub get` → `pod install` → `flutter build ipa` (hoặc `fvm flutter` nếu dùng FVM)
   - **Code signing** → App Store Connect API → upload `.p8` (Key ID + Issuer ID)
   - **Publishing** → TestFlight
3. **Save** workflow
4. **User settings** → **Codemagic API** → tạo token (cho `automation`)

### Bước 4 — `automation ios-init` (một lần / máy)

```powershell
cd D:\path\to\your-flutter-project
automation ios-init
```

Lưu Codemagic token + cho bạn chọn **app + workflow** từ UI (lưu vào config, không tạo yaml).

### Bước 5 — Xóa `codemagic.yaml` nếu có (khuyên dùng)

```powershell
git rm codemagic.yaml
git commit -m "chore: use Codemagic UI workflow only"
git push
```

### Bước 6 — Release lên TestFlight

```powershell
git push origin 1.0.6
automation ios-release --branch 1.0.6 --wait
```

Hoặc tự commit + push:

```powershell
automation ios-release --git-auto --branch 1.0.6 --wait
```

Theo dõi build → https://codemagic.io/builds/

### Lệnh iOS

| Lệnh | Mô tả |
|------|-------|
| `automation ios-connect --guide` | Hướng dẫn connect Git nội bộ |
| `automation ios-connect --repo ... --ssh-key ...` | Connect repo qua API |
| `automation ios-init` | Lưu token + chọn app/workflow UI |
| `automation ios-deploy --branch X --wait` | Trigger build (đã push code) |
| `automation ios-release --git-auto --branch X --wait` | Git + build + TestFlight |

Config đã lưu (không cần gõ lại):

```powershell
automation config set codemagic-token ...
automation config set codemagic-app-id ...
automation config set codemagic-workflow ...
```

<details>
<summary><b>Nâng cao — vẫn muốn <code>codemagic.yaml</code>?</b></summary>

<br/>

```powershell
automation ios-init --with-yaml
```

Chỉ dùng khi team muốn config-as-code. Mặc định **không** tạo file này.

</details>

<br/>

## 🌿 Git workflow (tùy chọn)

Trước `build`, `deploy`, `release`, `ios-deploy`, `ios-release` — tool tự kiểm tra:

| Kiểm tra | Hành vi |
|----------|---------|
| File chưa commit | Cảnh báo; iOS **chặn** nếu không dùng `--git-auto` |
| Commit chưa push | Cảnh báo (iOS cloud không thấy code mới) |
| `pubspec.yaml` version trùng remote | Cảnh báo — store có thể reject |

### Ví dụ

```powershell
# Chỉ cảnh báo, hỏi có tiếp tục không
automation build

# Tự commit + nhánh + push rồi chạy tiếp
automation release --git-auto

# AI sinh commit message & tên nhánh
automation config set ai-api-key sk-...
automation ios-release --git-auto --git-ai --branch 1.0.6 --wait
```

<br/>

## 📌 FVM

Nếu project có `.fvmrc` hoặc `.fvm/fvm_config.json`, tool tự chạy `fvm flutter` thay vì `flutter` global.

```powershell
automation doctor     # hiển thị FVM + version pin
automation build      # fvm flutter build appbundle --release
```

Bỏ qua FVM:

```powershell
automation --no-fvm build
```

Cài FVM (nếu chưa có):

```powershell
dart pub global activate fvm
fvm install
```

<br/>

## 🛠️ Xử lý lỗi thường gặp

<details>
<summary>❌ <code>blocked by git checks</code> / <code>iOS deploy needs committed code on Git</code></summary>

<br/>

**Nguyên nhân:** Còn file chưa commit hoặc chưa push.

```powershell
git add -A && git commit -m "release" && git push
automation ios-release --branch your-branch --wait
# hoặc:
automation ios-release --git-auto --branch your-branch --wait
```

</details>

<details>
<summary>❌ <code>No valid code signing certificates</code> / <code>No matching profiles</code></summary>

<br/>

Thường do `codemagic.yaml` trong repo conflict với workflow UI.

```powershell
git rm codemagic.yaml
git commit -m "chore: remove codemagic.yaml, use UI workflow"
git push
automation ios-init    # chọn lại workflow UI
automation ios-release --branch your-branch --wait
```

Signing + TestFlight cấu hình trong **Codemagic Workflow Editor** + file `.p8`.

</details>

<details>
<summary>❌ <code>App Store Connect integration ... does not exist</code></summary>

<br/>

**Nguyên nhân:** Tên integration trong `codemagic.yaml` không khớp Codemagic UI.

**Sửa:** Đổi `app_store_connect:` trong `codemagic.yaml` → tên bạn đặt khi add key (vd `"Hi Car"`) → commit → push → build lại. Hoặc bỏ yaml, dùng workflow UI.

</details>

<details>
<summary>❌ <code>no Codemagic apps found</code></summary>

<br/>

**Nguyên nhân:** Chưa connect repo trên codemagic.io.

**Sửa:** Codemagic → Applications → Add application → connect Git repo.

</details>

<details>
<summary>❌ <code>no signing key</code> / <code>AAB not found</code></summary>

<br/>

```powershell
automation init     # tạo signing key
automation build    # rồi build
automation deploy
```

</details>

<details>
<summary>⚠️ <code>pubspec version unchanged</code></summary>

<br/>

Tăng build number trong `pubspec.yaml` (tool không tự bump):

```yaml
version: 1.0.6+11
```

</details>

<br/>

## 🚀 Quy trình release nhanh

**Android**

```powershell
cd your-flutter-project
# tăng version trong pubspec.yaml trước
automation release --git-auto --track alpha
```

**iOS**

```powershell
git rm codemagic.yaml   # nếu đang có
git push
automation ios-init
automation ios-release --git-auto --branch 1.0.6 --wait
```

<br/>

## 👷 Dành cho maintainer

### Phát hành version mới

1. Sửa `cmd/version.go` (vd `0.1.0` → `0.1.1`)
2. Commit + push
3. Tuỳ chọn: `git tag v0.1.1 && git push origin v0.1.1`
4. Báo user: chạy `.\scripts\update.ps1` trong folder clone

### Cấu trúc repo

```
submit-automation/
├── cmd/                 # Lệnh CLI (cobra)
├── internal/
│   ├── android/         # Signing, Play Store API
│   ├── ios/             # Codemagic client, yaml template
│   ├── git/             # Preflight, auto commit/push, AI
│   ├── flutter/         # Detect project, FVM
│   └── config/          # Local config storage
├── scripts/
│   ├── install.ps1      # Cài global
│   └── update.ps1       # git pull + cài lại
└── main.go
```

<br/>

---

<div align="center">

### 📄 License / Giấy phép

**MIT**

<sub>Made with ❤️ for Flutter developers · Dành cho lập trình viên Flutter</sub>

<br/>

[⬆️ Back to top / Về đầu trang](#-automation)

</div>
