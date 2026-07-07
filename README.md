# automation

CLI mã nguồn mở để **build và deploy app Flutter** từ terminal.

| Nền tảng | Cách build | Upload store |
|----------|------------|--------------|
| **Android** | Build local trên máy bạn | Google Play (closed testing / production) |
| **iOS** | Build cloud qua [Codemagic](https://codemagic.io) | TestFlight (App Store Connect) |

> **Bảo mật:** Token, keystore, API key chỉ lưu trên máy bạn. Không có server trung gian, không telemetry.

---

## Mục lục

1. [Yêu cầu hệ thống](#yêu-cầu-hệ-thống)
2. [Cài đặt](#cài-đặt)
3. [Cập nhật bản mới](#cập-nhật-bản-mới)
4. [Cấu hình lưu ở đâu](#cấu-hình-lưu-ở-đâu)
5. [Lệnh cơ bản](#lệnh-cơ-bản)
6. [Android — cấu hình & deploy](#android--cấu-hình--deploy)
7. [iOS — cấu hình & deploy TestFlight](#ios--cấu-hình--deploy-testflight)
8. [Git workflow (tùy chọn)](#git-workflow-tùy-chọn)
9. [FVM](#fvm)
10. [Xử lý lỗi thường gặp](#xử-lý-lỗi-thường-gặp)
11. [Dành cho maintainer](#dành-cho-maintainer)

---

## Yêu cầu hệ thống

### Chung (mọi lệnh)

- [Flutter](https://flutter.dev) (hoặc [FVM](https://fvm.app))
- [Git](https://git-scm.com)
- Terminal (Windows PowerShell / macOS / Linux)

### Cài `automation` từ source

- [Go 1.21+](https://go.dev/dl/)

### Android (`build`, `deploy`, `release`)

- JDK 17+ (`keytool` có trong PATH)
- Tài khoản [Google Play Developer](https://play.google.com/console) ($25 một lần)
- Service account JSON (khi upload Play Store)

### iOS (`ios-init`, `ios-deploy`, `ios-release`)

- Tài khoản [Apple Developer](https://developer.apple.com) ($99/năm)
- Tài khoản [Codemagic](https://codemagic.io) (free tier có giới hạn)
- App Store Connect API key (file `.p8`)
- **Không cần Mac** — build chạy trên cloud Codemagic

---

## Cài đặt

### Cách 1: Git clone (khuyên dùng)

```powershell
git clone <repo-url> submit-automation
cd submit-automation
.\scripts\install.ps1
```

macOS / Linux:

```bash
git clone <repo-url> submit-automation
cd submit-automation
go build -o ~/go/bin/automation .
```

### Cách 2: Build thủ công

```powershell
cd submit-automation
go build -o "$env:USERPROFILE\go\bin\automation.exe" .
```

### Kiểm tra

Mở terminal **mới**, vào bất kỳ project Flutter:

```powershell
automation --version
automation doctor
```

Lệnh `automation` dùng được **mọi nơi** — không cần `./` hay đường dẫn đầy đủ (miễn là `%USERPROFILE%\go\bin` có trong PATH).

---

## Cập nhật bản mới

Trong thư mục đã clone:

```powershell
cd path\to\submit-automation
.\scripts\update.ps1
automation --version
```

- `git pull` → build lại → ghi đè binary
- Config cá nhân (`%APPDATA%\automation\config.json`) **không bị mất**

---

## Cấu hình lưu ở đâu

| Dữ liệu | Vị trí |
|---------|--------|
| Token Codemagic, AI key, path service account | `%APPDATA%\automation\config.json` (Windows) |
| | `~/Library/Application Support/automation/config.json` (macOS) |
| | `~/.config/automation/config.json` (Linux) |
| Android keystore | `android/app/upload-keystore.jks` (trong project, gitignored) |
| Android signing config | `android/key.properties` (gitignored) |
| Codemagic CI config | `codemagic.yaml` (commit lên Git) |

### Lưu config qua CLI

```powershell
automation config set codemagic-token YOUR_TOKEN
automation config set play-service-account C:\path\play-sa.json
automation config set ai-api-key sk-...          # tùy chọn, cho --git-ai
automation config set ai-model gpt-4o-mini       # tùy chọn
automation config set ai-base-url https://api.openai.com/v1  # tùy chọn
```

---

## Lệnh cơ bản

### Help & version

```powershell
automation -h              # hoặc: --help, --h
automation build -h          # help từng lệnh
automation --version         # hoặc: -v
```

### Bảng lệnh

| Lệnh | Mô tả |
|------|--------|
| `automation doctor` | Kiểm tra Flutter, JDK, FVM, Xcode (nếu có) |
| `automation init` | Tạo Android signing key + cấu hình Gradle |
| `automation build` | Build Android App Bundle (`.aab`) |
| `automation deploy` | Upload `.aab` lên Google Play |
| `automation release` | Git check → build → deploy (Android, một lượt) |
| `automation ios-init` | Lưu token + chọn Codemagic UI workflow |
| `automation ios-deploy` | Trigger build UI → TestFlight |
| `automation ios-release` | Git check → Codemagic UI → TestFlight |
| `automation config set <key> <value>` | Lưu token / API key local |

### Flags dùng chung

| Flag | Mô tả |
|------|--------|
| `--no-fvm` | Dùng `flutter` global, bỏ qua FVM |
| `--git-auto` | Tự commit + tạo nhánh + push trước khi chạy |
| `--git-ai` | AI sinh commit message & tên nhánh (cần `ai-api-key`) |
| `--branch <tên>` | Nhánh Git để push / Codemagic build |

---

## Android — cấu hình & deploy

### Sơ đồ

```
automation init  →  tạo key + key.properties + patch build.gradle
automation build →  flutter build appbundle --release
automation deploy → upload lên Play Store (track testing)
```

### Bước 1: Signing key (lần đầu)

Trong thư mục project Flutter:

```powershell
automation init
```

Tool sẽ:

1. Tạo `android/app/upload-keystore.jks`
2. Tạo `android/key.properties`
3. Patch `android/app/build.gradle` với cấu hình signing release

Cấu trúc file:

```
android/
  key.properties              ← mật khẩu + đường dẫn keystore
  app/
    upload-keystore.jks       ← file key (KHÔNG commit lên Git)
```

> **Quan trọng:** Backup keystore và mật khẩu. Mất key = không update được app trên Play Store.

Tạo lại key (nếu cần):

```powershell
automation init --force
```

### Bước 2: Build App Bundle

```powershell
automation build
```

Output: `build/app/outputs/bundle/release/app-release.aab`

### Bước 3: Cấu hình Google Play (một lần)

1. [Google Cloud Console](https://console.cloud.google.com) → tạo **Service Account** → tải file JSON
2. [Play Console](https://play.google.com/console) → **Users and permissions** → liên kết API access
3. Cấp quyền **Release to testing tracks** (hoặc Admin lúc setup)
4. Tạo app trên Play Console (nếu chưa có), `applicationId` khớp project Flutter

Lưu path service account:

```powershell
automation config set play-service-account C:\path\play-service-account.json
```

### Bước 4: Upload Play Store

```powershell
automation deploy
# hoặc chỉ định track / service account:
automation deploy --track alpha --service-account C:\path\sa.json
```

| Track | Ý nghĩa |
|-------|---------|
| `internal` | Internal testing |
| `alpha` | Closed testing (mặc định) |
| `beta` | Open / closed beta |
| `production` | Production |

### Một lệnh cho cả flow Android

```powershell
automation release --git-auto
```

### Version app

Tool **không tự bump** version. Bạn tự tăng trong `pubspec.yaml` trước khi deploy:

```yaml
version: 1.0.6+10   # tên version + build number (phải tăng mỗi lần upload)
```

---

## iOS — Codemagic UI workflow (không cần `codemagic.yaml`)

iOS **không build local trên Windows**. Cấu hình trên **Codemagic web** (như bạn từng làm) → `automation` chỉ **trigger build** từ terminal.

### Sơ đồ đơn giản

```
Codemagic UI (workflow + .p8)  →  automation ios-init  →  git push
automation ios-release         →  TestFlight
```

> **Không cần** `codemagic.yaml` trong repo. Nếu file đó đang có và gây lỗi → xóa đi.

### Bước 1: Apple Developer (một lần)

1. [Apple Developer Program](https://developer.apple.com/programs/)
2. [App Store Connect](https://appstoreconnect.apple.com) → tạo **App** (Bundle ID khớp project)
3. Tạo **API key `.p8`** (Users and Access → Integrations → App Store Connect API)

### Bước 2: Connect Git nội bộ → Codemagic

Codemagic **không tự thấy** Git nội bộ — phải connect thủ công **một lần**.

#### Cách A — UI (khuyên dùng, dễ nhất)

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

#### Cách B — API từ terminal

```powershell
# Tạo SSH key pair, add public key (.pub) vào Git nội bộ trước
automation ios-connect ^
  --repo git@git.congty.com:team/hi_car.git ^
  --ssh-key C:\Users\you\.ssh\codemagic_hi_car
```

### Bước 3: Codemagic workflow + Apple `.p8`

1. [codemagic.io](https://codemagic.io) — app đã connect Git (bước 2)
2. **Workflow Editor** (không dùng yaml):
   - Flutter project
   - `flutter pub get` → `pod install` → `flutter build ipa` (hoặc `fvm flutter` nếu dùng FVM)
   - **Code signing** → App Store Connect API → upload `.p8` (Key ID + Issuer ID)
   - **Publishing** → TestFlight
3. **Save** workflow
4. **User settings** → **Codemagic API** → tạo token (cho `automation`)

### Bước 4: `automation ios-init` (một lần / máy)

```powershell
cd D:\freelancer\hi_car
automation ios-init
```

Tool sẽ:
- Lưu Codemagic API token local
- Chọn **app** + **workflow** từ Codemagic UI (lưu vào config, không tạo yaml)

### Bước 5: Xóa `codemagic.yaml` nếu có (khuyên dùng)

```powershell
git rm codemagic.yaml
git commit -m "chore: use Codemagic UI workflow only"
git push
```

### Bước 6: Mỗi lần release TestFlight

```powershell
git push origin 1.0.6

automation ios-release --branch 1.0.6 --wait
```

Hoặc tự commit + push:

```powershell
automation ios-release --git-auto --branch 1.0.6 --wait
```

Theo dõi: https://codemagic.io/builds/

### Lệnh iOS

| Lệnh | Mô tả |
|------|--------|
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

### Nâng cao: vẫn muốn `codemagic.yaml`?

```powershell
automation ios-init --with-yaml
```

Chỉ dùng khi team muốn config-as-code. Mặc định **không** tạo file này.

---

## Git workflow (tùy chọn)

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

---

## FVM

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

---

## Xử lý lỗi thường gặp

### `blocked by git checks` / `iOS deploy needs committed code on Git`

**Nguyên nhân:** Còn file chưa commit hoặc chưa push.

```powershell
git add -A && git commit -m "release" && git push
automation ios-release --branch your-branch --wait
# hoặc:
automation ios-release --git-auto --branch your-branch --wait
```

### `No valid code signing certificates` / `No matching profiles`

Thường do **`codemagic.yaml` trong repo** conflict với workflow UI.

**Sửa nhanh:**

```powershell
git rm codemagic.yaml
git commit -m "chore: remove codemagic.yaml, use UI workflow"
git push
automation ios-init    # chọn lại workflow UI
automation ios-release --branch your-branch --wait
```

Signing + TestFlight cấu hình trong **Codemagic Workflow Editor** + file `.p8`.

### `App Store Connect integration ... does not exist`

**Nguyên nhân:** Tên integration trong `codemagic.yaml` không khớp Codemagic UI.

**Sửa:** Đổi `app_store_connect:` trong `codemagic.yaml` → tên bạn đặt khi add key (vd `"Hi Car"`) → commit → push → build lại.

### `no Codemagic apps found`

**Nguyên nhân:** Chưa connect repo trên codemagic.io.

**Sửa:** Codemagic → Applications → add application → connect Git repo.

### `no signing key — run: automation init`

```powershell
automation init
```

### `AAB not found — run: automation build`

```powershell
automation build
automation deploy
```

### `pubspec version unchanged` (cảnh báo)

Tăng build number trong `pubspec.yaml` (tool không tự bump):

```yaml
version: 1.0.6+11
```

### Build iOS fail — signing / certificate

1. Kiểm tra `.p8` + Key ID + Issuer ID trên Codemagic
2. Kiểm tra tên integration trong `codemagic.yaml`
3. Bundle ID trên App Store Connect khớp project Flutter
4. Xem log chi tiết trên https://codemagic.io/builds/

---

## Quy trình release nhanh (cheat sheet)

### Android

```powershell
cd your-flutter-project
# Tăng version trong pubspec.yaml trước
automation release --git-auto --track alpha
```

### iOS

```powershell
git rm codemagic.yaml   # nếu đang có
git push
automation ios-init
automation ios-release --git-auto --branch 1.0.6 --wait
```

---

## Dành cho maintainer

### Phát hành version mới

1. Sửa `cmd/version.go` (vd `0.1.0` → `0.1.1`)
2. Commit + push
3. Tuỳ chọn: `git tag v0.1.1 && git push origin v0.1.1`
4. Báo user: `.\scripts\update.ps1` trong folder clone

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

---

## License

MIT
