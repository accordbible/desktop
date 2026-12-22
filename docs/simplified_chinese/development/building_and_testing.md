# 构建、测试与签名

## 前置条件

- **Go 1.23+**（模块目标为 Go 1.26）
- **Node.js 20+**
- **Wails CLI v3**：
  ```bash
  go install github.com/wailsapp/wails/v3/cmd/wails3@latest
  ```
- **仅限 Linux**：`libgtk-4-dev` 与 `libwebkitgtk-6.0-dev`（在 Ubuntu 22.04 / arm64 / GTK < 4.10 上，请参阅 [故障排除：Ubuntu 22.04 / arm64（GTK 4.6）](troubleshooting_arm64_gtk46.md) 以使用 `EXTRA_TAGS=purego` 构建）

---

## 开发与正式构建命令

```bash
# 开发模式（含热重载）
wails3 dev

# macOS（Universal 通用二进制，支持 Apple Silicon + Intel -> bin/AccordBible.app）
wails3 task darwin:package:universal

# macOS（当前架构 -> bin/AccordBible.app）
wails3 task darwin:package

# Windows（amd64 + NSIS 安装包）
wails3 task windows:package ARCH=amd64

# Windows（arm64）
wails3 task windows:build ARCH=arm64

# Linux（amd64）
wails3 task linux:build ARCH=amd64

# Linux（arm64）
wails3 task linux:build ARCH=arm64

# Linux（arm64，适用于 Ubuntu 22.04 / Jetson / GTK < 4.10，使用 purego）
CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego
```

---

## 运行测试

运行 Go 单元／集成测试，并验证 TypeScript + Vite 前端构建：

```bash
go test ./internal/parser/ ./internal/db/ . -count=1
cd frontend && npm run build
```

也可运行全部 Go 包测试：
```bash
go test ./... -count=1
```

---

## macOS 代码签名与公证

默认情况下，`wails3 task` 仅会对 `AccordBible.app` 进行临时（ad-hoc）签名，导致用户从网络下载后会被 macOS Gatekeeper 拦截。若要公开发布：

### 前置条件
1. **Apple Developer Program** 会员资格（每年 \$99）。
2. 钥匙串中已安装 **Developer ID Application** 证书（`security find-identity -v -p codesigning`）。
3. 于 `account.apple.com` 生成的**App 专用密码（App-Specific Password）**。

### 步骤
1. 构建 Universal 应用程序：
   ```bash
   wails3 task darwin:package:universal
   ```
2. 使用 Hardened Runtime 与时间戳进行签名：
   ```bash
   codesign --deep --force --verify --verbose \
     --timestamp \
     --options runtime \
     --sign "Developer ID Application: Your Name (TEAMID)" \
     bin/AccordBible.app
   ```
3. 使用 `ditto` 打包为临时 zip 供公证使用：
   ```bash
   ditto -c -k --keepParent bin/AccordBible.app /tmp/AccordBible-notarize.zip
   ```
4. 一次性将公证凭据保存至钥匙串：
   ```bash
   xcrun notarytool store-credentials "AC_PASSWORD" \
     --apple-id "your@email.com" \
     --team-id "TEAMID" \
     --password "xxxx-xxxx-xxxx-xxxx"
   ```
5. 提交公证、等待完成并装订票据（staple）：
   ```bash
   xcrun notarytool submit /tmp/AccordBible-notarize.zip --keychain-profile "AC_PASSWORD" --wait
   xcrun stapler staple bin/AccordBible.app
   ```
