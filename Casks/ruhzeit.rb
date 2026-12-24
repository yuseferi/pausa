cask "ruhzeit" do
  version "2.5.1"

  on_arm do
    sha256 "baef56eca44b2dc900ab5eb25d1c1deea326af6ba399aa54907a9c42ad31dc6f"
    url "https://github.com/yuseferi/ruhzeit/releases/download/v#{version}/ruhzeit-#{version}-arm64-macos.zip"
  end

  on_intel do
    sha256 "3ef61081654a0a96979f8a5a2f188958364011378fab3e97ad37a5d6cf7c0bfa"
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
