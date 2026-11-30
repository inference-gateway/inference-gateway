#!/bin/bash
set -e

VERSION="${VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"
REPO="inference-gateway/inference-gateway"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info() {
    echo -e "${GREEN}==>${NC} $1"
}

warn() {
    echo -e "${YELLOW}Warning:${NC} $1"
}

error() {
    echo -e "${RED}Error:${NC} $1" >&2
    exit 1
}

detect_os() {
    case "$(uname -s)" in
        Linux*)     echo "Linux";;
        Darwin*)    echo "Darwin";;
        *)          error "Unsupported operating system: $(uname -s)";;
    esac
}

detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64)   echo "x86_64";;
        aarch64|arm64)  echo "arm64";;
        armv7l)         echo "armv7";;
        *)              error "Unsupported architecture: $(uname -m)";;
    esac
}

CHECKSUMS_FILE="checksums.txt"
SIGSTORE_BUNDLE="checksums.txt.sigstore.json"
CERT_IDENTITY_REGEXP="^https://github\.com/${REPO}/\.github/workflows/release\.yml@"
CERT_OIDC_ISSUER="https://token.actions.githubusercontent.com"

fetch_release_json() {
    local version="$1"
    local release_url="https://api.github.com/repos/${REPO}/releases/tags/${version}"
    if [ "$version" = "latest" ]; then
        release_url="https://api.github.com/repos/${REPO}/releases/latest"
    fi
    curl -fsSL "$release_url" || error "Failed to fetch release information from ${release_url}"
}

asset_url() {
    local release_json="$1"
    local name="$2"
    if command -v jq >/dev/null 2>&1; then
        echo "$release_json" | jq -r --arg name "$name" '.assets[] | select(.name == $name) | .browser_download_url' | head -1
        return
    fi
    echo "$release_json" | grep -o "\"browser_download_url\": *\"[^\"]*/${name}\"" | head -1 | sed 's/"browser_download_url": *"\(.*\)"/\1/'
}

require_asset_url() {
    local url
    url=$(asset_url "$1" "$2")
    [ -n "$url" ] || error "Could not find asset $2 in the release"
    echo "$url"
}

download() {
    curl -fsSL -o "$2" "$1" || error "Failed to download $1"
}

sha256_check() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum -c -
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 -c -
    else
        error "Neither sha256sum nor shasum is installed - cannot verify the download"
    fi
}

verify_signature() {
    local dir="$1"
    local release_json="$2"
    if ! command -v cosign >/dev/null 2>&1; then
        warn "cosign is not installed - skipping signature verification of ${CHECKSUMS_FILE}. Install cosign (https://docs.sigstore.dev) to verify release provenance."
        return
    fi
    info "Verifying ${CHECKSUMS_FILE} signature with cosign..."
    local bundle_url
    bundle_url=$(require_asset_url "$release_json" "$SIGSTORE_BUNDLE")
    download "$bundle_url" "${dir}/${SIGSTORE_BUNDLE}"
    cosign verify-blob \
        --bundle "${dir}/${SIGSTORE_BUNDLE}" \
        --certificate-identity-regexp "$CERT_IDENTITY_REGEXP" \
        --certificate-oidc-issuer "$CERT_OIDC_ISSUER" \
        "${dir}/${CHECKSUMS_FILE}" >/dev/null || error "Signature verification of ${CHECKSUMS_FILE} failed - refusing to install"
}

verify_checksum() {
    local dir="$1"
    local asset_name="$2"
    local entry
    entry=$(awk -v name="$asset_name" '$2 == name || $2 == ("*" name) { print; exit }' "${dir}/${CHECKSUMS_FILE}")
    [ -n "$entry" ] || error "No checksum entry for ${asset_name} in ${CHECKSUMS_FILE} - refusing to install"
    info "Verifying sha256 checksum of ${asset_name}..."
    (cd "$dir" && echo "$entry" | sha256_check >/dev/null) || error "Checksum mismatch for ${asset_name} - refusing to install"
}

main() {
    info "Installing Inference Gateway..."

    local os arch
    os=$(detect_os)
    arch=$(detect_arch)

    info "Detected platform: ${os}/${arch}"

    info "Fetching release information..."
    local release_json
    release_json=$(fetch_release_json "$VERSION")

    local asset_name="inference-gateway_${os}_${arch}.tar.gz"
    local download_url
    download_url=$(asset_url "$release_json" "$asset_name")
    [ -n "$download_url" ] || error "Could not find binary for ${os}/${arch} in release ${VERSION}"
    local checksums_url
    checksums_url=$(require_asset_url "$release_json" "$CHECKSUMS_FILE")

    tmp_dir=$(mktemp -d)
    trap 'rm -rf "$tmp_dir"' EXIT

    info "Downloading from: $download_url"
    download "$download_url" "${tmp_dir}/${asset_name}"
    download "$checksums_url" "${tmp_dir}/${CHECKSUMS_FILE}"

    verify_signature "$tmp_dir" "$release_json"
    verify_checksum "$tmp_dir" "$asset_name"

    local archive_path="${tmp_dir}/${asset_name}"
    info "Extracting binary..."
    tar -xzf "$archive_path" -C "$tmp_dir"

    local binary_path
    binary_path=$(find "$tmp_dir" -name "inference-gateway" -type f | head -1)

    if [ -z "$binary_path" ]; then
        error "Binary not found in archive"
    fi

    chmod +x "$binary_path"

    info "Installing to ${INSTALL_DIR}..."

    if [ -w "$INSTALL_DIR" ]; then
        mv "$binary_path" "${INSTALL_DIR}/inference-gateway"
    else
        warn "Need sudo permissions to install to ${INSTALL_DIR}"
        sudo mv "$binary_path" "${INSTALL_DIR}/inference-gateway"
    fi

    if [ -f "${INSTALL_DIR}/inference-gateway" ]; then
        local installed_version
        installed_version=$("${INSTALL_DIR}/inference-gateway" --version 2>/dev/null || echo "unknown")
        info "✓ Successfully installed inference-gateway"
        info "Version: $installed_version"
        info "Location: ${INSTALL_DIR}/inference-gateway"
    else
        error "Installation failed - binary not found at ${INSTALL_DIR}/inference-gateway"
    fi
}

usage() {
    cat <<EOF
Usage: install.sh [OPTIONS]

Install the inference-gateway binary from GitHub releases.

Options:
    VERSION=<version>       Specify version to install (default: latest)
    INSTALL_DIR=<path>      Installation directory (default: /usr/local/bin)

Examples:
    # Install latest version to /usr/local/bin
    curl -fsSL https://raw.githubusercontent.com/inference-gateway/inference-gateway/main/install.sh | bash

    # Install specific version
    curl -fsSL https://raw.githubusercontent.com/inference-gateway/inference-gateway/main/install.sh | VERSION=v1.2.3 bash

    # Install to custom directory
    curl -fsSL https://raw.githubusercontent.com/inference-gateway/inference-gateway/main/install.sh | INSTALL_DIR=~/.local/bin bash

    # Install to current directory
    curl -fsSL https://raw.githubusercontent.com/inference-gateway/inference-gateway/main/install.sh | INSTALL_DIR=. bash

EOF
}

if [ "$1" = "-h" ] || [ "$1" = "--help" ]; then
    usage
    exit 0
fi

main
