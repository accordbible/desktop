# Troubleshooting AccordBible builds on Ubuntu 22.04 / arm64 devices (Jetson, GTK 4.6)

If you try to build the AccordBible desktop app (`github.com/accordbible/desktop`) on a
device like an NVIDIA Jetson running Ubuntu 22.04 (Jammy) — or any Linux box whose GTK 4 is
older than 4.10 — the Go build fails with a wall of cgo errors such as:

```
./linux_cgo.h:179:1: error: unknown type name 'GtkFileDialog'; did you mean 'GtkNativeDialog'?
./linux_cgo.h:180:22: error: unknown type name 'GtkFileDialog'; ...
linux_cgo.go:1808:5: could not determine what C.add_file_filter refers to
linux_cgo.go:681:25: could not determine what C.gdk_monitor_get_scale refers to
linux_cgo.go:1298:5: could not determine what C.gtk_css_provider_load_from_string refers to
linux_cgo.go:1846:4: could not determine what C.show_open_file_dialog refers to
...
```

This document explains what actually goes wrong, how to check your own machine, and the
fix that works. The short version:

> **Build with wails' purego backend instead of cgo:**
> `CGO_ENABLED=0 wails3 task linux:build ARCH=<arch> EXTRA_TAGS=purego`
>
> This is what `~/dev/updateabd.sh` on this machine now does (updated 2026-12-22).

---

## 1. Root cause

The app depends on wails v3 (`github.com/wailsapp/wails/v3 v3.1.0`). Its default Linux
backend (`pkg/application/linux_cgo.go`, compiled when you build **without** extra tags and
with cgo enabled) calls three GTK APIs that only exist in newer GTK 4 releases:

| API | Where wails uses it | Added in GTK | Ubuntu 22.04 ships |
|---|---|---|---|
| `GtkFileDialog` + `gtk_file_dialog_*` | file open/save/folder dialogs (`linux_cgo.h`, `linux_cgo.c`, `linux_cgo.go`) | **4.10** | 4.6.9 — **missing** |
| `gtk_css_provider_load_from_string` | loading app CSS | **4.12** | 4.6.9 — **missing** |
| `gdk_monitor_get_scale` (fractional, gdouble) | monitor DPI/scale detection | **4.14** | 4.6.9 — **missing** |

Ubuntu 22.04 tops out at **GTK 4.6.9**. The first `GtkFileDialog` type references fail to
compile, which makes the whole cgo preamble fail — and once the preamble fails, the
compiler reports *every* `C.xyz` symbol in the file as "could not determine what … refers
to". That is why the error list looks huge: only the three APIs above are genuinely
missing; everything else is collateral noise from the dead preamble.

Do **not** waste time chasing the individual "could not determine" lines — they are
symptoms, not causes.

The project pins wails v3.1.0 from its initial commit, and upstream wails has no fix in
any release (checked up to the `v3.2.0-nightly.20261216` build — `linux_cgo.go` still uses
these APIs unconditionally, with no `GTK_CHECK_VERSION` guards).

## 2. Diagnose your own machine

Check what GTK 4 you actually have:

```bash
pkg-config --modversion gtk4            # need >= 4.10 for the cgo build
pkg-config --modversion webkitgtk-6.0   # GTK4-flavoured WebKitGTK runtime the app links
dpkg -l | grep -E "libgtk-4-1|libwebkitgtk-6.0|libwebkit2gtk-4\."
```

Reference table for Ubuntu releases (arm64 included via ubuntu-ports):

| Ubuntu | GTK 4 | WebKitGTK 6.0 | cgo build OK? | purego build OK? |
|---|---|---|---|---|
| 20.04 (focal) | none/3 only | none | ✗ | see §6 |
| 22.04 (jammy) — **Jetson/JetPack 6** | 4.6.9 | 2.50.x (`libwebkitgtk-6.0-dev`) | ✗ (three APIs missing) | ✓ **(this fix)** |
| 24.04 (noble) | ≥ 4.14 | ≥ 6.0 | ✓ stock build works | ✓ |
| Debian 12 (bookworm) | 4.8 | 2.40+ | ✗ (only `GtkFileDialog` missing) | ✓ |

Also confirm you have the runtime libs even if the build succeeds — the finished binary is
dynamically linked and needs both at *runtime*:

```bash
ldd ./bin/AccordBible | grep -E "gtk-4|webkit" || true   # nothing "not found" may remain
```

## 3. Why the obvious alternatives also fail on 22.04

Before landing on the fix below, these were all evaluated and ruled out:

* **The `gtk3` build tag** — wails still ships a GTK 3 backend (`-tags gtk3`
  → `linux_cgo_gtk3.go`). It *would* avoid the GTK 4.10 APIs, but it requires
  `webkit2gtk-4.1` (the GTK3 WebKit flavour that links **libsoup 3.0**). Ubuntu 22.04 only
  ships `webkit2gtk-4.0` (libsoup 2.4), so that path fails with
  `No package 'webkit2gtk-4.1' found` during cgo's pkg-config step. Installing
  `libwebkit2gtk-4.0-dev` does **not** help — it is the wrong soup ABI.
* **Upgrading GTK from apt** — jammy's repositories end at 4.6.9; there is no official
  4.10+ backport. Building GTK 4.14/WebKitGTK from source works in principle but is hours
  of compiling on a Jetson and gets clobbered by later `apt`/JetPack updates.
* **Upgrading OS to 24.04** — JetPack 6 (kernel 5.15-tegra) is pinned to 22.04; this is
  not a practical option on the device itself.
* **Docker cross-compile** (`build:docker` in the Taskfile) — the container compiles
  against a *newer* distro's GTK, but the resulting binary still dynamically links and
  looks for those same newer `libgtk-4` / `libwebkitgtk-6.0` libraries on the *host* at
  runtime, so it won't launch here either.
* **Older wails version** — not an option: the project's `go.mod` and code have used
  wails v3.1.0 since its initial commit.

## 4. The fix: build with the purego backend

Wails v3 has an experimental CGO-free backend that binds GTK and WebKitGTK **at runtime**
(dlopen) instead of compile time. It was written to run on old GTK 4 (the wails authors
target Debian 12's GTK 4.8 with it), and it already contains version guards for everything
that broke above:

* all `gtk_file_dialog_*` symbols are bound as *optional*; when the loaded GTK lacks them
  it falls back to an embedded `GtkFileChooser` dialog;
* CSS is loaded via `gtk_css_provider_load_from_data` (exists in every GTK 4.x) instead of
  `..._load_from_string`;
* monitor scaling uses `gdk_monitor_get_scale` when present, otherwise falls back to
  integer `gdk_monitor_get_scale_factor`.

### Build command

```bash
cd desktop                    # a fresh clone of github.com/accordbible/desktop
(cd frontend && npm ci)       # once, if node_modules is missing
CGO_ENABLED=0 wails3 task linux:build ARCH=arm64 EXTRA_TAGS=purego
# output: ./bin/AccordBible
```

Notes:

* `EXTRA_TAGS=purego` is what switches the backend; the Taskfile itself then forces
  `CGO_ENABLED=0` for that tag, but setting it explicitly does no harm.
* Everything else works exactly as in the normal build (frontend vite build, icon/
  `.desktop` generation, `webview asset` handling).
* There are **no** wails source patches needed — purego handles old GTK on its own. (A
  cgo-patch approach was explored first, requiring `GtkFileChooserNative` shims and
  compile-time `GTK_CHECK_VERSION` guards in a forked wails; purego made all of that
  unnecessary.)
* On 22.04 you can keep `libgtk-4-dev` installed (harmless), but it is not even needed —
  no headers are compiled against.

### On this machine: `~/dev/updateabd.sh`

`updateabd.sh` already performs the full loop — clone repo, install frontend deps, run the
build above for `ARCH=arm64`, zip the binary to `build/bin/Linux-arm/AccordBible.zip`,
commit and push — i.e. the same job as the repo's
`build/bin/scripts/build_and_push_linux_arm64.sh`, with `EXTRA_TAGS=purego` swapped in and
the stock cgo build removed. Run it and it ends with `==> Done!` after the push:

```bash
bash ~/dev/updateabd.sh
```

The comment block at the top of that script repeats the rationale from this document.

## 5. Verify the build actually works

```
go build exit code 0 with -tags production,purego
ldd: links against libc/glib only at the ELF level; GTK/WebKit are dlopened at startup
```

On-device smoke test (X11 session, GNOME on the Jetson):

```bash
./bin/AccordBible &
sleep 10
DISPLAY=:1 xwininfo -name AccordBible        # should print 'Window id: ...'
DISPLAY=:1 gnome-screenshot -f shot.png      # eyeball the UI actually rendered
```

Verified behaviour (2026-12-22) on this Jetson: window appears, full UI renders, app
downloads its Bible data (progress dialog "21 / 203 bibles/...") and the process runs
cleanly until killed.

## 6. Runtime notes and benign warnings

When you launch the binary on a Tegra you will see noise like:

```
Overriding existing handler for signal 10. Set JSC_SIGNAL_FOR_GC if you want ...
NvRmMemInitNvmap failed with No such file or directory
libnvrm_gpu.so: NvRmGpuLibOpen failed, error=196626
libEGL warning: MESA-LOADER: failed to open nvidia-drm: ... nvidia-drm_dri.so
```

All of it is **benign** — JavaScriptCore's GDB signal trick, WebKit GPU probing in a
non-privileged shell, and Mesa failing to load NVIDIA's GL driver (WebKit falls back to
software rendering paths). The window and web content still work; don't chase these
unless the window *fails to appear*.

Runtime library requirements for any arm64 Linux device that will *run* the published
`build/bin/Linux-arm/AccordBible.zip` (they apply to both backends, since both use GTK at
runtime):

```bash
sudo apt install libgtk-4-1 libwebkitgtk-6.0-4    # names on Ubuntu 22.04
```

(The `-dev` packages are only needed to build the cgo variant, never to run purego.)

**Purego ≠ more portable at runtime**: the binary still dlopens `libgtk-4.so.0` and
`libwebkitgtk-6.0.so.0`. What purego buys you is *tolerance of older versions* (≥ GTK 4.6)
and freedom from a C compiler/dev packages at build time. On Debian 12 (GTK 4.8) and the
Ubuntu 24.04+ / Arch family it also runs the built binary unmodified.

## 7. Quick symptom → fix table

| Symptom | Cause | Fix |
|---|---|---|
| `unknown type name 'GtkFileDialog'` + cascading `could not determine what C.x refers to` | GTK 4 < 4.10 | build with `EXTRA_TAGS=purego` (§4) |
| `No package 'webkit2gtk-4.1' found` from cgo pkg-config | tried `-tags gtk3`; jammy lacks the libsoup-3 WebKit | use `EXTRA_TAGS=purego` instead; don't bother installing -4.0-dev |
| `pattern all:frontend/dist: no matching files found` | frontend not built yet | `(cd frontend && npm ci && npm run build)` or just run the wails task/deps first |
| `wails3: command not found` in a clean shell | PATH | `export PATH="$HOME/go/bin:/usr/local/go/bin:$PATH"` |
| Binary built, but `error while loading shared libraries: libwebkitgtk-6.0.so.0` | runtime deps missing on target | `apt install libgtk-4-1 libwebkitgtk-6.0-4` (§6) |
| App starts, `NvRm...` / `libEGL` spam in the terminal | Jetson GPU probing noise | ignore (§6) |
| Same errors on a newer distro (24.04) | shouldn't happen; check `pkg-config --modversion gtk4` ≥ 4.10 | stock cgo build fine there, no purego needed |

## 8. If you'd rather fix it properly upstream

A cleaner long-term fix is a `GTK_CHECK_VERSION`-guarded cgo backend in wails itself:

1. In `linux_cgo.h`: typedef/declare shim functions for the `GtkFileDialog` family when
   `!GTK_CHECK_VERSION(4, 10, 0)` (back-end via `GtkFileChooserNative`).
2. In `linux_cgo.c`: wrap the file-dialog block (lines ~603–801 in v3.1.0) in
   `#if GTK_CHECK_VERSION(4, 10, 0)` and add a `#else` shim implementation.
3. `gtk_css_provider_load_from_string` → `gtk_css_provider_load_from_data` fallback and
   `gdk_monitor_get_scale` → `gdk_monitor_get_scale_factor` fallback as static inlines.
4. Wire it in the app's `go.mod` with a `replace` directive while testing; submit to
   [github.com/wailsapp/wails](https://github.com/wailsapp/wails) v3 issues/PRs.

Until such a change lands in a wails release, purego is the practical answer on this
class of device.
