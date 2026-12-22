# 故障排除：在 Ubuntu 22.04 / arm64 设备（Jetson、GTK 4.6）构建 AccordBible

如果您在运行 Ubuntu 22.04（Jammy）的 NVIDIA Jetson 等设备，或任何 GTK 4 版本低于 4.10 的 Linux 系统上尝试构建 AccordBible 桌面应用程序（`github.com/accordbible/desktop`），Go 构建会出现大量 cgo 错误，例如：

```
./linux_cgo.h:179:1: error: unknown type name 'GtkFileDialog'; did you mean 'GtkNativeDialog'?
./linux_cgo.h:180:22: error: unknown type name 'GtkFileDialog'; ...
linux_cgo.go:1808:5: could not determine what C.add_file_filter refers to
linux_cgo.go:681:25: could not determine what C.gdk_monitor_get_scale refers to
linux_cgo.go:1298:5: could not determine what C.gtk_css_provider_load_from_string refers to
linux_cgo.go:1846:4: could not determine what C.show_open_file_dialog refers to
...
```

本文档说明实际出错的原因、如何检查您的环境，以及有效的解决方案。简短版本：

> **改用 Wails 的 purego 后端替代 cgo 构建：**
> `CGO_ENABLED=0 wails3 task linux:build ARCH=<arch> EXTRA_TAGS=purego`
>
> 这正是本机 `~/dev/updateabd.sh` 目前采用的做法（2026-12-22 更新）。

---

## 1. 根本原因

本应用程序依赖 Wails v3（`github.com/wailsapp/wails/v3 v3.1.0`）。其默认 Linux 后端（`pkg/application/linux_cgo.go`，在未加额外标签且启用 cgo 时编译）调用了三个仅存在于较新 GTK 4 版本的 API：

| API | Wails 使用位置 | 加入版本 | Ubuntu 22.04 自带版本 |
|---|---|---|---|
| `GtkFileDialog` + `gtk_file_dialog_*` | 打开／保存／文件夹对话框（`linux_cgo.h`、`linux_cgo.c`、`linux_cgo.go`） | **4.10** | 4.6.9 — **缺失** |
| `gtk_css_provider_load_from_string` | 加载应用程序 CSS | **4.12** | 4.6.9 — **缺失** |
| `gdk_monitor_get_scale`（分数缩放，gdouble） | 检测屏幕 DPI／缩放比例 | **4.14** | 4.6.9 — **缺失** |

Ubuntu 22.04 最高仅提供 **GTK 4.6.9**。当最初的 `GtkFileDialog` 类型引用编译失败时，整个 cgo 前言（preamble）随之失败，接着编译器便会将文件中*每一个* `C.xyz` 符号都报告为“could not determine what … refers to”。这就是错误列表看起来非常庞大的原因：真正缺失的只有上述三个 API，其余都是前言编译失败后的连锁噪声。

请**不要**浪费时间逐一追查“could not determine”行——它们只是症状，并非原因。

本项目自初始提交以来便锁定 Wails v3.1.0，且上游 Wails 尚未在任何版本中修复（已检查至 `v3.2.0-nightly.20261216` 构建版——`linux_cgo.go` 仍无条件使用这些 API，没有 `GTK_CHECK_VERSION` 保护）。

## 2. 诊断您的机器

检查系统实际安装的 GTK 4 版本：

```bash
pkg-config --modversion gtk4            # cgo 构建需要 >= 4.10
pkg-config --modversion webkitgtk-6.0   # 应用程序链接的 GTK4 版 WebKitGTK 运行时
dpkg -l | grep -E "libgtk-4-1|libwebkitgtk-6.0|libwebkit2gtk-4\."
```

Ubuntu 各版本参考表（包含通过 ubuntu-ports 提供的 arm64）：

| Ubuntu | GTK 4 | WebKitGTK 6.0 | cgo 构建？ | purego 构建？ |
|---|---|---|---|---|
| 20.04 (focal) | 无／仅 GTK 3 | 无 | ✗ | 见 §6 |
| 22.04 (jammy) — **Jetson/JetPack 6** | 4.6.9 | 2.50.x（`libwebkitgtk-6.0-dev`） | ✗（缺失三个 API） | ✓ **（本解决方案）** |
| 24.04 (noble) | ≥ 4.14 | ≥ 6.0 | ✓ 标准构建可行 | ✓ |
| Debian 12 (bookworm) | 4.8 | 2.40+ | ✗（仅缺失 `GtkFileDialog`） | ✓ |

即使构建成功，也请确认运行时库已安装——最终二进制文件为动态链接，*运行时*仍需两者：

```bash
ldd ./bin/AccordBible | grep -E "gtk-4|webkit" || true   # 不应出现 "not found"
```

## 3. 为何其他常见替代方案在 22.04 上也行不通

在采用以下方案前，曾评估并排除了这些选项：

* **`gtk3` 构建标签** — Wails 仍附带 GTK 3 后端（`-tags gtk3` → `linux_cgo_gtk3.go`）。它虽然可以避开 GTK 4.10 API，但需要 `webkit2gtk-4.1`（链接 **libsoup 3.0** 的 GTK3 WebKit 版本）。Ubuntu 22.04 仅提供 `webkit2gtk-4.0`（libsoup 2.4），因此会在 cgo 的 pkg-config 阶段以 `No package 'webkit2gtk-4.1' found` 失败。安装 `libwebkit2gtk-4.0-dev` **并无帮助**——soup ABI 不兼容。
* **通过 apt 升级 GTK** — jammy 官方仓库止于 4.6.9，没有官方的 4.10+ backport。从源码编译 GTK 4.14／WebKitGTK 理论上可行，但在 Jetson 上需要数小时，且日后可能被 `apt`／JetPack 更新覆盖。
* **升级操作系统至 24.04** — JetPack 6（kernel 5.15-tegra）锁定于 22.04，在该设备上不切实际。
* **Docker 交叉编译**（Taskfile 中的 `build:docker`） — 容器使用*较新*发行版的 GTK 编译，但生成的二进制文件在运行时仍会动态链接并寻找主机上相同较新版本的 `libgtk-4` / `libwebkitgtk-6.0`，因此在 22.04 上也无法启动。
* **降级 Wails 版本** — 不可行：本项目的 `go.mod` 与代码自初始提交以来即使用 Wails v3.1.0。

## 4. 解决方案：使用 purego 后端构建

Wails v3 提供一个实验性的无 cgo 后端，会在*运行时*（dlopen）动态绑定 GTK 与 WebKitGTK，而非在编译时。它正是为了支持旧版 GTK 4 而设计（Wails 作者用以支持 Debian 12 的 GTK 4.8），并已内置针对上述问题的版本防护：

* 所有 `gtk_file_dialog_*` 符号皆绑定为*可选*；若加载的 GTK 缺乏这些符号，会自动回退到内置的 `GtkFileChooser` 对话框；
* CSS 改用 `gtk_css_provider_load_from_data`（存在于所有 GTK 4.x 版本）替代 `..._load_from_string`；
* 屏幕缩放优先使用 `gdk_monitor_get_scale`，若不存在则回退到整数版的 `gdk_monitor_get_scale_factor`。

### 构建命令

```bash
cd desktop                    # 全新克隆的 github.com/accordbible/desktop
(cd frontend && npm ci)       # 若缺少 node_modules，执行一次即可
CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego
# 输出：./bin/AccordBible
```

说明：

* `EXTRA_TAGS=purego` 会切换后端；Taskfile 本身会针对此标签强制设置 `CGO_ENABLED=0`，但显式指定亦无妨。
* 其他流程皆与标准构建相同（frontend Vite 构建、图标／`.desktop` 生成、`webview asset` 处理）。
* **无需**修改 Wails 源码——purego 可自行处理旧版 GTK。（先前曾研究过 cgo 修补方案，需在 fork 的 Wails 中加入 `GtkFileChooserNative` shim 与编译时的 `GTK_CHECK_VERSION` 保护；改用 purego 后这些都不再需要。）
* 在 22.04 上可保留 `libgtk-4-dev`（无害），但实际上已不需要——编译不会参照任何 C 头文件。

### 本机脚本：`~/dev/updateabd.sh`

`updateabd.sh` 已完整执行整个流程——克隆仓库、安装前端依赖、以上述命令构建 `ARCH=arm64`、将二进制文件压缩至 `build/bin/Linux-arm/AccordBible.zip`、提交并推送——与仓库内的 `build/bin/scripts/build_and_push_linux_arm64.sh` 相同，只是换成 `EXTRA_TAGS=purego` 并移除标准 cgo 构建。执行后会在推送完成时显示 `==> Done!`：

```bash
bash ~/dev/updateabd.sh
```

该脚本开头的注释块亦重复说明了本文档的理由。

## 5. 验证构建确实可用

```
go build 以 -tags production,purego 结束，退出码为 0
ldd：在 ELF 层级仅链接 libc/glib；GTK/WebKit 会在启动时通过 dlopen 加载
```

设备实机冒烟测试（X11 会话，Jetson 上的 GNOME）：

```bash
./bin/AccordBible &
sleep 10
DISPLAY=:1 xwininfo -name AccordBible        # 应输出 'Window id: ...'
DISPLAY=:1 gnome-screenshot -f shot.png      # 目视确认 UI 正确渲染
```

本 Jetson 实测结果（2026-12-22）：窗口正常出现、完整 UI 正确渲染，应用程序顺利下载圣经数据（进度对话框显示 "21 / 203 bibles/..."），进程稳定运行直到手动终止。

## 6. 运行时说明与无害警告

在 Tegra 上启动二进制文件时，终端可能会出现如下信息：

```
Overriding existing handler for signal 10. Set JSC_SIGNAL_FOR_GC if you want ...
NvRmMemInitNvmap failed with No such file or directory
libnvrm_gpu.so: NvRmGpuLibOpen failed, error=196626
libEGL warning: MESA-LOADER: failed to open nvidia-drm: ... nvidia-drm_dri.so
```

这些信息皆属**无害**——分别来自 JavaScriptCore 的 GDB 信号机制、WebKit 在非特权 shell 下的 GPU 探测，以及 Mesa 加载 NVIDIA GL 驱动失败（WebKit 会回退到软件渲染路径）。窗口与网页内容仍可正常运行；除非窗口*无法出现*，否则无需追查。

任何要*运行*已发布 `build/bin/Linux-arm/AccordBible.zip` 的 arm64 Linux 设备，运行时库需求如下（两种后端皆适用，因两者在运行时都会使用 GTK）：

```bash
sudo apt install libgtk-4-1 libwebkitgtk-6.0-4    # Ubuntu 22.04 包名
```

（`-dev` 包仅在构建 cgo 版本时需要，运行 purego 从不需要。）

**purego ≠ 运行时更具可移植性**：二进制文件在运行时仍会 dlopen `libgtk-4.so.0` 与 `libwebkitgtk-6.0.so.0`。purego 带来的优势是*兼容较旧版本*（≥ GTK 4.6），且构建时无需 C 编译器与开发包。在 Debian 12（GTK 4.8）以及 Ubuntu 24.04+／Arch 系列上，此二进制文件亦可直接运行。

## 7. 快速症状 → 修复对照表

| 症状 | 原因 | 修复方式 |
|---|---|---|
| `unknown type name 'GtkFileDialog'` 与连锁的 `could not determine what C.x refers to` | GTK 4 < 4.10 | 使用 `EXTRA_TAGS=purego` 构建（§4） |
| cgo pkg-config 出现 `No package 'webkit2gtk-4.1' found` | 尝试使用 `-tags gtk3`；jammy 缺少 libsoup-3 版 WebKit | 改用 `EXTRA_TAGS=purego`；无需安装 -4.0-dev |
| `pattern all:frontend/dist: no matching files found` | 前端尚未构建 | 运行 `(cd frontend && npm ci && npm run build)` 或先执行 wails task/deps |
| 干净 shell 中出现 `wails3: command not found` | PATH 问题 | `export PATH="$HOME/go/bin:/usr/local/go/bin:$PATH"` |
| 构建成功，但出现 `error while loading shared libraries: libwebkitgtk-6.0.so.0` | 目标设备缺少运行时依赖 | `apt install libgtk-4-1 libwebkitgtk-6.0-4`（§6） |
| 启动后终端出现大量 `NvRm...` / `libEGL` 信息 | Jetson GPU 探测噪声 | 忽略即可（§6） |
| 在较新发行版（24.04）上出现相同错误 | 不应发生；请确认 `pkg-config --modversion gtk4` ≥ 4.10 | 该环境可直接使用标准 cgo 构建，无需 purego |

## 8. 若希望从上游根本修复

较干净的长期方案是在 Wails 本身的 cgo 后端加入 `GTK_CHECK_VERSION` 保护：

1. 在 `linux_cgo.h`：当 `!GTK_CHECK_VERSION(4, 10, 0)` 时，为 `GtkFileDialog` 系列提供 typedef／shim 函数声明（底层改用 `GtkFileChooserNative`）。
2. 在 `linux_cgo.c`：将文件对话框区块（v3.1.0 约第 603–801 行）包入 `#if GTK_CHECK_VERSION(4, 10, 0)`，并在 `#else` 中实现 shim。
3. 将 `gtk_css_provider_load_from_string` → `gtk_css_provider_load_from_data` 与 `gdk_monitor_get_scale` → `gdk_monitor_get_scale_factor` 实现为 static inline 后备方案。
4. 测试期间于应用程序 `go.mod` 使用 `replace` 指令，并提交至 [github.com/wailsapp/wails](https://github.com/wailsapp/wails) 的 v3 issues／PRs。

在该修正正式进入 Wails 版本之前，purego 是这类设备上最实用的解方。
