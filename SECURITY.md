# Security & Binary Verification

## Verifying Official Releases

Official prebuilt binaries are published exclusively on GitHub Releases:
https://github.com/yang0/handraw-mark/releases

Every release includes a `SHA256SUMS.txt` file alongside `handraw-mark.exe`.
Verify integrity on Windows PowerShell before running:

```powershell
Get-FileHash .\handraw-mark.exe -Algorithm SHA256
Get-Content .\SHA256SUMS.txt
```

## Code Signing Policy (SignPath Foundation)

Free code signing is provided by [SignPath.io](https://signpath.io/), using a certificate by [SignPath Foundation](https://signpath.org/).

- **Build environment**: Release binaries are built exclusively from source on GitHub-hosted Windows runners via `.github/workflows/release.yml` with `-trimpath` and GitHub Build Provenance Attestation.
- **Signing Roles**:
  - **Committers & Reviewers**: Repository maintainers (`@yang0`) via GitHub pull requests / protected `main` branch.
  - **Approvers**: `@yang0` approves official `release-signing` requests in SignPath.
- **Artifact scope**: Only tagged official builds (`v*`) produced cleanly on GitHub-hosted runners are submitted for release code signing.

## Windows Defender / Antivirus False Positives

Open-source Go desktop applications distributed without a paid EV Authenticode certificate can occasionally trigger heuristic warnings from Windows SmartScreen or third-party antivirus scanners because:

1. `handraw-mark.exe` embeds a local web UI workbench, desktop capture helpers (`BitBlt` / PrintWindow), and optional global hotkey listeners (`RegisterHotKey`), which some heuristic engines inspect closely on unsigned executables.
2. You can inspect the complete source code, rebuild reproducibly from source using `packaging/windows/build.ps1`, or run `go build -trimpath ./cmd/handraw-mark`.

### How Release Binaries Are Hardened Against False Positives
- Built with `-trimpath` without stripping Go symbols (`-s -w`), preserving standard Go symbol metadata recommended by the [Go FAQ](https://go.dev/doc/faq#virus).
- Embeds complete Windows PE VersionInfo (`RT_VERSION`) and a least-privilege Application Manifest (`requestedExecutionLevel level="asInvoker"`).
- Does **not** use UPX or runtime packers, and does **not** drop or execute hidden `.cmd` / `.bat` / PowerShell scripts during self-updates.

## Privacy & Network Behavior

- All screenshots, annotations, notes, tables, and `project.hmark.json` files stay strictly on your local disk.
- The embedded HTTP workbench binds only to loopback (`127.0.0.1`).
- Outbound network requests occur **only** for:
  1. Background check against `https://api.github.com/repos/yang0/handraw-mark/releases/latest` for version updates (downloads happen only when you click update).
  2. Optional user-configured AI image generation endpoints (only when explicitly configured and triggered by you).

## Reporting Issues

Please report security issues or suspected false-positive detections via GitHub Issues:
https://github.com/yang0/handraw-mark/issues
