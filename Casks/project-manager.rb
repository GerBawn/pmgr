cask "project-manager" do
  version "0.1.1"
  sha256 "571c14cfa7c7ec09a556c283c457441983874bdfd92d2bc8469117d68d7bb69f"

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
