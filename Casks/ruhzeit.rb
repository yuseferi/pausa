cask "ruhzeit" do
  version "2.5.0"

  on_arm do
    sha256 "2a6a5fd8579189d15d98391d9d0c215af6e717a60760a5aee9ca239506a0cf8b"
    url "https://github.com/yuseferi/ruhzeit/releases/download/v#{version}/ruhzeit-#{version}-arm64-macos.zip"
  end

  on_intel do
    sha256 "483d1a551357522c81a20959b32e1e286d1aa478dd83ca4498b6c371c5b45ad9"
    url "https://github.com/yuseferi/ruhzeit/releases/download/v#{version}/ruhzeit-#{version}-amd64-macos.zip"
  end

  name "Ruhzeit"
  desc "Native-feeling macOS break reminder with fullscreen-space overlays"
  homepage "https://yuseferi.github.io/ruhzeit/"

  app "ruhzeit.app"

  # Ruhzeit is distributed unsigned (no paid Apple Developer
  # account), so a downloaded bundle carries the
  # com.apple.quarantine attribute and macOS refuses the first
  # launch. Strip it so plain `brew install` works.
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
