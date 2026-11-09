# Windows build runner

The `build-windows` job uses a runner with the `build-job-win` tag. A shell
runner needs MSVC x64 Build Tools, the Windows SDK, CMake and CTest, Git, and
bootstrap Python 3.11 or later on the host. A Docker Windows runner needs
these tools inside its build image.

The pinned Windows Python includes built-in native modules. The build installs
a `sitecustomize.py` startup loader beside the rebuilt zlib, pyexpat, and
_elementtree extensions so they take priority over the built-ins. Each service
also bundles these extensions and runs the same loader as a PyInstaller runtime
hook. Missing extensions stop startup. The smoke test and archive hash checks
still require the patched files.

The build also produces a patched shared zlib for dependencies that use
`zlib1.dll`. Service packaging replaces collected copies with that DLL while
preserving their destination paths. Build evidence records its SHA-256 hash;
archive verification rejects any different copy.
The shared build uses a separate install directory so its import library cannot
be selected by Pillow or lxml. Their `z.lib` and `zlib.lib` inputs both contain
the patched static zlib.

## HTTPS downloads

Windows runtime and native source downloads use Windows PowerShell
`Invoke-WebRequest` with the Windows certificate store. TLS certificate
verification remains enabled. Every archive and patch must also match its
pinned SHA-256 hash before the build uses it. Other platforms continue to use
Python's HTTPS downloader.

No additional GitLab CA bundle variable is required. If a download still fails
certificate verification, check Windows certificate trust and proxy settings
for the runner service account. Package installation continues to use pip's
certificate settings.

For a local build, run:

```powershell
.\scripts\build_secure_windows.ps1
```

The previous download code created `build\secure-python` before the download.
If that version failed, remove that directory only if it is empty, then retry.
Run this from the repository root:

```powershell
if (Test-Path -LiteralPath '.\build\secure-python') {
    if (@(Get-ChildItem -LiteralPath '.\build\secure-python' -Force).Count -eq 0) {
        Remove-Item -LiteralPath '.\build\secure-python'
    }
}
```

The updated script creates the runtime directory after the download and hash
check succeed, so those failures do not leave an empty directory.
