#!/usr/bin/env bash
set -euo pipefail

REPO="neko233-com/gitea233-cli"
API_BASE="https://api.github.com/repos/$REPO"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${VERSION:-}"

info()  { printf "\033[36m%s\033[0m\n" "$*"; }
ok()    { printf "\033[32m%s\033[0m\n" "$*"; }
err()   { printf "\033[31m%s\033[0m\n" "$*" >&2; exit 1; }

# Determine OS
detect_os() {
    case "$(uname -s)" in
        Linux*)  echo "linux";;
        Darwin*) echo "darwin";;
        MINGW*|MSYS*|CYGWIN*) echo "windows";;
        *) err "Unsupported OS: $(uname -s)";;
    esac
}

# Determine arch
detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64)   echo "amd64";;
        aarch64|arm64)   echo "arm64";;
        *) err "Unsupported arch: $(uname -m)";;
    esac
}

OS=$(detect_os)
ARCH=$(detect_arch)

# Fetch latest version if not specified
if [ -z "$VERSION" ]; then
    info "Fetching latest release..."
    VERSION=$(curl -sL "$API_BASE/releases/latest" | grep '"tag_name"' | cut -d'"' -f4)
    [ -z "$VERSION" ] && err "Failed to fetch latest version"
fi

info "Installing gitea233-cli $VERSION ($OS/$ARCH)"

# Determine asset name
EXT="tar.gz"
[ "$OS" = "windows" ] && EXT="zip"
ASSET="gitea233-cli_${VERSION}_${OS}_${ARCH}.${EXT}"
DOWNLOAD_URL="https://github.com/$REPO/releases/download/$VERSION/$ASSET"
TMPDIR=$(mktemp -d)
ARCHIVE="$TMPDIR/$ASSET"

# Download
info "Downloading $ASSET..."
curl -sL -o "$ARCHIVE" "$DOWNLOAD_URL" || err "Download failed"

# Extract
info "Extracting..."
mkdir -p "$INSTALL_DIR"
if [ "$EXT" = "zip" ]; then
    unzip -qo "$ARCHIVE" -d "$INSTALL_DIR" 2>/dev/null || \
    powershell.exe -Command "Expand-Archive -Path '$ARCHIVE' -DestinationPath '$INSTALL_DIR' -Force"
else
    tar -xzf "$ARCHIVE" -C "$INSTALL_DIR" --strip-components=0
fi
rm -rf "$TMPDIR"

# Make executable
chmod +x "$INSTALL_DIR/gitea233-cli" 2>/dev/null || true

# Add to PATH if needed
if ! echo "$PATH" | grep -q "$INSTALL_DIR"; then
    SHELL_RC=""
    [ -f "$HOME/.bashrc" ] && SHELL_RC="$HOME/.bashrc"
    [ -f "$HOME/.zshrc" ] && SHELL_RC="$HOME/.zshrc"

    if [ -n "$SHELL_RC" ]; then
        echo "export PATH=\"$INSTALL_DIR:\$PATH\"" >> "$SHELL_RC"
        export PATH="$INSTALL_DIR:$PATH"
        ok "Added $INSTALL_DIR to PATH (source $SHELL_RC or restart terminal)"
    fi
fi

# Verify
if command -v gitea233-cli &>/dev/null; then
    ok "Installed: $(command -v gitea233-cli)"
    gitea233-cli system version
else
    ok "Installed: $INSTALL_DIR/gitea233-cli"
fi

echo ""
info "Quick setup:"
info '  export GITEA_SERVER="https://gitea.neko233.com"'
info '  export GITEA_TOKEN="your-token-here"'
info '  export JENKINS_URL="http://192.168.110.42:8080"'
info '  export JENKINS_USER="root"'
info '  export JENKINS_PASS="your-password"'
echo ""
info "Usage: gitea233-cli --help"
