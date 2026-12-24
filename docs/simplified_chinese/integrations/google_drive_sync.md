# Google Drive 笔记同步 — 设置与故障排除

**同心圣经（AccordBible）** 使用**您自己的 Google Cloud OAuth 2.0 凭据**来同步个人 Markdown 笔记（`~/accordbible/agentic-workspace/notes/`）。笔记会私密存储在您 Google Drive 的**应用数据文件夹**（`drive.appdata`）中——同心圣经 只会访问自己创建的文件，绝不会读取您的其他 Drive 文件。

本指南涵盖：
1. [快速参考：Google Cloud 页面与本地文件](#快速参考google-cloud-页面与本地文件)
2. [全新设置步骤（逐步教程）](#全新设置步骤逐步教程)
3. [故障排除：登录网址被拦截与既有密钥问题](#故障排除登录网址被拦截与既有密钥问题)
4. [更换、轮换或重置既有密钥](#更换轮换或重置既有密钥)
5. [同步范围与冲突处理](#同步范围与冲突处理)

---

## 快速参考：Google Cloud 页面与本地文件

### Google Cloud Console 直达链接

在每个页面中，请确认顶部项目下拉菜单已选中**同一个 Google Cloud 项目**：

| 用途 | 直达网址 | 菜单路径（新版／旧版） |
| :--- | :--- | :--- |
| **启用 Google Drive API** | https://console.cloud.google.com/apis/library/drive.googleapis.com | **API 和服务 → 库** |
| **Google Auth Platform 总览** | https://console.cloud.google.com/auth/overview | **Google Auth Platform → 总览** *（旧版：OAuth 同意屏幕）* |
| **品牌设置（应用名称与邮箱）** | https://console.cloud.google.com/auth/branding | **Google Auth Platform → 品牌（Branding）** |
| **目标受众（测试中／测试用户）** | https://console.cloud.google.com/auth/audience | **Google Auth Platform → 目标受众（Audience）** |
| **数据访问（OAuth 权限范围）** | https://console.cloud.google.com/auth/scopes | **Google Auth Platform → 数据访问（Data Access）** |
| **OAuth 客户端（ID 与密钥）** | https://console.cloud.google.com/auth/clients | **Google Auth Platform → 客户端（Clients）** *（旧版：API 和服务 → 凭据）* |
| **管理已授权的应用** | https://myaccount.google.com/permissions | **Google 账号 → 安全性 → 第三方应用与服务** |

### 同心圣经 使用的确切技术数值

| 设置／文件 | 确切数值／路径 | 说明 |
| :--- | :--- | :--- |
| **OAuth 权限范围（Scope）** | `https://www.googleapis.com/auth/drive.appdata` | 仅访问隐藏的应用专用 Drive 文件夹 |
| **默认重定向 URI** | `http://127.0.0.1:33355/auth` | 浏览器登录回调地址（必须是 `127.0.0.1`，非 `localhost`，无结尾斜杠） |
| **主要凭据配置文件** | `~/accordbible/accordbible.json` | 字段：`google_client_id`、`google_client_secret`、选填 `google_redirect_uri` |
| **旧版备用配置文件** | `~/biblemate/biblemateweb.config` | 仅在桌面版凭据为空时使用（`config.google_client_id="..."`） |
| **已保存的 OAuth 令牌** | `~/accordbible/agentic-workspace/notes/.drive-token.json` | 存储访问／刷新令牌（删除即可强制重新登录） |
| **同步状态文件** | `~/accordbible/agentic-workspace/notes/.drive-sync.json` | 记录内容哈希值与 `last_sync` 时间戳 |
| **冲突副本文件夹** | `~/accordbible/agentic-workspace/notes/conflicts/` | 仅存本地；若双边均修改，会保留另一份版本避免丢失 |

---

## 全新设置步骤（逐步教程）

### 步骤 1：创建 Google Cloud 项目
1. 打开 [Google Cloud Console](https://console.cloud.google.com/) 并登录。
2. 点击顶部的**项目选择器** → **新建项目（New Project）**。
3. 输入名称（例如 `AccordBible Notes`）并点击**创建（Create）**。
4. 确认顶部已**选中**这个新项目后再继续。

### 步骤 2：启用 Google Drive API
1. 打开 [Google Drive API 库页面](https://console.cloud.google.com/apis/library/drive.googleapis.com)。
2. 确认顶部已选中您的项目。
3. 点击**启用（Enable）**。（若显示**管理（Manage）**，表示已启用。）

### 步骤 3：配置 Google Auth Platform（OAuth 同意屏幕）
1. 打开 [Google Auth Platform → 总览](https://console.cloud.google.com/auth/overview)，若出现按钮请点击**开始（Get Started）**。
2. **品牌（Branding）**（[直达链接](https://console.cloud.google.com/auth/branding)）：
   - **应用名称**：例如 `AccordBible Notes`
   - **用户支持电子邮件**：您的 Google 邮箱
   - **开发者联系信息**：您的 Google 邮箱
   - 点击**保存（Save）**。
3. **目标受众（Audience）**（[直达链接](https://console.cloud.google.com/auth/audience)）：
   - 选择**外部（External）**（适用于所有个人 `@gmail.com` 账号）。
   - **发布状态**可先保持在**测试中（Testing）**以便快速配置，**或者**点击**发布应用（Publish app）**切换至**正式版（In production）**，这样令牌就**不会**每 7 天过期一次。
   - **若保持在“测试中”状态（关键步骤）**：滚动到**测试用户（Test users）**，点击 **+ 添加用户（Add users）**，加入您要用来登录的确切 Google 邮箱并点击**保存**。
4. **数据访问（Data Access）**（[直达链接](https://console.cloud.google.com/auth/scopes)）：
   - 点击**添加或移除范围（Add or remove scopes）**。
   - 添加：
     ```
     https://www.googleapis.com/auth/drive.appdata
     ```
   - 点击**更新（Update）** → **保存（Save）**。

### 步骤 4：创建 OAuth 客户端 ID 与客户端密钥
1. 打开 [Google Auth Platform → 客户端](https://console.cloud.google.com/auth/clients)（旧版路径：**API 和服务 → 凭据**）。
2. 点击 **+ 创建客户端（Create client）**（旧版：**+ 创建凭据 → OAuth 客户端 ID**）。
3. **应用类型**：
   - **推荐：`桌面应用（Desktop app）`** — Google 会自动允许所有本地回环（loopback）重定向 URI（`http://127.0.0.1:<port>/...`），无需手动配置重定向地址。
   - **替代：`Web 应用（Web application）`**（例如与 AccordBible Web 共用同一个客户端）— 在**已获授权的重定向 URI** 下点击 **+ 添加 URI**，并输入这个**完全一致**的网址：
     ```
     http://127.0.0.1:33355/auth
     ```
     **不可**使用 `https://`；除非您同时配置匹配的 `google_redirect_uri`，否则**不可**使用 `localhost`；也**不可**添加结尾斜杠 `/`。
4. 输入名称（例如 `AccordBible Desktop`）并点击**创建（Create）**。
5. 复制**客户端 ID（Client ID）**（结尾为 `.apps.googleusercontent.com`）与**客户端密钥（Client secret）**。

> **提示：** 较新的 Google Cloud 项目在创建（或添加密钥）当下可能只显示一次客户端密钥，请妥善保存或立即粘贴到 同心圣经 设置中。

### 步骤 5：在 同心圣经 填入凭据并登录
1. 打开 同心圣经 的**设置** → **云端笔记同步**。
2. 粘贴：
   - **Google 客户端 ID**
   - **Google 客户端密钥**
   *（保存时会自动去除前后空白。）*
3. 点击**保存**。*（也可直接编辑 `~/accordbible/accordbible.json` 中的 `google_client_id` 与 `google_client_secret`。）*
4. 打开**笔记**、**笔记本**或代理面板中的**已保存研究**，点击 **Google Drive** 云端按钮。
5. 在浏览器登录窗口中：
   - 选择您在**测试用户**中添加的 Google 账号（若处于测试模式）。
   - 若出现 **“Google 尚未验证此应用”**（个人自建项目属正常现象），请点击**高级（Advanced）** → **转至 AccordBible Notes（不安全）**。
   - 勾选允许访问应用专用 Drive 数据并点击**继续**。
6. 看到 `AccordBible is signed in. You can close this window.` 即完成。

---

## 故障排除：登录网址被拦截与既有密钥问题

对照您的错误信息，直接前往对应的 Google 页面修复：

| 错误／症状 | 最可能原因 | 前往页面 |
| :--- | :--- | :--- |
| **`Error 403: access_denied`** — *“访问被阻止：[应用] 尚未完成 Google 验证流程”* | 应用处于**测试中**状态，且您的邮箱不在**测试用户**列表中 | [目标受众](https://console.cloud.google.com/auth/audience) → **测试用户** → **+ 添加用户** |
| **`Error 400: redirect_uri_mismatch`** — *“访问被阻止：此应用的请求无效”* | 既有的**Web 应用**客户端未列出完全一致的 `http://127.0.0.1:33355/auth` | [客户端](https://console.cloud.google.com/auth/clients) → 编辑客户端 → **已获授权的重定向 URI** |
| **“此应用已被阻止”**（没有“高级”按钮） | 缺少权限范围、Workspace 组织策略阻止未验证应用，或账号不符 | [数据访问](https://console.cloud.google.com/auth/scopes) ／ 改用个人 `@gmail.com` ／ 联系管理员 |
| **`Error 401: invalid_client`** 或 `unauthorized_client` | 客户端 ID 或密钥错误、已删除或彼此不配对 | [客户端](https://console.cloud.google.com/auth/clients) → 核对或重新生成密钥 |
| **`Error 400: invalid_grant`** 或 **7 天后自动停止同步** | 测试模式的刷新令牌会在 7 天后过期，或授权已被撤销 | 删除 `~/accordbible/agentic-workspace/notes/.drive-token.json` 后重新登录；或将应用发布为**正式版** |
| **`403 accessNotConfigured`** — *“Google Drive API has not been used in project...”* | 此客户端 ID 所属项目尚未启用 Google Drive API | [Drive API 库](https://console.cloud.google.com/apis/library/drive.googleapis.com) → **启用** |
| **`Stop biblemateweb, or anything else using port 33355`** | 其他程序占用了 `127.0.0.1:33355` | 停止该程序，或配置其他 `google_redirect_uri` |
| **修改后似乎仍在使用旧密钥** | 旧令牌缓存未清，或受到 `~/biblemate/biblemateweb.config` 备用路径影响 | 请见 [§8 检查当前生效的凭据](#8-检查当前生效的凭据) |

---

### 1. 修复 `Error 403: access_denied`（“尚未完成 Google 验证流程”）

这是既有密钥登录网址被拦截的**最常见原因**。

1. 打开 [Google Auth Platform → 目标受众](https://console.cloud.google.com/auth/audience)。
2. 确认顶部下拉菜单已选中正确项目。
3. 检查**发布状态**：
   - **若为 `测试中（Testing）`**：滚动至**测试用户** → **+ 添加用户** → 填入您要登录的确切 Google 邮箱 → **保存**。*（等待约 1 分钟后重试。若登录时选了不在列表中的另一个 Google 账号，仍会被阻止。）*
   - **若想避免每 7 天过期（`正式版 / In production`）**：点击**发布应用（Publish app）** → **确认**。
     - 个人自用且仅使用 `drive.appdata` 范围时，无需提交 Google 验证。
     - 登录时点击**高级（Advanced）** → **转至 [应用名称]（不安全）** → **继续**。

### 2. 修复 `Error 400: redirect_uri_mismatch`（“此应用的请求无效”）

当既有 OAuth 客户端属于**Web 应用**，且其**已获授权的重定向 URI** 与 同心圣经 发送的网址（默认 `http://127.0.0.1:33355/auth`）不完全一致时，会出现此错误。

1. 打开 [Google Auth Platform → 客户端](https://console.cloud.google.com/auth/clients) 并点选既有凭据。
2. 检查**应用类型**：
   - **若为 `Web 应用`**：确认**已获授权的重定向 URI** 包含这个**完全一致**的条目：
     ```
     http://127.0.0.1:33355/auth
     ```
     常见错误：
     - `http://localhost:33355/auth` **不等于** `http://127.0.0.1:33355/auth`。
     - `https://127.0.0.1:33355/auth` 会**失败**（本地回调为纯 HTTP）。
     - `http://127.0.0.1:33355/auth/`（多出结尾斜杠）会**失败**。
     - 保存后等待 1–5 分钟让 Google 生效。
   - **或改建一个新的 `桌面应用（Desktop app）` 客户端**（推荐，可彻底避开重定向 URI 问题）。

> **自定义重定向 URI：** 若必须使用已注册在 Web 客户端中的其他回环网址（例如 `http://127.0.0.1:34567/auth`），请在 `~/accordbible/accordbible.json` 设置 `"google_redirect_uri": "http://127.0.0.1:34567/auth"` 后重启 同心圣经。

### 3. 修复“此应用已被阻止”（没有“高级”按钮）

- **检查范围（Scopes）**：打开 [数据访问](https://console.cloud.google.com/auth/scopes)，确认已添加并保存 `https://www.googleapis.com/auth/drive.appdata`，并移除不需要的敏感范围。
- **Google Workspace／学校／公司账号**：管理员可能会阻止未验证的第三方应用。请管理员在 Google Admin Console（*安全性 → API 控制 → 应用访问权限控制*）将您的客户端 ID 标记为**受信任**，或改用个人 `@gmail.com` 账号。
- **清除旧授权**：打开 [第三方应用与服务](https://myaccount.google.com/permissions)，若有旧的异常授权记录，点击**移除所有访问权限**后重新登录。

### 4. 修复 `Error 401: invalid_client` 或 `unauthorized_client`

1. 打开 [Google Auth Platform → 客户端](https://console.cloud.google.com/auth/clients)。
2. 核对 同心圣经 设置中的**客户端 ID** 是否与所选项目内的客户端完全相同。
3. 确认**客户端密钥**仍然有效（未被删除或停用）；若已丢失或轮换，请点击 **+ 添加密钥**（或新建桌面应用客户端），将新密钥贴回 同心圣经 并保存。
4. 若直接编辑 `~/accordbible/accordbible.json`，请确认没有多余的引号或换行空白。

### 5. 修复 `Error 400: invalid_grant`（或 7 天后停止同步）

处于**测试中**状态的 Google Cloud OAuth 应用，其刷新令牌会在 **7 天后自动过期**。

1. 删除缓存令牌文件：
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-token.json
   ```
2. 在**笔记**或**笔记本**中点击 **Google Drive** 云端按钮重新登录。
3. 若想永久解决，请前往 [目标受众](https://console.cloud.google.com/auth/audience) 将发布状态切换为**正式版（In production）**。

### 6. 修复 `403 accessNotConfigured`（未启用 Google Drive API）

1. 打开 [Google Drive API 库页面](https://console.cloud.google.com/apis/library/drive.googleapis.com)。
2. 务必确认顶部的**项目名称**就是您的客户端 ID 所属项目（避免选错项目）。
3. 点击**启用（Enable）**，等待约 1 分钟后重试。

### 7. 修复端口 `33355` 被占用

登录期间，同心圣经 会短暂在 `http://127.0.0.1:33355/auth` 开启本地 HTTP 监听器，并在完成或超时（3 分钟）后自动关闭。

- 检查哪个程序占用 `33355`：
  - **macOS / Linux**：`lsof -i :33355`
  - **Windows (PowerShell)**：`netstat -ano | findstr :33355`
- 暂时停止该程序后重试，**或**在 `~/accordbible/accordbible.json` 指定另一个本地回环 `google_redirect_uri`。

### 8. 检查当前生效的凭据

同心圣经 按以下顺序读取凭据：
1. `~/accordbible/accordbible.json` 中的 `google_client_id` 与 `google_client_secret`（由**设置 → 云端笔记同步**写入）。
   - 两者均须非空；若任一为空，会回退到步骤 2。
2. 旧版备用路径：`~/biblemate/biblemateweb.config`（读取 `config.google_client_id="..."` 与 `config.google_client_secret="..."`）。
   - 注意备用路径是 **`~/biblemate/biblemateweb.config`**，并非 `~/accordbible/biblemateweb.config`。

---

## 更换、轮换或重置既有密钥

更换或重置 OAuth 凭据**绝不会删除**您在 `~/accordbible/agentic-workspace/notes/` 中的本地笔记。

1. *（可选）* 先使用**导出笔记 Zip** 备份 `~/accordbible/agentic-workspace/notes/`。
2. 在**设置 → 云端笔记同步**更新客户端 ID 与密钥并保存（或编辑 `~/accordbible/accordbible.json`）。
3. 删除旧令牌，强制使用新密钥重新登录：
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-token.json
   ```
4. 若切换至**不同的 Google Cloud 项目**或**不同的 Google 账号**，请一并删除同步状态文件：
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-sync.json
   ```
   *（提示：Drive 的 `appDataFolder` 按 Google Cloud 项目隔离；在旧项目创建的云端笔记不会出现在新项目下——保留同一个项目即可延续既有云端笔记。）*
5. 重启 同心圣经，点击 **Google Drive** 云端按钮重新登录。

---

## 同步范围与冲突处理

- **会同步**（位于 Drive 隐藏的 `appDataFolder`）：
  - 单节、整章与书卷笔记（`~/accordbible/agentic-workspace/notes/<b>_<c>_<v>.md` ↔ `<b_c_v>.json` + `bible_index.json`）
  - 全局笔记本（`~/accordbible/agentic-workspace/notes/notepad.md` ↔ `topic_notepad.json`）
  - 主题笔记（`~/accordbible/agentic-workspace/notes/topics/<name>.md` ↔ `topic_<name>.json`）
- **不会同步**：
  - `~/accordbible/agentic-workspace/notes/conflicts/`
  - 直接放在 `~/accordbible/agentic-workspace/notes/` 根目录且不符合 `<b>_<c>_<v>.md` 或 `notepad.md` 的任意 `.md` 文件
- **冲突处理**：若本地与云端在同步前各自被修改，较新的版本会作为当前笔记，另一份版本会安全保存在 `~/accordbible/agentic-workspace/notes/conflicts/`。
