import SwiftUI

struct MenuPanelView: View {
    @EnvironmentObject var store: ProjectStore

    var body: some View {
        VStack(spacing: 0) {
            header
            Divider()
            ScrollView {
                LazyVStack(spacing: 8) {
                    ForEach(store.projects) { project in
                        ProjectCard(project: project)
                    }
                }
                .padding(.horizontal, 8)
                .padding(.vertical, 8)
            }
            .frame(maxHeight: 420)
            Divider()
            footer
        }
        .background(Color(nsColor: .windowBackgroundColor))
    }

    private var header: some View {
        HStack(alignment: .top) {
            VStack(alignment: .leading, spacing: 2) {
                Text("项目")
                    .font(.system(size: 14, weight: .semibold))
                Text("\(store.projects.count)个项目，\(store.runningCount)个服务运行中")
                    .font(.system(size: 11))
                    .foregroundStyle(.secondary)
            }
            Spacer()
            Button("添加目录") { store.addDirectory() }
                .buttonStyle(.borderedProminent)
                .controlSize(.small)
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
    }

    private var footer: some View {
        HStack {
            Button("退出") { store.quitApp() }
                .buttonStyle(.plain)
                .foregroundStyle(.primary)
            Text("退出只关闭这个应用")
                .font(.system(size: 11))
                .foregroundStyle(.secondary)
            Spacer()
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
    }
}

struct ProjectCard: View {
    @EnvironmentObject var store: ProjectStore
    let project: ProjectDTO

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if project.services.count <= 1 {
                if let svc = project.services.first {
                    ServiceRow(service: svc, title: project.name, showPath: true)
                } else {
                    Text(project.name)
                        .padding(10)
                }
            } else {
                HStack {
                    VStack(alignment: .leading, spacing: 1) {
                        Text(project.name)
                            .font(.system(size: 13, weight: .semibold))
                        Text(shortPath(project.path))
                            .font(.system(size: 11))
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                    Button("全部启动") { store.start(project: project.id, service: nil) }
                        .buttonStyle(.bordered)
                        .controlSize(.mini)
                    Button("全部停止") { store.stop(project: project.id, service: nil) }
                        .buttonStyle(.bordered)
                        .controlSize(.mini)
                }
                .padding(.horizontal, 10)
                .padding(.top, 9)
                .padding(.bottom, 4)

                ForEach(project.services) { svc in
                    Divider().padding(.leading, 10)
                    ServiceRow(service: svc, title: svc.service, showPath: false)
                }
            }
        }
        .background(RoundedRectangle(cornerRadius: 10).fill(Color(nsColor: .controlBackgroundColor)))
        .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.black.opacity(0.05)))
    }

    private func shortPath(_ path: String) -> String {
        let home = FileManager.default.homeDirectoryForCurrentUser.path
        if path.hasPrefix(home) {
            return "~" + path.dropFirst(home.count)
        }
        return path
    }
}

struct ServiceRow: View {
    @EnvironmentObject var store: ProjectStore
    let service: ServiceDTO
    let title: String
    let showPath: Bool

    var body: some View {
        HStack(alignment: .center, spacing: 8) {
            StatusDot(kind: service.status.kind)
            VStack(alignment: .leading, spacing: 1) {
                Text(title)
                    .font(.system(size: 13, weight: showPath ? .semibold : .regular))
                HStack(spacing: 6) {
                    Text(service.status.zh)
                    if service.port > 0 {
                        Text("· \(service.port)")
                    }
                    if service.source.contains("pm2") || service.source == "ecosystem" {
                        Text("· 来自 PM2")
                    }
                }
                .font(.system(size: 11))
                .foregroundStyle(.secondary)
            }
            Spacer()
            Toggle("", isOn: Binding(
                get: { service.autostart },
                set: { store.setAutostart(project: service.projectId, service: service.service, on: $0) }
            ))
            .labelsHidden()
            .toggleStyle(.switch)
            .controlSize(.mini)
            .help("自动启动")

            actionButtons
        }
        .padding(.horizontal, 10)
        .padding(.vertical, 8)
    }

    @ViewBuilder
    private var actionButtons: some View {
        if service.status.kind == "running" || service.status.kind == "port_not_listening" || (service.status.kind == "port_occupied" && service.status.pid > 0) {
            Button("停止") { store.stop(project: service.projectId, service: service.service) }
                .buttonStyle(.bordered)
                .controlSize(.mini)
            Button("重启") { store.restart(project: service.projectId, service: service.service) }
                .buttonStyle(.bordered)
                .controlSize(.mini)
        } else {
            Button("启动") { store.start(project: service.projectId, service: service.service) }
                .buttonStyle(.borderedProminent)
                .controlSize(.mini)
        }
    }
}

struct StatusDot: View {
    let kind: String
    var body: some View {
        Circle()
            .fill(color)
            .frame(width: 8, height: 8)
    }
    private var color: Color {
        switch kind {
        case "running": return Color(red: 0.2, green: 0.78, blue: 0.35)
        case "crashed": return Color(red: 1.0, green: 0.27, blue: 0.23)
        case "port_occupied": return Color(red: 1.0, green: 0.58, blue: 0.0)
        case "port_not_listening": return Color(red: 0.20, green: 0.48, blue: 0.96)
        default: return Color(white: 0.7)
        }
    }
}
