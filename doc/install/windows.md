# On Windows

1. Open the [latest release](https://github.com/Bornholm/amatl/releases/latest) and download the archive whose name ends with `windows_amd64.tar.gz`. There is also a `386` archive for 32-bit systems.

2. Extract `amatl.exe`. Windows 10 and later have `tar` in PowerShell:

   ```powershell
   tar -xzf amatl_@{ trimPrefix "v" .Vars.amatlVersion }@_windows_amd64.tar.gz amatl.exe
   ```

3. Move `amatl.exe` to a directory of your `PATH`, or run it from the folder where you extracted it.

4. Check that it runs:

   ```powershell
   .\amatl.exe --version
   ```

PDF output also needs Chrome or Chromium.

> **Why does my antivirus say the binary is infected?**
>
> Antivirus software often flags programs written in Go by mistake. The [Go FAQ](https://go.dev/doc/faq#virus) explains why. To check your download, compare its SHA-256 hash with the one in the `checksums.txt` file of the release.
