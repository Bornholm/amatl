# On macOS

1. Get the archive of your processor from the [latest release](https://github.com/Bornholm/amatl/releases/latest). For Apple Silicon:

   ```sh
   VERSION=@{ trimPrefix "v" .Vars.amatlVersion }@
   curl -LO "https://github.com/Bornholm/amatl/releases/download/v${VERSION}/amatl_${VERSION}_darwin_arm64.tar.gz"
   ```

   On an Intel Mac, replace `arm64` with `amd64`.

2. Extract the binary and move it to a directory of your `PATH`:

   ```sh
   tar -xzf "amatl_${VERSION}_darwin_arm64.tar.gz" amatl
   sudo mv ./amatl /usr/local/bin
   ```

3. Check that it runs:

   ```sh
   amatl --version
   ```

PDF output also needs Chrome or Chromium, in the `/Applications` folder. For another location, see [`--pdf-exec-path`](../cli/README.md#pdf-options).
