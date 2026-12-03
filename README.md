# CLI

CLI Toolkit inspired by PHP's symfony/console and Golang's spf13/cobra.

## Installation

Download a pre-built binary from the [Releases](https://github.com/michielnijenhuis/cli/releases) page—no Go installation required.

### Install script

```bash
$ curl -fsSL https://raw.githubusercontent.com/michielnijenhuis/cli/main/bin/install.sh | sh
```

### Manually

Replace `<VERSION>`, `<OS>` (`linux` or `darwin`), and `<ARCH>` (`amd64` or `arm64`) with your target release and machine architecture:

```bash
VERSION="v1.7.0"
OS="darwin"
ARCH="arm64"

$ curl -fsSL "https://github.com/michielnijenhuis/cli/releases/download/${VERSION}/cli_${VERSION}_${OS}_${ARCH}.tar.gz" -o /tmp/cli.tar.gz
$ tar -xzf /tmp/cli.tar.gz -C /tmp
$ sudo install -m 0755 "/tmp/cli" /usr/local/bin/cli
$ rm -f /tmp/cli.tar.gz "/tmp/cli"
```

Verify the installation:

```bash
$ cli --version
```

### Windows (PowerShell)

Download the matching `.zip` archive (`windows_amd64` or `windows_arm64`) from the [Releases](https://github.com/michielnijenhuis/cli/releases) page, extract `cli.exe`, and add its folder to your `PATH`.

## Documentation

Check out the `example` directory to learn more about how to use this package.

## Features

- Automatic --help and --version flag implementation.
- A print command that makes printing with colors easy:
    - ```bash
      $ cli print "<fg=white;bg=red>Oh no!</>"
      $ cli print --info "All is well."
      ```
- Automatic flag and argument parsing, with validation
- Completion script generation
- Configurable theme