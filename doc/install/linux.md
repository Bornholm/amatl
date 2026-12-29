# On Linux

On Arch Linux and its derivatives, install [`amatl-bin`](https://aur.archlinux.org/packages/amatl-bin) from the AUR with your favorite helper, for example:

```shell
yay -S amatl-bin
```

On the other distributions, download the binary:

1. Get the archive of your architecture from the [latest release](https://github.com/Bornholm/amatl/releases/latest). For `amd64`:

   ```shell
   VERSION=@{ trimPrefix "v" .Vars.amatlVersion }@
   wget "https://github.com/Bornholm/amatl/releases/download/v${VERSION}/amatl_${VERSION}_linux_amd64.tar.gz"
   ```

   The releases also have `arm64`, `armv6` and `386` archives.

2. Extract the binary and move it to a directory of your `PATH`:

   ```shell
   tar -xzf "amatl_${VERSION}_linux_amd64.tar.gz" amatl
   sudo mv ./amatl /usr/local/bin
   ```

3. Check that it runs:

   ```shell
   amatl --version
   ```

PDF output also needs Chromium or Chrome, which your distribution packages.
