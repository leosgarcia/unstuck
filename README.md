# Unstuck

[Português do Brasil](README.pt-BR.md) · [Windows test checklist](TESTING.md) · [Contributing](CONTRIBUTING.md)

**A reversible workaround for a stalled Dota 2 update.** Unstuck moves just
`steam.inf` out of the way, then starts Steam. It does not download patches,
send telemetry, install services or modify any other game. Steam itself may
connect to its servers. The workaround can help with an outdated client, but
cannot diagnose download speed or guarantee an update.

![Unstuck status on Linux with a temporary library](docs/screenshots/en_US.png)

Actual application window captured on Linux with Xvfb and a **simulated**
Steam library. A Windows test with Steam confirmed backup and restoration.
No update was pending during that test, so recovery from a stalled update
remains unverified. The latest interface has been exercised on Linux with Xvfb.

## Run

Extract the archive for your platform. Check the SHA-256 against the adjacent
checksum before running either executable. No installer or admin account is
required by default. Use a desktop with graphics support for the GUI.

- Windows x64 uses `unstuck.exe` and `unstuck-gui.exe`. SmartScreen may warn
  about unsigned software. Verify provenance and the checksum before proceeding.
- Linux and macOS use `./unstuck` and `./unstuck-gui`. Linux needs system
  graphics libraries. macOS Gatekeeper may block unsigned, unnotarized builds.
  Review Privacy & Security only after verifying the source. Keep system
  protections enabled.

Close Dota 2 and save other work. Open the GUI, review the detected game file
and choose **Fix**. Paste a library or game folder into the path field and
press **Status** to select a specific installation. **Restore** takes the latest
backup, preserving any current steam.inf as another backup.

The path field fills in when a single installation is detected. The activity
panel uses icons and colors to distinguish success, warnings and errors.
After the 90-second countdown, **Keep waiting** monitors the file for another
90 seconds without restarting Steam. **Done** ends monitoring and keeps the
backup. **Restore** asks for confirmation before closing Steam.

```sh
unstuck status
unstuck fix --dry-run
unstuck fix --path "D:\SteamLibrary" --lang en
unstuck restore
unstuck --version
```

Use the appropriate executable prefix for your shell. The CLI and GUI share one
engine. It checks Windows registry entries, native Linux, Flatpak, Snap or macOS
paths, reads libraryfolders.vdf and appmanifest_570.acf, and recognizes the
standard Dota 2 folder when the manifest is absent. A manual path selects the
game. A discoverable Steam client is required to restart it.

- `--dry-run` previews fix or restore. Only the diagnostic log is written.
- `--yes` skips the initial prompt. Explicit consent is still required to force
  Steam to quit after 30 seconds or restore after a timeout. Type the full
  affirmative word shown. Empty input declines.
- `--lang` accepts `en`, `pt-BR`, `es`, `ru`, `zh-CN`, `it` or `fr`. The system
  locale is used with English fallback. Use a Unicode terminal font with CJK
  and Cyrillic coverage. Windows console output uses UTF-8.

| Exit | Meaning |
|---|---|
| 0 | Completed, previewed or status ready |
| 1 | Invalid arguments |
| 2 | Missing, unreadable metadata, ambiguous installation or absent file/backup |
| 3 | Dota 2 running |
| 4 | Cancelled or Steam still running |
| 5 | Permission, file, launch or process error |
| 6 | Regeneration pending after 90 seconds |

## Manual workaround and recovery

1. Exit Dota 2 and completely quit Steam.
2. Open `<library>/steamapps/common/dota 2 beta/game/dota`.
3. Rename steam.inf to a unique backup name. Unstuck uses
   `steam.inf.bak.YYYYMMDD-HHMMSS.nnnnnnnnnZ` in UTC.
4. Start Steam and check Downloads. Regeneration may take longer than 90
   seconds. If still stuck, use Properties → Installed Files → Verify integrity
   of game files. Restore only if you want to reverse the workaround.

To recover manually, close both programs, preserve any replacement under
another name and rename the desired backup to steam.inf. Never run two repairs
concurrently. If access is denied, check folder permissions and ownership first.

The local activity log lives under `Unstuck/unstuck.log` in Windows
`%APPDATA%`, Linux `$XDG_CONFIG_HOME` (default `~/.config`) or macOS
`~/Library/Application Support`. Only masked paths, timestamps, stage names,
backup names and error codes are logged. Screens and console output use full
paths. Review diagnostics before sharing.

## Build

Use Go 1.27.1 or compatible, CGO and a native C compiler. On Ubuntu install
`libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev` and build tools.
Use Xcode command line tools on macOS or MinGW-w64 on Windows.

```sh
go test ./...
go vet ./...
make build
bash scripts/package.sh "$(go env GOOS)" "$(go env GOARCH)"
# Cross-build Windows x64 from Linux with MinGW-w64 and Python 3
CC=x86_64-w64-mingw32-gcc WINDRES=x86_64-w64-mingw32-windres make windows
```

For native Windows use Git Bash with GCC and windres on PATH, then run
`bash scripts/windows.sh` and `PYTHON=python bash scripts/package.sh windows amd64`.
Artifacts go to dist/. [GitHub Actions](https://github.com/leosgarcia/unstuck/actions/workflows/ci.yml)
tests and builds each platform on native runners. Download the artifacts from a
successful main branch run while the first release is pending. Only a separately pushed v1.0.0 tag triggers the release workflow.

## Credits

[Leonardo Garcia](https://github.com/leosgarcia) · [MIT](LICENSE).
Original Unstuck icon. [Noto Sans SC](assets/fonts/OFL.txt) under SIL OFL 1.1.
See [third-party notices](THIRD_PARTY.txt).
Independent project, not affiliated with or endorsed by Valve.

---
<div align="center">
  <a href="https://buymeacoffee.com/leosgarcia" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me A Coffee" style="height: 60px !important;width: 217px !important;" ></a>
</div>
