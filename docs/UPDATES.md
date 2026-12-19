# ⬆️ Updates

🌐 **English** · [Українська](UPDATES.uk.md)

[← Overview](../README.md) · [Security](../SECURITY.md)

## Updating to 0.4.19

Updated Fyne to 2.8.5, MCP Go SDK to 1.9.1, go-keyring to 0.2.9 and x/sys to 0.51.0. Existing 0.4.18 profiles need no configuration changes.

## Updating to 0.4.18

For an older entry, choose **Configured → Enable live status** and restart the client. New registrations use a readable profile name such as `smartlogistic-dev`. Clients decide whether to display the supplied icon and publisher information. ChatGPT and Codex share one status.

**Connected** means the session is open. **Tools loaded** means the bridge delivered the final tool list page to the client. Individual chats can restrict available tools. Server verification is separate. Select a failed event in **Activity** for troubleshooting guidance.

Local history includes timestamps, tool names and outcomes. Arguments and results are excluded. Deleting a profile removes its history. The interface follows your system language. Set `MCP_CONNECT_LANG` to `uk` or `en` before launch to override it.

## Updating to 0.4.17

Saved profiles show only the name and URL under Connection settings until you edit credentials or change the URL. ChatGPT Desktop and Codex can share one local MCP entry. The local plugin remains available as an alternative. English and Ukrainian hints explain setup, and separate indicators show server access and app configuration. Profiles with both OpenAI options keep both until you change the selection. Use **Save & Apply** if you move the app. The status panel expands when space allows and switches to one line in smaller windows.

## Updating to 0.4.16

[0.4.16 Preview](https://github.com/SeredaLabs/mcp-connect/releases/tag/v0.4.16) includes security fixes in Go 1.27.5 and `golang.org/x/net` v0.64.0. If you use 0.4.15, install the update in the same location and restart your AI clients. No profile migration or reconfiguration is needed.

## Updating to 0.4.15

[0.4.15 Preview](https://github.com/SeredaLabs/mcp-connect/releases/tag/v0.4.15) preserves existing profiles, credentials and registration IDs. No manual profile migration or recreation of connections is needed. The ChatGPT plugin now uses the connection name; technical IDs stay unchanged. Use Save & Apply after upgrading to refresh existing plugin names. Older MCP Connect versions may report these renamed plugins as not registered. Profiles without selected automatic clients can stay enabled for manual setup. Versions 0.4.11 and newer can detect published Preview releases through the built-in updater. If the executable stays at the same installed path, no path repair is needed; after a path change, use **Save & Apply**.

## 🖥️ In the app

Starting with **0.4.11**, MCP Connect checks public GitHub releases once when it starts. A blue **Update · v…** button appears in the sidebar when a newer version is available. You can also open **ⓘ → About MCP Connect → Check for updates**.

Click the update button to download the installer for your operating system and application architecture. The complete file must match the SHA-256 digest and size published by GitHub before it can run. The standard installer handles replacement and OS approval. Profiles, secrets and client registrations stay in place.

Close active AI-client adapter sessions before installing and restart clients afterward. A new ad-hoc signed macOS build may ask for Keychain permission again. Linux uses the system authorization dialog (`pkexec`) and apt; if these are unavailable, install the verified `.deb` manually with your package manager. The app shows its saved path if launch fails.

**Cancel update** stops the download and removes the partial file. It cannot cancel an installer that has already started.

Versions **0.4.10 and earlier** need one manual update to 0.4.11 or later to gain this feature.

## ⌨️ From a terminal

| System | Command for a standard installation |
|---|---|
| macOS | `"/Applications/MCP Connect.app/Contents/MacOS/mcp-connect" update` |
| Windows PowerShell | `& "$env:LOCALAPPDATA\Programs\MCP Connect\mcp-connect.exe" update` |
| Linux | `mcp-connect update` |

Append **`--check`** to check availability without downloading or installing. Append **`--download`** to save a verified installer and print its path without launching it. These commands do not read vault credentials or call your MCP server. A custom Windows installation needs its actual executable path.

## 📦 Portable copies

Portable copies can check for updates but are not moved or overwritten automatically. Download the new portable archive from the [download page](https://seredalabs.github.io/mcp-connect/), close the app and AI clients, then replace the app at the same permanent location. If you change its path, use **Save & Apply** to repair registrations.

`update --download` explicitly downloads an installer; it does not update a portable archive in place.

## 🔐 Network and trust

Disable **Check for updates on launch** in About to stop automatic checks. Manual checks still work. The preference is stored locally in `updates.json` beside the connection profiles. Verified downloads are stored under the OS user cache in `MCP Connect/updates`; failed or canceled downloads are removed.

Checks contact GitHub's public release API and include the app version in the User-Agent. GitHub receives normal network information, such as your IP address. Connection names, MCP addresses, credentials and business data are never included. There is no separate background service, telemetry or automatic installation. Published Preview releases are included in update checks.

Only HTTPS GitHub release assets and allowlisted GitHub download hosts are accepted. A checksum verifies file integrity against GitHub's release metadata; it is **not** an independent publisher signature. macOS PKG and Windows installers remain unsigned by a publisher. An offline or rate-limited update check does not prevent using the app.
