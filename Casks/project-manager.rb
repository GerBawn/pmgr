cask "project-manager" do
  version "0.1.1"
  # Replace :no_check with the zip sha256 after publishing v#{version}:
  #   shasum -a 256 ProjectManager-#{version}-macos.zip
  sha256 :no_check

  url "https://github.com/GerBawn/pmgr/releases/download/v#{version}/ProjectManager-#{version}-macos.zip"
  name "Project Manager"
  name "项目管理"
  desc "Menu bar app and CLI to start, stop, and watch local projects"
  homepage "https://github.com/GerBawn/pmgr"

  depends_on macos: ">= :ventura"

  app "ProjectManager.app"
  binary "#{appdir}/ProjectManager.app/Contents/Resources/pmgr", target: "pmgr"

  zap trash: [
    "~/.pmgr",
  ]
end
