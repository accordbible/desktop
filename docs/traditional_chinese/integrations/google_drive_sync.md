# Google Drive 筆記同步 — 設定與疑難排解

**同心聖經（AccordBible）** 使用**您自己的 Google Cloud OAuth 2.0 憑證**來同步個人 Markdown 筆記（`~/accordbible/agentic-workspace/notes/`）。筆記會私密儲存在您 Google Drive 的**應用程式資料資料夾**（`drive.appdata`）中——同心聖經 只會存取自己建立的檔案，絕不會讀取您的其他 Drive 檔案。

本指南涵蓋：
1. [快速參考：Google Cloud 頁面與本地檔案](#快速參考google-cloud-頁面與本地檔案)
2. [全新設定步驟（逐步教學）](#全新設定步驟逐步教學)
3. [疑難排解：登入網址被封鎖與既有金鑰問題](#疑難排解登入網址被封鎖與既有金鑰問題)
4. [更換、輪換或重設既有金鑰](#更換輪換或重設既有金鑰)
5. [同步範圍與衝突處理](#同步範圍與衝突處理)

---

## 快速參考：Google Cloud 頁面與本地檔案

### Google Cloud Console 直達連結

在每個頁面中，請確認頂端專案下拉選單已選取**同一個 Google Cloud 專案**：

| 用途 | 直達網址 | 選單路徑（新版／舊版） |
| :--- | :--- | :--- |
| **啟用 Google Drive API** | https://console.cloud.google.com/apis/library/drive.googleapis.com | **API 和服務 → 程式庫** |
| **Google Auth Platform 總覽** | https://console.cloud.google.com/auth/overview | **Google Auth Platform → 總覽** *（舊版：OAuth 同意畫面）* |
| **品牌設定（應用程式名稱與信箱）** | https://console.cloud.google.com/auth/branding | **Google Auth Platform → 品牌設定（Branding）** |
| **目標對象（測試中／測試使用者）** | https://console.cloud.google.com/auth/audience | **Google Auth Platform → 目標對象（Audience）** |
| **資料存取權（OAuth 權限範圍）** | https://console.cloud.google.com/auth/scopes | **Google Auth Platform → 資料存取權（Data Access）** |
| **OAuth 用戶端（ID 與密鑰）** | https://console.cloud.google.com/auth/clients | **Google Auth Platform → 用戶端（Clients）** *（舊版：API 和服務 → 憑證）* |
| **管理已授權的應用程式** | https://myaccount.google.com/permissions | **Google 帳戶 → 安全性 → 第三方應用程式與服務** |

### 同心聖經 使用的確切技術數值

| 設定／檔案 | 確切數值／路徑 | 說明 |
| :--- | :--- | :--- |
| **OAuth 權限範圍（Scope）** | `https://www.googleapis.com/auth/drive.appdata` | 僅存取隱藏的應用程式專用 Drive 資料夾 |
| **預設重新導向 URI** | `http://127.0.0.1:33355/auth` | 瀏覽器登入回呼網址（必須是 `127.0.0.1`，非 `localhost`，無結尾斜線） |
| **主要憑證設定檔** | `~/accordbible/accordbible.json` | 欄位：`google_client_id`、`google_client_secret`、選填 `google_redirect_uri` |
| **舊版備用設定檔** | `~/biblemate/biblemateweb.config` | 僅在桌面版憑證為空時使用（`config.google_client_id="..."`） |
| **已儲存的 OAuth 權杖** | `~/accordbible/agentic-workspace/notes/.drive-token.json` | 儲存存取／重新整理權杖（刪除即可強制重新登入） |
| **同步狀態檔** | `~/accordbible/agentic-workspace/notes/.drive-sync.json` | 記錄內容雜湊值與 `last_sync` 時間戳記 |
| **衝突複本資料夾** | `~/accordbible/agentic-workspace/notes/conflicts/` | 僅存本地；若雙邊皆修改，會保留另一份版本避免遺失 |

---

## 全新設定步驟（逐步教學）

### 步驟 1：建立 Google Cloud 專案
1. 開啟 [Google Cloud Console](https://console.cloud.google.com/) 並登入。
2. 點擊頂端的**專案選擇器** → **新增專案（New Project）**。
3. 輸入名稱（例如 `AccordBible Notes`）並點擊**建立（Create）**。
4. 確認頂端已**選取**這個新專案後再繼續。

### 步驟 2：啟用 Google Drive API
1. 開啟 [Google Drive API 程式庫頁面](https://console.cloud.google.com/apis/library/drive.googleapis.com)。
2. 確認頂端已選取您的專案。
3. 點擊**啟用（Enable）**。（若顯示**管理（Manage）**，表示已啟用。）

### 步驟 3：設定 Google Auth Platform（OAuth 同意畫面）
1. 開啟 [Google Auth Platform → 總覽](https://console.cloud.google.com/auth/overview)，若出現按鈕請點擊**開始（Get Started）**。
2. **品牌設定（Branding）**（[直達連結](https://console.cloud.google.com/auth/branding)）：
   - **應用程式名稱**：例如 `AccordBible Notes`
   - **使用者支援電子郵件**：您的 Google 信箱
   - **開發人員聯絡資訊**：您的 Google 信箱
   - 點擊**儲存（Save）**。
3. **目標對象（Audience）**（[直達連結](https://console.cloud.google.com/auth/audience)）：
   - 選擇**外部（External）**（適用於所有個人 `@gmail.com` 帳號）。
   - **發佈狀態**可先保留在**測試中（Testing）**以便快速設定，**或者**點擊**發佈應用程式（Publish app）**切換至**正式環境（In production）**，這樣權杖就**不會**每 7 天過期一次。
   - **若保留在「測試中」狀態（關鍵步驟）**：捲動到**測試使用者（Test users）**，點擊 **+ 新增使用者（Add users）**，加入您要用來登入的確切 Google 信箱並點擊**儲存**。
4. **資料存取權（Data Access）**（[直達連結](https://console.cloud.google.com/auth/scopes)）：
   - 點擊**新增或移除範圍（Add or remove scopes）**。
   - 加入：
     ```
     https://www.googleapis.com/auth/drive.appdata
     ```
   - 點擊**更新（Update）** → **儲存（Save）**。

### 步驟 4：建立 OAuth 用戶端 ID 與用戶端密鑰
1. 開啟 [Google Auth Platform → 用戶端](https://console.cloud.google.com/auth/clients)（舊版路徑：**API 和服務 → 憑證**）。
2. 點擊 **+ 建立用戶端（Create client）**（舊版：**+ 建立憑證 → OAuth 用戶端 ID**）。
3. **應用程式類型**：
   - **推薦：`電腦版應用程式（Desktop app）`** — Google 會自動允許所有本機迴路（loopback）重新導向 URI（`http://127.0.0.1:<port>/...`），無需手動設定重新導向網址。
   - **替代：`網頁應用程式（Web application）`**（例如與 AccordBible Web 共用同一個用戶端）— 在**已授權的重新導向 URI** 下點擊 **+ 新增 URI**，並輸入這個**完全一致**的網址：
     ```
     http://127.0.0.1:33355/auth
     ```
     **不可**使用 `https://`；除非您同時設定相符的 `google_redirect_uri`，否則**不可**使用 `localhost`；也**不可**加上結尾斜線 `/`。
4. 輸入名稱（例如 `AccordBible Desktop`）並點擊**建立（Create）**。
5. 複製**用戶端 ID（Client ID）**（結尾為 `.apps.googleusercontent.com`）與**用戶端密鑰（Client secret）**。

> **提醒：** 較新的 Google Cloud 專案在建立（或新增密鑰）當下可能只顯示一次用戶端密鑰，請妥善保存或立即貼到 同心聖經 設定中。

### 步驟 5：在 同心聖經 填入憑證並登入
1. 開啟 同心聖經 的**設定** → **雲端筆記同步**。
2. 貼上：
   - **Google 用戶端 ID**
   - **Google 用戶端密鑰**
   *（儲存時會自動去除前後空白。）*
3. 點擊**儲存**。*（也可直接編輯 `~/accordbible/accordbible.json` 中的 `google_client_id` 與 `google_client_secret`。）*
4. 開啟**筆記**、**筆記本**或代理面板中的**已儲存研究**，點擊 **Google Drive** 雲端按鈕。
5. 在瀏覽器登入視窗中：
   - 選擇您在**測試使用者**中加入的 Google 帳號（若處於測試模式）。
   - 若出現 **「Google 尚未驗證這個應用程式」**（個人自建專案屬正常現象），請點擊**進階（Advanced）** → **前往 AccordBible Notes（不安全）**。
   - 勾選允許存取應用程式專用 Drive 資料並點擊**繼續**。
6. 看到 `AccordBible is signed in. You can close this window.` 即完成。

---

## 疑難排解：登入網址被封鎖與既有金鑰問題

對照您的錯誤訊息，直接前往對應的 Google 頁面修復：

| 錯誤／症狀 | 最可能原因 | 前往頁面 |
| :--- | :--- | :--- |
| **`Error 403: access_denied`** — *「存取遭拒：[應用程式] 尚未完成 Google 驗證程序」* | 應用程式處於**測試中**狀態，且您的信箱不在**測試使用者**清單中 | [目標對象](https://console.cloud.google.com/auth/audience) → **測試使用者** → **+ 新增使用者** |
| **`Error 400: redirect_uri_mismatch`** — *「存取遭拒：這個應用程式的要求無效」* | 既有的**網頁應用程式**用戶端未列出完全一致的 `http://127.0.0.1:33355/auth` | [用戶端](https://console.cloud.google.com/auth/clients) → 編輯用戶端 → **已授權的重新導向 URI** |
| **「這個應用程式已遭封鎖」**（沒有「進階」按鈕） | 缺少權限範圍、Workspace 組織政策封鎖未驗證應用程式，或帳號不符 | [資料存取權](https://console.cloud.google.com/auth/scopes) ／ 改用個人 `@gmail.com` ／ 聯絡管理員 |
| **`Error 401: invalid_client`** 或 `unauthorized_client` | 用戶端 ID 或密鑰錯誤、已刪除或彼此不配對 | [用戶端](https://console.cloud.google.com/auth/clients) → 核對或重新產生密鑰 |
| **`Error 400: invalid_grant`** 或 **7 天後自動停止同步** | 測試模式的重新整理權杖會在 7 天後過期，或授權已被撤銷 | 刪除 `~/accordbible/agentic-workspace/notes/.drive-token.json` 後重新登入；或將應用程式發佈為**正式環境** |
| **`403 accessNotConfigured`** — *「Google Drive API has not been used in project...」* | 此用戶端 ID 所屬專案尚未啟用 Google Drive API | [Drive API 程式庫](https://console.cloud.google.com/apis/library/drive.googleapis.com) → **啟用** |
| **`Stop biblemateweb, or anything else using port 33355`** | 其他程式佔用了 `127.0.0.1:33355` | 停止該程式，或設定其他 `google_redirect_uri` |
| **修改後似乎仍在使用舊金鑰** | 舊權杖快取未清，或受到 `~/biblemate/biblemateweb.config` 備用路徑影響 | 請見 [§8 檢查目前生效的憑證](#8-檢查目前生效的憑證) |

---

### 1. 修復 `Error 403: access_denied`（「尚未完成 Google 驗證程序」）

這是既有金鑰登入網址被封鎖的**最常見原因**。

1. 開啟 [Google Auth Platform → 目標對象](https://console.cloud.google.com/auth/audience)。
2. 確認頂端下拉選單已選取正確專案。
3. 檢查**發佈狀態**：
   - **若為 `測試中（Testing）`**：捲動至**測試使用者** → **+ 新增使用者** → 填入您要登入的確切 Google 信箱 → **儲存**。*（等待約 1 分鐘後重試。若登入時選了不在清單中的另一個 Google 帳號，仍會被封鎖。）*
   - **若想避免每 7 天過期（`正式環境 / In production`）**：點擊**發佈應用程式（Publish app）** → **確認**。
     - 個人自用且僅使用 `drive.appdata` 範圍時，無需提交 Google 驗證。
     - 登入時點擊**進階（Advanced）** → **前往 [應用程式名稱]（不安全）** → **繼續**。

### 2. 修復 `Error 400: redirect_uri_mismatch`（「這個應用程式的要求無效」）

當既有 OAuth 用戶端屬於**網頁應用程式**，且其**已授權的重新導向 URI** 與 同心聖經 送出的網址（預設 `http://127.0.0.1:33355/auth`）不完全一致時，會出現此錯誤。

1. 開啟 [Google Auth Platform → 用戶端](https://console.cloud.google.com/auth/clients) 並點選既有憑證。
2. 檢查**應用程式類型**：
   - **若為 `網頁應用程式`**：確認**已授權的重新導向 URI** 包含這個**完全一致**的項目：
     ```
     http://127.0.0.1:33355/auth
     ```
     常見錯誤：
     - `http://localhost:33355/auth` **不等於** `http://127.0.0.1:33355/auth`。
     - `https://127.0.0.1:33355/auth` 會**失敗**（本機回呼為純 HTTP）。
     - `http://127.0.0.1:33355/auth/`（多出結尾斜線）會**失敗**。
     - 儲存後等待 1–5 分鐘讓 Google 生效。
   - **或改建一個新的 `電腦版應用程式（Desktop app）` 用戶端**（推薦，可徹底避開重新導向 URI 問題）。

> **自訂重新導向 URI：** 若必須使用已註冊在網頁用戶端中的其他迴路網址（例如 `http://127.0.0.1:34567/auth`），請在 `~/accordbible/accordbible.json` 設定 `"google_redirect_uri": "http://127.0.0.1:34567/auth"` 後重啟 同心聖經。

### 3. 修復「這個應用程式已遭封鎖」（沒有「進階」按鈕）

- **檢查範圍（Scopes）**：開啟 [資料存取權](https://console.cloud.google.com/auth/scopes)，確認已加入並儲存 `https://www.googleapis.com/auth/drive.appdata`，並移除不需要的敏感範圍。
- **Google Workspace／學校／公司帳號**：管理員可能會封鎖未驗證的第三方應用程式。請管理員在 Google Admin Console（*安全性 → API 控制項 → 應用程式存取權控管*）將您的用戶端 ID 標記為**受信任**，或改用個人 `@gmail.com` 帳號。
- **清除舊授權**：開啟 [第三方應用程式與服務](https://myaccount.google.com/permissions)，若有舊的異常授權紀錄，點擊**移除所有存取權**後重新登入。

### 4. 修復 `Error 401: invalid_client` 或 `unauthorized_client`

1. 開啟 [Google Auth Platform → 用戶端](https://console.cloud.google.com/auth/clients)。
2. 核對 同心聖經 設定中的**用戶端 ID** 是否與所選專案內的用戶端完全相同。
3. 確認**用戶端密鑰**仍然有效（未被刪除或停用）；若已遺失或輪換，請點擊 **+ 新增密鑰**（或新建電腦版應用程式用戶端），將新密鑰貼回 同心聖經 並儲存。
4. 若直接編輯 `~/accordbible/accordbible.json`，請確認沒有多餘的引號或換行空白。

### 5. 修復 `Error 400: invalid_grant`（或 7 天後停止同步）

處於**測試中**狀態的 Google Cloud OAuth 應用程式，其重新整理權杖會在 **7 天後自動過期**。

1. 刪除快取權杖檔：
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-token.json
   ```
2. 在**筆記**或**筆記本**中點擊 **Google Drive** 雲端按鈕重新登入。
3. 若想永久解決，請前往 [目標對象](https://console.cloud.google.com/auth/audience) 將發佈狀態切換為**正式環境（In production）**。

### 6. 修復 `403 accessNotConfigured`（未啟用 Google Drive API）

1. 開啟 [Google Drive API 程式庫頁面](https://console.cloud.google.com/apis/library/drive.googleapis.com)。
2. 務必確認頂端的**專案名稱**就是您的用戶端 ID 所屬專案（避免開錯專案）。
3. 點擊**啟用（Enable）**，等待約 1 分鐘後重試。

### 7. 修復連接埠 `33355` 被佔用

登入期間，同心聖經 會短暫在 `http://127.0.0.1:33355/auth` 開啟本機 HTTP 監聽器，並在完成或逾時（3 分鐘）後自動關閉。

- 檢查哪個程式佔用 `33355`：
  - **macOS / Linux**：`lsof -i :33355`
  - **Windows (PowerShell)**：`netstat -ano | findstr :33355`
- 暫時停止該程式後重試，**或**在 `~/accordbible/accordbible.json` 指定另一個本機迴路 `google_redirect_uri`。

### 8. 檢查目前生效的憑證

同心聖經 依下列順序讀取憑證：
1. `~/accordbible/accordbible.json` 中的 `google_client_id` 與 `google_client_secret`（由**設定 → 雲端筆記同步**寫入）。
   - 兩者皆須非空；若任一為空，會退回步驟 2。
2. 舊版備用路徑：`~/biblemate/biblemateweb.config`（讀取 `config.google_client_id="..."` 與 `config.google_client_secret="..."`）。
   - 注意備用路徑是 **`~/biblemate/biblemateweb.config`**，並非 `~/accordbible/biblemateweb.config`。

---

## 更換、輪換或重設既有金鑰

更換或重設 OAuth 憑證**絕不會刪除**您在 `~/accordbible/agentic-workspace/notes/` 中的本地筆記。

1. *（選用）* 先使用**匯出筆記 Zip** 備份 `~/accordbible/agentic-workspace/notes/`。
2. 在**設定 → 雲端筆記同步**更新用戶端 ID 與密鑰並儲存（或編輯 `~/accordbible/accordbible.json`）。
3. 刪除舊權杖，強制使用新金鑰重新登入：
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-token.json
   ```
4. 若切換至**不同的 Google Cloud 專案**或**不同的 Google 帳號**，請一併刪除同步狀態檔：
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-sync.json
   ```
   *（提醒：Drive 的 `appDataFolder` 依 Google Cloud 專案隔離；在舊專案建立的雲端筆記不會出現在新專案下——保留同一個專案即可延續既有雲端筆記。）*
5. 重啟 同心聖經，點擊 **Google Drive** 雲端按鈕重新登入。

---

## 同步範圍與衝突處理

- **會同步**（位於 Drive 隱藏的 `appDataFolder`）：
  - 單節、整章與書卷筆記（`~/accordbible/agentic-workspace/notes/<b>_<c>_<v>.md` ↔ `<b_c_v>.json` + `bible_index.json`）
  - 全局筆記本（`~/accordbible/agentic-workspace/notes/notepad.md` ↔ `topic_notepad.json`）
  - 主題筆記（`~/accordbible/agentic-workspace/notes/topics/<name>.md` ↔ `topic_<name>.json`）
- **不會同步**：
  - `~/accordbible/agentic-workspace/notes/conflicts/`
  - 直接放在 `~/accordbible/agentic-workspace/notes/` 根目錄且不符合 `<b>_<c>_<v>.md` 或 `notepad.md` 的任意 `.md` 檔案
- **衝突處理**：若本地與雲端在同步前各自被修改，較新的版本會作為作用中筆記，另一份版本會安全儲存在 `~/accordbible/agentic-workspace/notes/conflicts/`。
