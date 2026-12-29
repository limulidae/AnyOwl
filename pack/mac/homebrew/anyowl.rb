# pack/mac/homebrew/make.sh fills in what stands in {braces}.
cask "anyowl" do
  version "{version}"
  sha256 "{sha256}"

  url "https://github.com/limulidae/AnyOwl/releases/download/v#{version}/AnyOwl-Mac.zip"
  name "AnyOwl"
  desc "Lets any app use the AI you already have"
  homepage "https://github.com/limulidae/AnyOwl"

  depends_on macos: ">= :monterey"

  # The same as a double click: AnyOwl goes to its place, starts, and starts again when you sign in.
  installer script: {
    executable: "Install AnyOwl.app/Contents/MacOS/anyowl",
    args:       ["--quiet"],
  }

  # It may be gone already: AnyOwl can also be removed on its own page.
  uninstall script: {
    executable: "/bin/sh",
    args:       ["-c", 'owl="$HOME/.local/bin/anyowl"; if [ -x "$owl" ]; then "$owl" uninstall; fi'],
  }

  zap trash: "~/.anyowl"

  caveats "AnyOwl is running. Open it from your applications."
end
