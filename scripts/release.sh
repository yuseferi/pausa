#!/usr/bin/env bash

# Local release helper for Ruhzeit.
#
# What it does:
#   1. Builds both macOS architectures with Wails
#   2. Packages each .app bundle into a zip
#   3. Rewrites Casks/ruhzeit.rb with the new version and checksums
#   4. Prints the exact next manual steps (commit, tag, push, verify release)
#
# What it does NOT do automatically:
#   - commit version bumps
#   - create the GitHub release
#
# Signing/notarization is opt-in: set SIGN_NOTARIZE=1 and provide either
# NOTARY_KEY_PATH/NOTARY_KEY_ID[/NOTARY_ISSUER] or
# APPLE_ID/APPLE_APP_PASSWORD/APPLE_TEAM_ID. The Developer ID Application
# certificate must already be in your login keychain (or pass IDENTITY).
#
# Those steps are intentionally left explicit so you can inspect the assets,
# checksums, and cask diff before publishing.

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

if ! command -v wails >/dev/null 2>&1; then
  echo "error: wails CLI not found in PATH" >&2
  exit 1
fi

echo "==> Preparing Ruhzeit release ${TAG}"
echo

echo "==> Building frontend"
(cd frontend && npm install >/dev/null && npm run build)

rm -rf dist
mkdir -p dist

build_and_zip() {
  local platform="$1"
  local suffix="$2"

  echo
  echo "==> Building ${platform}"
  wails build -platform "${platform}" \
    -ldflags "-X ruhzeit/internal/version.Version=${VERSION}"

  local zip="dist/ruhzeit-${VERSION}-${suffix}.zip"
  if [[ "${SIGN_NOTARIZE:-0}" == "1" ]]; then
    echo "==> Signing, notarizing and packaging ${zip}"
    scripts/sign-notarize.sh build/bin/ruhzeit.app "$zip"
  else
    echo "==> Packaging ${zip} (unsigned)"
    ditto -c -k --keepParent build/bin/ruhzeit.app "$zip"
  fi
}

build_and_zip "darwin/arm64" "arm64-macos"
build_and_zip "darwin/amd64" "amd64-macos"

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
