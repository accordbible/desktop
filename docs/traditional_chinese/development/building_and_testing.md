# 建置、測試與簽署

## 前置需求

- **Go 1.23+**（模組目標為 Go 1.26）
- **Node.js 20+**
- **Wails CLI v3**：
  ```bash
  go install github.com/wailsapp/wails/v3/cmd/wails3@latest
  ```
- **僅限 Linux**：`libgtk-4-dev` 與 `libwebkitgtk-6.0-dev`（在 Ubuntu 22.04 / arm64 / GTK < 4.10 上，請參閱 [疑難排解：Ubuntu 22.04 / arm64（GTK 4.6）](troubleshooting_arm64_gtk46.md) 以使用 `EXTRA_TAGS=purego` 建置）

---

## 開發與正式建置指令

```bash
# 開發模式（含熱重載）
wails3 dev

# macOS（Universal 通用二進位檔，支援 Apple Silicon + Intel -> bin/AccordBible.app）
wails3 task darwin:package:universal

# macOS（目前架構 -> bin/AccordBible.app）
wails3 task darwin:package

# Windows（amd64 + NSIS 安裝程式）
wails3 task windows:package ARCH=amd64

# Windows（arm64）
wails3 task windows:build ARCH=arm64

# Linux（amd64）
wails3 task linux:build ARCH=amd64

# Linux（arm64）
wails3 task linux:build ARCH=arm64

# Linux（arm64，適用於 Ubuntu 22.04 / Jetson / GTK < 4.10，使用 purego）
CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego
```

---

## 執行測試

執行 Go 單元／整合測試，並驗證 TypeScript + Vite 前端建置：

```bash
go test ./internal/parser/ ./internal/db/ . -count=1
cd frontend && npm run build
```

亦可執行全部 Go 套件測試：
```bash
go test ./... -count=1
```

---

## macOS 程式碼簽署與公證

預設情況下，`wails3 task` 僅會對 `AccordBible.app` 進行臨時（ad-hoc）簽署，導致使用者從網路下載後會被 macOS Gatekeeper 阻擋。若要公開發佈：

### 前置需求
1. **Apple Developer Program** 會員資格（每年 \$99）。
2. 鑰匙圈中已安裝 **Developer ID Application** 憑證（`security find-identity -v -p codesigning`）。
3. 於 `account.apple.com` 產生的**應用程式專用密碼（App-Specific Password）**。

### 步驟
1. 建置 Universal 應用程式：
   ```bash
   wails3 task darwin:package:universal
   ```
2. 使用 Hardened Runtime 與時間戳記進行簽署：
   ```bash
   codesign --deep --force --verify --verbose \
     --timestamp \
     --options runtime \
     --sign "Developer ID Application: Your Name (TEAMID)" \
     bin/AccordBible.app
   ```
3. 使用 `ditto` 打包為暫存 zip 供公證使用：
   ```bash
   ditto -c -k --keepParent bin/AccordBible.app /tmp/AccordBible-notarize.zip
   ```
4. 一次性將公證憑證儲存至鑰匙圈：
   ```bash
   xcrun notarytool store-credentials "AC_PASSWORD" \
     --apple-id "your@email.com" \
     --team-id "TEAMID" \
     --password "xxxx-xxxx-xxxx-xxxx"
   ```
5. 提交公證、等待完成並釘選票證（staple）：
   ```bash
   xcrun notarytool submit /tmp/AccordBible-notarize.zip --keychain-profile "AC_PASSWORD" --wait
   xcrun stapler staple bin/AccordBible.app
   ```
