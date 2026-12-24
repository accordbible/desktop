# Google Drive Notes Sync — Setup & Troubleshooting

**AccordBible** syncs your personal Markdown notes (`~/accordbible/agentic-workspace/notes/`) using **your own Google Cloud OAuth 2.0 credentials**. Your notes are stored privately inside your Google Drive **App Data folder** (`drive.appdata`) — AccordBible only accesses files it creates, never your other Drive files.

This guide covers:
1. [Quick Reference: Google Cloud Pages & Local Files](#quick-reference-google-cloud-pages--local-files)
2. [New Setup (Step-by-Step)](#new-setup-step-by-step)
3. [Troubleshooting Blocked Sign-In & Existing Keys](#troubleshooting-blocked-sign-in--existing-keys)
4. [Replacing, Rotating, or Resetting an Existing Key](#replacing-rotating-or-resetting-an-existing-key)
5. [What Is Synced & Conflict Handling](#what-is-synced--conflict-handling)

---

## Quick Reference: Google Cloud Pages & Local Files

### Direct Google Cloud Console Links

Make sure the **same Google Cloud project** is selected in the top project dropdown on every page:

| Purpose | Direct URL | Menu Path (New / Classic) |
| :--- | :--- | :--- |
| **Enable Google Drive API** | https://console.cloud.google.com/apis/library/drive.googleapis.com | **APIs & Services → Library** |
| **Google Auth Platform Overview** | https://console.cloud.google.com/auth/overview | **Google Auth Platform → Overview** *(classic: OAuth consent screen)* |
| **Branding (App Name & Email)** | https://console.cloud.google.com/auth/branding | **Google Auth Platform → Branding** |
| **Audience (Testing / Test Users)** | https://console.cloud.google.com/auth/audience | **Google Auth Platform → Audience** |
| **Data Access (OAuth Scopes)** | https://console.cloud.google.com/auth/scopes | **Google Auth Platform → Data Access** |
| **OAuth Clients (ID & Secret)** | https://console.cloud.google.com/auth/clients | **Google Auth Platform → Clients** *(classic: APIs & Services → Credentials)* |
| **Manage Existing App Grants** | https://myaccount.google.com/permissions | **Google Account → Security → Third-party apps & services** |

### Exact Technical Values Used by AccordBible

| Setting / File | Exact Value / Path | Notes |
| :--- | :--- | :--- |
| **OAuth Scope** | `https://www.googleapis.com/auth/drive.appdata` | Hidden app-specific Drive folder only |
| **Default Redirect URI** | `http://127.0.0.1:33355/auth` | Used during browser sign-in (`127.0.0.1`, not `localhost`, no trailing slash) |
| **Primary Credentials File** | `~/accordbible/accordbible.json` | Keys: `google_client_id`, `google_client_secret`, optional `google_redirect_uri` |
| **Legacy Fallback File** | `~/biblemate/biblemateweb.config` | Used only when desktop settings are empty (`config.google_client_id="..."`) |
| **Saved OAuth Token** | `~/accordbible/agentic-workspace/notes/.drive-token.json` | Stores access/refresh token (safe to delete to force re-login) |
| **Sync State File** | `~/accordbible/agentic-workspace/notes/.drive-sync.json` | Tracks content hashes & `last_sync` timestamp |
| **Conflict Copies** | `~/accordbible/agentic-workspace/notes/conflicts/` | Local-only; preserves the losing version if both sides changed |

---

## New Setup (Step-by-Step)

### Step 1: Create a Google Cloud Project
1. Open [Google Cloud Console](https://console.cloud.google.com/) and sign in.
2. Click the **project selector** dropdown at the top of the page → **New Project**.
3. Name it (for example, `AccordBible Notes`) and click **Create**.
4. Confirm the new project is **selected** in the top bar before continuing.

### Step 2: Enable the Google Drive API
1. Open [Google Drive API Library page](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Confirm your project is selected at the top.
3. Click **Enable**. (If it says **Manage**, it is already enabled.)

### Step 3: Configure Google Auth Platform (OAuth Consent Screen)
1. Open [Google Auth Platform → Overview](https://console.cloud.google.com/auth/overview) and click **Get Started** if shown.
2. **Branding** ([direct link](https://console.cloud.google.com/auth/branding)):
   - **App name**: e.g., `AccordBible Notes`
   - **User support email**: your Google email
   - **Developer contact information**: your Google email
   - Click **Save**.
3. **Audience** ([direct link](https://console.cloud.google.com/auth/audience)):
   - Choose **External** (for any personal `@gmail.com` account).
   - Leave **Publishing status** on **Testing** for quick setup, **OR** click **Publish app** (*In production*) if you want refresh tokens that do **not** expire every 7 days.
   - **Crucial if staying in Testing mode**: scroll to **Test users**, click **+ Add users**, and add the exact Google email address(es) you will sign in with. Click **Save**.
4. **Data Access** ([direct link](https://console.cloud.google.com/auth/scopes)):
   - Click **Add or remove scopes**.
   - Add:
     ```
     https://www.googleapis.com/auth/drive.appdata
     ```
   - Click **Update** → **Save**.

### Step 4: Create an OAuth Client ID & Client Secret
1. Open [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) (classic path: **APIs & Services → Credentials**).
2. Click **+ Create client** (classic: **+ Create Credentials → OAuth client ID**).
3. **Application type**:
   - **Recommended: `Desktop app`** — Google allows any loopback redirect URI (`http://127.0.0.1:<port>/...`) automatically, so you do not need to configure redirect URIs.
   - **Alternative: `Web application`** (for example, if sharing the same client with AccordBible Web) — under **Authorized redirect URIs**, click **+ Add URI** and enter this **exact** address:
     ```
     http://127.0.0.1:33355/auth
     ```
     Do **not** use `https://`, do **not** use `localhost` unless you also set `google_redirect_uri` to match, and do **not** add a trailing `/`.
4. Name it (e.g., `AccordBible Desktop`) and click **Create**.
5. Copy the **Client ID** (ends in `.apps.googleusercontent.com`) and **Client secret**.

> **Note:** On newer Google Cloud projects, Google may show the Client secret only once when created (or after adding a new secret). Store it safely or paste it straight into AccordBible.

### Step 5: Enter Credentials & Connect in AccordBible
1. Open **Settings** in AccordBible and go to **Cloud Notes Sync**.
2. Paste your values into:
   - **Google client ID**
   - **Google client secret**
   *(AccordBible trims leading/trailing whitespace automatically on save.)*
3. Click **Save**.
   *(Alternatively, set `google_client_id` and `google_client_secret` directly in `~/accordbible/accordbible.json`.)*
4. Open **Notes**, **Notepad**, or **Saved studies** (in AccordBible Agents) and click the **Google Drive** cloud button.
5. In the browser sign-in window:
   - Select the Google account you added under **Test users** (if in Testing mode).
   - If you see **"Google hasn't verified this app"** (normal for your own personal project), click **Advanced** → **Go to AccordBible Notes (unsafe)**.
   - Check the box to allow access to app-specific Drive data and click **Continue**.
6. You will see: `AccordBible is signed in. You can close this window.`

---

## Troubleshooting Blocked Sign-In & Existing Keys

Use this table to jump straight to the exact Google page for your error:

| Error / Symptom | Most Likely Cause | Where to Go |
| :--- | :--- | :--- |
| **`Error 403: access_denied`** — *"Access blocked: [App] has not completed the Google verification process"* | Your email is not in **Test users** while the app is in **Testing** mode | [Audience](https://console.cloud.google.com/auth/audience) → **Test users** → **+ Add users** |
| **`Error 400: redirect_uri_mismatch`** — *"Access blocked: This app's request is invalid"* | Existing **Web application** client does not list `http://127.0.0.1:33355/auth` exactly | [Clients](https://console.cloud.google.com/auth/clients) → edit client → **Authorized redirect URIs** |
| **"This app is blocked"** (no `Advanced` link) | Sensitive scope missing, Workspace/org policy blocks unverified apps, or wrong account | [Data Access](https://console.cloud.google.com/auth/scopes) / use a personal `@gmail.com` / Workspace Admin |
| **`Error 401: invalid_client`** or `unauthorized_client` | Wrong/deleted Client ID or Client Secret, or mismatched pair | [Clients](https://console.cloud.google.com/auth/clients) → verify or regenerate secret |
| **`Error 400: invalid_grant`** or sync stops after **7 days** | Refresh token expired (Testing mode expires tokens after 7 days) or revoked | Delete `~/accordbible/agentic-workspace/notes/.drive-token.json`, reconnect; optionally publish app to **In production** |
| **`403 accessNotConfigured`** — *"Google Drive API has not been used in project..."* | Drive API is disabled on the project that owns this Client ID | [Drive API Library](https://console.cloud.google.com/apis/library/drive.googleapis.com) → **Enable** |
| **`Stop biblemateweb, or anything else using port 33355`** | Another process is bound to `127.0.0.1:33355` | Stop that process or configure a different `google_redirect_uri` |
| **Still uses an old/wrong key even after editing** | Stale token or `~/biblemate/biblemateweb.config` fallback overriding expectations | See [§8 Check Credentials & Reset Token](#8-check-which-credentials-are-active) |

---

### 1. Fix `Error 403: access_denied` ("has not completed the Google verification process")

This is the **#1 reason** the Google sign-in URL is blocked on an existing key.

1. Open [Google Auth Platform → Audience](https://console.cloud.google.com/auth/audience).
2. Confirm the right project is selected in the top dropdown.
3. Under **Publishing status**:
   - **If `Testing`**: scroll to **Test users** → **+ Add users** → add your exact Google email address → **Save**.
     *(Wait ~1 minute, then retry signing in. If you sign in with a different Google account than the one listed here, it will be blocked.)*
   - **Option for permanent tokens (`In production`)**: click **Publish app** → **Confirm**.
     - For your own personal account with only `drive.appdata`, you do **not** need to submit for Google verification.
     - During sign-in, click **Advanced** → **Go to [App Name] (unsafe)** → **Continue**.
     - Tokens issued in **In production** mode do **not** expire after 7 days.

### 2. Fix `Error 400: redirect_uri_mismatch` ("This app's request is invalid")

This happens when your existing OAuth client is a **Web application** client whose **Authorized redirect URIs** do not match what AccordBible sends (`http://127.0.0.1:33355/auth` by default).

1. Open [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) and click your existing client.
2. Check its **Application type**:
   - **If `Web application`**: under **Authorized redirect URIs**, verify you have this **exact** entry:
     ```
     http://127.0.0.1:33355/auth
     ```
     Common mistakes to fix:
     - `http://localhost:33355/auth` is **not** equal to `http://127.0.0.1:33355/auth`.
     - `https://127.0.0.1:33355/auth` will **fail** (AccordBible listens on plain HTTP loopback).
     - `http://127.0.0.1:33355/auth/` (trailing slash) will **fail**.
     - Save changes and wait 1–5 minutes for Google to propagate them.
   - **Or create a new `Desktop app` client** (recommended — avoids redirect URI mismatches entirely).

> **Custom Redirect URI:** If you must use a different loopback redirect URI registered on a Web client (for example `http://127.0.0.1:34567/auth`), set `"google_redirect_uri": "http://127.0.0.1:34567/auth"` in `~/accordbible/accordbible.json` and restart AccordBible.

### 3. Fix "This app is blocked" (no `Advanced` button)

If Google shows a hard block without an **Advanced** bypass link:
- **Check scopes**: Open [Google Auth Platform → Data Access](https://console.cloud.google.com/auth/scopes) and ensure `https://www.googleapis.com/auth/drive.appdata` is listed and saved. Remove any unrelated restricted scopes you don't need.
- **Google Workspace / school / organization account**: Admins can block unverified third-party apps. Either ask your Workspace admin to mark your Client ID as **Trusted** in Google Admin Console (*Security → API controls → App access control*), or sign in with a personal `@gmail.com` account.
- **Google Account security check**: Open [Third-party apps & services](https://myaccount.google.com/permissions). If an older broken grant for your app exists, click **Remove all access**, then sign in fresh.

### 4. Fix `Error 401: invalid_client` or `unauthorized_client`

1. Open [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients).
2. Confirm the **Client ID** in AccordBible **Settings** matches the exact client in the selected project.
3. Verify the **Client secret** is active (not deleted/disabled). If it was rotated or lost, click **+ Add secret** (or create a new Desktop app client), paste the new secret into AccordBible **Settings**, and save.
4. Make sure you didn't copy extra quotes or spaces into `~/accordbible/accordbible.json`.

### 5. Fix `Error 400: invalid_grant` (or Sync Stops After 7 Days)

When a Google Cloud OAuth app is in **Testing** mode, Google automatically expires refresh tokens after **7 days**.

1. Delete the cached token file:
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-token.json
   ```
2. Reconnect using the **Google Drive** cloud button in **Notes** or **Notepad**.
3. To prevent this from happening every 7 days, switch your app's **Publishing status** to **In production** on the [Audience](https://console.cloud.google.com/auth/audience) page.

### 6. Fix `403 accessNotConfigured` (Google Drive API Not Enabled)

1. Open [Google Drive API Library page](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Double-check the **project name** in the top bar matches the project where your Client ID lives (not a different project!).
3. Click **Enable** and retry after 1 minute.

### 7. Fix Port `33355` Already in Use

During sign-in, AccordBible briefly starts a local HTTP listener on `http://127.0.0.1:33355/auth` and closes it automatically when sign-in finishes or times out (3 minutes).

- If another app (such as `biblemateweb`) is using port `33355`, check what is listening:
  - **macOS / Linux**: `lsof -i :33355`
  - **Windows (PowerShell)**: `netstat -ano | findstr :33355`
- Stop that process temporarily while signing in, **or** configure a different loopback `google_redirect_uri` in `~/accordbible/accordbible.json` (and add it to your Web client's Authorized redirect URIs if using a Web client).

### 8. Check Which Credentials Are Active

AccordBible checks credentials in this order:
1. `google_client_id` and `google_client_secret` in `~/accordbible/accordbible.json` (set via **Settings → Cloud Notes Sync**).
   - Both must be non-empty; if either is blank, AccordBible falls back to step 2.
2. Legacy fallback: `~/biblemate/biblemateweb.config` (looks for `config.google_client_id="..."` and `config.google_client_secret="..."`).
   - Note that the fallback path is **`~/biblemate/biblemateweb.config`**, not `~/accordbible/biblemateweb.config`.

---

## Replacing, Rotating, or Resetting an Existing Key

Your local notes in `~/accordbible/agentic-workspace/notes/` are **never deleted** when you replace or reset OAuth credentials.

1. **(Optional) Back up your notes first** using **Export Notes Zip** in Notes, or copy `~/accordbible/agentic-workspace/notes/`.
2. Update your Client ID & Client Secret in **Settings → Cloud Notes Sync** and click **Save** (or edit `~/accordbible/accordbible.json`).
3. Remove the old cached token so AccordBible forces a fresh sign-in with the new key:
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-token.json
   ```
4. If you are switching to a **different Google Cloud project** or **different Google account**, also remove the sync state file so AccordBible re-indexes against the new Drive `appDataFolder`:
   ```bash
   rm -f ~/accordbible/agentic-workspace/notes/.drive-sync.json
   ```
   *(Remember: Drive's `appDataFolder` is isolated per Google Cloud project/app. Notes created under one Google Cloud project are not visible to a Client ID from a different project — keeping the same project preserves existing cloud notes.)*
5. Restart AccordBible and click the **Google Drive** cloud button to sign in again.

---

## What Is Synced & Conflict Handling

- **Synced** (inside Drive's hidden `appDataFolder`):
  - Verse, chapter, and book notes (`~/accordbible/agentic-workspace/notes/<b>_<c>_<v>.md` ↔ `<b_c_v>.json` + `bible_index.json`)
  - Global Notepad (`~/accordbible/agentic-workspace/notes/notepad.md` ↔ `topic_notepad.json`)
  - Topic notes (`~/accordbible/agentic-workspace/notes/topics/<name>.md` ↔ `topic_<name>.json`)
- **Not synced**:
  - `~/accordbible/agentic-workspace/notes/conflicts/`
  - Arbitrary `.md` files directly in `~/accordbible/agentic-workspace/notes/` root that do not match `<b>_<c>_<v>.md` or `notepad.md`
- **Conflict resolution**: If both local and Drive copies changed since the last sync, the newer copy becomes active and the other copy is saved safely under `~/accordbible/agentic-workspace/notes/conflicts/`.
