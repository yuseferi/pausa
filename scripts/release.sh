#!/usr/bin/env bash

# Local release helper for Ruhzeit.
#
# What it does:
#   1. Generates Wails v3 bindings and builds the frontend
#   2. Builds both macOS architectures with Go + the Wails v3 runtime
#   3. Packages each .app bundle into a zip
#   4. Rewrites Casks/ruhzeit.rb with the new version and checksums
#   5. Prints the exact next manual steps (commit, tag, push, verify release)
#
# What it does NOT do automatically:
#   - commit version bumps
#   - create the GitHub release
#
# Signing/notarization is opt-in: set SIGN_NOTARIZE=1 and provide either
# NOTARY_KEY_PATH/NOTARY_KEY_ID[/NOTARY_ISSUER] or
# APPLE_ID/APPLE_APP_PASSWORD/APPLE_TEAM_ID. The Developer ID Application
# certificate must already be in your login keychain (or pass IDENTITY).

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ $# -ne 1 ]]; then
  echo "usage: scripts/release.sh <version>" >&2
  echo "example: scripts/release.sh 1.0.2" >&2
  exit 1
fi

VERSION="$1"
TAG="v${VERSION}"

if ! command -v wails3 >/dev/null 2>&1; then
  echo "error: wails3 CLI not found in PATH (install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0)" >&2
  exit 1
fi

echo "==> Preparing Ruhzeit release ${TAG}"
echo

echo "==> Generating bindings and building frontend"
mkdir -p frontend/dist
wails3 generate bindings -clean -time-type=string -d frontend/bindings >/dev/null
(cd frontend && npm ci --no-audit --no-fund >/dev/null 2>&1 || npm install --no-audit --no-fund >/dev/null && npm run build >/dev/null)
wails3 generate icons -input build/appicon.png -macfilename build/darwin/icons.icns \
  -windowsfilename build/windows/icon.ico -linuxoutputdir build/linux/icons >/dev/null 2>&1 || true

rm -rf dist build/bin
mkdir -p dist build/bin

build_and_zip() {
  local goarch="$1"
  local suffix="$2"

  echo
  echo "==> Building darwin/${goarch}"
  GOOS=darwin GOARCH="${goarch}" CGO_ENABLED=1 go build \
    -tags production -trimpath -buildvcs=false \
    -ldflags="-w -s -X ruhzeit/internal/version.Version=${VERSION}" \
    -o build/bin/ruhzeit .
  scripts/package-macos.sh "${VERSION}" >/dev/null

  local zip="dist/ruhzeit-${VERSION}-${suffix}.zip"
  if [[ "${SIGN_NOTARIZE:-0}" == "1" ]]; then
    echo "==> Signing, notarizing and packaging ${zip}"
    scripts/sign-notarize.sh build/bin/ruhzeit.app "$zip"
  else
    echo "==> Packaging ${zip} (unsigned)"
    ditto -c -k --keepParent build/bin/ruhzeit.app "$zip"
  fi
}

build_and_zip "arm64" "arm64-macos"
build_and_zip "amd64" "amd64-macos"

echo
echo "==> Checksums"
ARM_SHA=$(shasum -a 256 "dist/ruhzeit-${VERSION}-arm64-macos.zip" | awk '{print $1}')
AMD_SHA=$(shasum -a 256 "dist/ruhzeit-${VERSION}-amd64-macos.zip" | awk '{print $1}')

echo "arm64: ${ARM_SHA}"
echo "amd64: ${AMD_SHA}"

echo
echo "==> Updating Casks/ruhzeit.rb"
cat > Casks/ruhzeit.rb <<EOF
cask "ruhzeit" do
  version "${VERSION}"

  on_arm do
    sha256 "${ARM_SHA}"
    url "https://github.com/yuseferi/ruhzeit/releases/download/v#{version}/ruhzeit-#{version}-arm64-macos.zip"
  end

  on_intel do
    sha256 "${AMD_SHA}"
    url "https://github.com/yuseferi/ruhzeit/releases/download/v#{version}/ruhzeit-#{version}-amd64-macos.zip"
  end

  name "Ruhzeit"
  desc "Native-feeling macOS break reminder with fullscreen-space overlays"
  homepage "https://yuseferi.github.io/ruhzeit/"

  app "ruhzeit.app"

  # Ruhzeit is distributed unsigned (no paid Apple Developer
  # account), so a downloaded bundle carries the
  # com.apple.quarantine attribute and macOS refuses the first
  # launch. Strip it so plain \`brew install\` works.
  postflight_steps do
    run "/usr/bin/xattr",
        args:         ["-dr", "com.apple.quarantine", "{{appdir}}/ruhzeit.app"],
        must_succeed: true
  end

  zap trash: [
    "~/Library/Application Support/Ruhzeit",
    "~/Library/Logs/Ruhzeit",
  ]
end
EOF

echo "Updated Casks/ruhzeit.rb to version ${VERSION}."

cat <<EOF

==> Next steps

1. Review the cask diff:

   git diff -- Casks/ruhzeit.rb

2. Upload the two zip assets to a GitHub release named ${TAG}

   dist/ruhzeit-${VERSION}-arm64-macos.zip
   dist/ruhzeit-${VERSION}-amd64-macos.zip

3. Commit the version/cask changes

4. Tag and push:

   git tag ${TAG}
   git push origin main
   git push origin ${TAG}

If your GitHub Actions release workflow is enabled, pushing the tag will also
build and upload matching assets automatically.

EOF
