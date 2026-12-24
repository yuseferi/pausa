cask "ruhzeit" do
  version "2.3.0"

  on_arm do
    sha256 "d4e15e89ee2081c6a2d418c2828688431faeb48889ecdeb509b30cea534a1208"
    url "https://github.com/yuseferi/ruhzeit/releases/download/v#{version}/ruhzeit-#{version}-arm64-macos.zip"
  end

  on_intel do
    sha256 "d136a670829d019dc4918407f928589f985a786e764c112a0b59e0c462154299"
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
