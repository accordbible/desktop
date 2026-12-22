# 疑難排解：在 Ubuntu 22.04 / arm64 裝置（Jetson、GTK 4.6）建置 AccordBible

若您在執行 Ubuntu 22.04（Jammy）的 NVIDIA Jetson 等裝置，或任何 GTK 4 版本低於 4.10 的 Linux 系統上嘗試建置 AccordBible 桌面應用程式（`github.com/accordbible/desktop`），Go 建置會出現大量 cgo 錯誤，例如：

```
./linux_cgo.h:179:1: error: unknown type name 'GtkFileDialog'; did you mean 'GtkNativeDialog'?
./linux_cgo.h:180:22: error: unknown type name 'GtkFileDialog'; ...
linux_cgo.go:1808:5: could not determine what C.add_file_filter refers to
linux_cgo.go:681:25: could not determine what C.gdk_monitor_get_scale refers to
linux_cgo.go:1298:5: could not determine what C.gtk_css_provider_load_from_string refers to
linux_cgo.go:1846:4: could not determine what C.show_open_file_dialog refers to
...
```

本文件說明實際發生問題的原因、如何檢查您的環境，以及有效的解決方案。簡短版本：

> **改用 Wails 的 purego 後端取代 cgo 建置：**
> `CGO_ENABLED=0 wails3 task linux:build ARCH=<arch> EXTRA_TAGS=purego`
>
> 這正是本機 `~/dev/updateabd.sh` 目前採取的做法（2026-12-22 更新）。

---

## 1. 根本原因

本應用程式依賴 Wails v3（`github.com/wailsapp/wails/v3 v3.1.0`）。其預設 Linux 後端（`pkg/application/linux_cgo.go`，在未加額外標籤且啟用 cgo 時編譯）呼叫了三個僅存在於較新 GTK 4 版本的 API：

| API | Wails 使用位置 | 加入版本 | Ubuntu 22.04 內建版本 |
|---|---|---|---|
| `GtkFileDialog` + `gtk_file_dialog_*` | 開啟／儲存／資料夾對話框（`linux_cgo.h`、`linux_cgo.c`、`linux_cgo.go`） | **4.10** | 4.6.9 — **缺少** |
| `gtk_css_provider_load_from_string` | 載入應用程式 CSS | **4.12** | 4.6.9 — **缺少** |
| `gdk_monitor_get_scale`（分數縮放，gdouble） | 偵測螢幕 DPI／縮放比例 | **4.14** | 4.6.9 — **缺少** |

Ubuntu 22.04 最高僅提供 **GTK 4.6.9**。當最初的 `GtkFileDialog` 型別參考編譯失敗時，整個 cgo 前言（preamble）隨之失敗，接著編譯器便會將檔案中*每一個* `C.xyz` 符號都回報為「could not determine what … refers to」。這就是錯誤訊息看起來非常龐大的原因：真正缺少的只有上述三個 API，其餘皆為前言編譯失敗後的連鎖雜訊。

請**不要**浪費時間逐一追查「could not determine」行——它們只是症狀，並非原因。

本專案自初始提交以來便鎖定 Wails v3.1.0，且上游 Wails 尚未在任何版本中修復（已檢查至 `v3.2.0-nightly.20261216` 建置版——`linux_cgo.go` 仍無條件使用這些 API，沒有 `GTK_CHECK_VERSION` 保護）。

## 2. 診斷您的機器

檢查系統實際安裝的 GTK 4 版本：

```bash
pkg-config --modversion gtk4            # cgo 建置需要 >= 4.10
pkg-config --modversion webkitgtk-6.0   # 應用程式連結的 GTK4 版 WebKitGTK 執行時期
dpkg -l | grep -E "libgtk-4-1|libwebkitgtk-6.0|libwebkit2gtk-4\."
```

Ubuntu 各版本參考表（包含透過 ubuntu-ports 提供的 arm64）：

| Ubuntu | GTK 4 | WebKitGTK 6.0 | cgo 建置？ | purego 建置？ |
|---|---|---|---|---|
| 20.04 (focal) | 無／僅 GTK 3 | 無 | ✗ | 見 §6 |
| 22.04 (jammy) — **Jetson/JetPack 6** | 4.6.9 | 2.50.x（`libwebkitgtk-6.0-dev`） | ✗（缺少三個 API） | ✓ **（本解決方案）** |
| 24.04 (noble) | ≥ 4.14 | ≥ 6.0 | ✓ 標準建置可行 | ✓ |
| Debian 12 (bookworm) | 4.8 | 2.40+ | ✗（僅缺少 `GtkFileDialog`） | ✓ |

即使建置成功，也請確認執行時期程式庫已安裝——最終二進位檔為動態連結，*執行時*仍需兩者：

```bash
ldd ./bin/AccordBible | grep -E "gtk-4|webkit" || true   # 不應出現 "not found"
```

## 3. 為何其他常見替代方案在 22.04 上也行不通

在採用以下方案前，曾評估並排除了這些選項：

* **`gtk3` 建置標籤** — Wails 仍附帶 GTK 3 後端（`-tags gtk3` → `linux_cgo_gtk3.go`）。它雖然可以避開 GTK 4.10 API，但需要 `webkit2gtk-4.1`（連結 **libsoup 3.0** 的 GTK3 WebKit 版本）。Ubuntu 22.04 僅提供 `webkit2gtk-4.0`（libsoup 2.4），因此會在 cgo 的 pkg-config 階段以 `No package 'webkit2gtk-4.1' found` 失敗。安裝 `libwebkit2gtk-4.0-dev` **並無幫助**——soup ABI 不相容。
* **透過 apt 升級 GTK** — jammy 官方套件庫止於 4.6.9，沒有官方的 4.10+ backport。從原始碼編譯 GTK 4.14／WebKitGTK 理論上可行，但在 Jetson 上需要數小時，且日後可能被 `apt`／JetPack 更新覆寫。
* **升級作業系統至 24.04** — JetPack 6（kernel 5.15-tegra）鎖定於 22.04，在該裝置上不切實際。
* **Docker 交叉編譯**（Taskfile 中的 `build:docker`） — 容器使用*較新*發行版的 GTK 編譯，但產生的二進位檔在執行時仍會動態連結並尋找主機上相同較新版本的 `libgtk-4` / `libwebkitgtk-6.0`，因此在 22.04 上也無法啟動。
* **降級 Wails 版本** — 不可行：本專案的 `go.mod` 與程式碼自初始提交以來即使用 Wails v3.1.0。

## 4. 解決方案：使用 purego 後端建置

Wails v3 提供一個實驗性的無 cgo 後端，會在*執行時期*（dlopen）動態綁定 GTK 與 WebKitGTK，而非在編譯時期。它正是為了支援舊版 GTK 4 而設計（Wails 作者用以支援 Debian 12 的 GTK 4.8），並已內建針對上述問題的版本防護：

* 所有 `gtk_file_dialog_*` 符號皆綁定為*選用*；若載入的 GTK 缺乏這些符號，會自動退回內建的 `GtkFileChooser` 對話框；
* CSS 改用 `gtk_css_provider_load_from_data`（存在於所有 GTK 4.x 版本）取代 `..._load_from_string`；
* 螢幕縮放優先使用 `gdk_monitor_get_scale`，若不存在則退回整數版的 `gdk_monitor_get_scale_factor`。

### 建置指令

```bash
cd desktop                    # 全新複製的 github.com/accordbible/desktop
(cd frontend && npm ci)       # 若缺少 node_modules，執行一次即可
CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego
# 輸出：./bin/AccordBible
```

說明：

* `EXTRA_TAGS=purego` 會切換後端；Taskfile 本身會針對此標籤強制設定 `CGO_ENABLED=0`，但顯式指定亦無妨。
* 其他流程皆與標準建置相同（frontend Vite 建置、圖示／`.desktop` 產生、`webview asset` 處理）。
* **無須**修改 Wails 原始碼——purego 可自行處理舊版 GTK。（先曾研究過 cgo 修補方案，需在 fork 的 Wails 中加入 `GtkFileChooserNative` shim 與編譯時期的 `GTK_CHECK_VERSION` 保護；改用 purego 後這些都不再需要。）
* 在 22.04 上可保留 `libgtk-4-dev`（無害），但實際上已不需要——編譯不會參照任何 C 標頭檔。

### 本機腳本：`~/dev/updateabd.sh`

`updateabd.sh` 已完整執行整個流程——複製儲存庫、安裝前端相依套件、以上述指令建置 `ARCH=arm64`、將二進位檔壓縮至 `build/bin/Linux-arm/AccordBible.zip`、提交並推送——與儲存庫內的 `build/bin/scripts/build_and_push_linux_arm64.sh` 相同，只是換成 `EXTRA_TAGS=purego` 並移除標準 cgo 建置。執行後會在推送完成時顯示 `==> Done!`：

```bash
bash ~/dev/updateabd.sh
```

該腳本開頭的註解區塊亦重複說明了本文件的理由。

## 5. 驗證建置確實可用

```
go build 以 -tags production,purego 結束，結束碼為 0
ldd：在 ELF 層級僅連結 libc/glib；GTK/WebKit 會在啟動時透過 dlopen 載入
```

裝置實機冒煙測試（X11 工作階段，Jetson 上的 GNOME）：

```bash
./bin/AccordBible &
sleep 10
DISPLAY=:1 xwininfo -name AccordBible        # 應輸出 'Window id: ...'
DISPLAY=:1 gnome-screenshot -f shot.png      # 目視確認 UI 正確渲染
```

本 Jetson 實測結果（2026-12-22）：視窗正常出現、完整 UI 正確渲染，應用程式順利下載聖經資料（進度對話框顯示 "21 / 203 bibles/..."），程序穩定執行直到手動終止。

## 6. 執行時期說明與無害警告

在 Tegra 上啟動二進位檔時，終端機可能會出現如下訊息：

```
Overriding existing handler for signal 10. Set JSC_SIGNAL_FOR_GC if you want ...
NvRmMemInitNvmap failed with No such file or directory
libnvrm_gpu.so: NvRmGpuLibOpen failed, error=196626
libEGL warning: MESA-LOADER: failed to open nvidia-drm: ... nvidia-drm_dri.so
```

這些訊息皆屬**無害**——分別來自 JavaScriptCore 的 GDB 訊號機制、WebKit 在非特權 shell 下的 GPU 探測，以及 Mesa 載入 NVIDIA GL 驅動失敗（WebKit 會退回軟體渲染路徑）。視窗與網頁內容仍可正常運作；除非視窗*無法出現*，否則無須追查。

任何要*執行*已發佈 `build/bin/Linux-arm/AccordBible.zip` 的 arm64 Linux 裝置，執行時期程式庫需求如下（兩種後端皆適用，因兩者在執行時都會使用 GTK）：

```bash
sudo apt install libgtk-4-1 libwebkitgtk-6.0-4    # Ubuntu 22.04 套件名稱
```

（`-dev` 套件僅在建置 cgo 版本時需要，執行 purego 從不需要。）

**purego ≠ 執行時期更具可攜性**：二進位檔在執行時仍會 dlopen `libgtk-4.so.0` 與 `libwebkitgtk-6.0.so.0`。purego 帶來的優勢是*相容較舊版本*（≥ GTK 4.6），且建置時無須 C 編譯器與開發套件。在 Debian 12（GTK 4.8）以及 Ubuntu 24.04+／Arch 系列上，此二進位檔亦可直接執行。

## 7. 快速症狀 → 修復對照表

| 症狀 | 原因 | 修復方式 |
|---|---|---|
| `unknown type name 'GtkFileDialog'` 與連鎖的 `could not determine what C.x refers to` | GTK 4 < 4.10 | 使用 `EXTRA_TAGS=purego` 建置（§4） |
| cgo pkg-config 出現 `No package 'webkit2gtk-4.1' found` | 嘗試使用 `-tags gtk3`；jammy 缺少 libsoup-3 版 WebKit | 改用 `EXTRA_TAGS=purego`；無須安裝 -4.0-dev |
| `pattern all:frontend/dist: no matching files found` | 前端尚未建置 | 執行 `(cd frontend && npm ci && npm run build)` 或先執行 wails task/deps |
| 乾淨 shell 中出現 `wails3: command not found` | PATH 問題 | `export PATH="$HOME/go/bin:/usr/local/go/bin:$PATH"` |
| 建置成功，但出現 `error while loading shared libraries: libwebkitgtk-6.0.so.0` | 目標裝置缺少執行時期相依套件 | `apt install libgtk-4-1 libwebkitgtk-6.0-4`（§6） |
| 啟動後終端機出現大量 `NvRm...` / `libEGL` 訊息 | Jetson GPU 探測雜訊 | 忽略即可（§6） |
| 在較新發行版（24.04）上出現相同錯誤 | 不應發生；請確認 `pkg-config --modversion gtk4` ≥ 4.10 | 該環境可直接使用標準 cgo 建置，無須 purego |

## 8. 若希望從上游根本修復

較乾淨的長期方案是在 Wails 本身的 cgo 後端加入 `GTK_CHECK_VERSION` 保護：

1. 在 `linux_cgo.h`：當 `!GTK_CHECK_VERSION(4, 10, 0)` 時，為 `GtkFileDialog` 系列提供 typedef／shim 函式宣告（底層改用 `GtkFileChooserNative`）。
2. 在 `linux_cgo.c`：將檔案對話框區塊（v3.1.0 約第 603–801 行）包入 `#if GTK_CHECK_VERSION(4, 10, 0)`，並在 `#else` 中實作 shim。
3. 將 `gtk_css_provider_load_from_string` → `gtk_css_provider_load_from_data` 與 `gdk_monitor_get_scale` → `gdk_monitor_get_scale_factor` 實作為 static inline 後備方案。
4. 測試期間於應用程式 `go.mod` 使用 `replace` 指示，並提交至 [github.com/wailsapp/wails](https://github.com/wailsapp/wails) 的 v3 issues／PRs。

在該修正正式進入 Wails 版本之前，purego 是這類裝置上最實用的解方。
