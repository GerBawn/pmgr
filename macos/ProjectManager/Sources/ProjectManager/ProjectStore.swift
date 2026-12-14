import Foundation
import Combine
import AppKit

@MainActor
final class ProjectStore: ObservableObject {
    @Published var projects: [ProjectDTO] = []
    @Published var errorMessage: String?
    @Published var busy = false

    private var timer: Timer?
    private var watchTask: Process?

    var runningCount: Int {
        projects.flatMap(\.services).filter { $0.status.kind == "running" }.count
    }

    init() {
        refresh()
        timer = Timer.scheduledTimer(withTimeInterval: 2.0, repeats: true) { [weak self] _ in
            Task { @MainActor in self?.refresh() }
        }
        bootAutostart()
        startWatch()
    }

    func refresh() {
        do {
            projects = try PmgrClient.listJSON()
            errorMessage = nil
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func addDirectory() {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.allowsMultipleSelection = false
        panel.prompt = "添加"
        guard panel.runModal() == .OK, let url = panel.url else { return }
        busy = true
        defer { busy = false }
        do {
            _ = try PmgrClient.run(["add", url.path])
            refresh()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func start(project: String, service: String?) {
        action(["start", target(project, service)])
    }

    func stop(project: String, service: String?) {
        action(["stop", target(project, service)])
    }

    func restart(project: String, service: String?) {
        action(["restart", target(project, service)])
    }

    func setAutostart(project: String, service: String, on: Bool) {
        action(["autostart", "\(project)/\(service)", on ? "on" : "off"])
    }

    func quitApp() {
        // Only quit menu bar app; leave managed processes running.
        watchTask?.terminate()
        NSApp.terminate(nil)
    }

    private func target(_ project: String, _ service: String?) -> String {
        if let service, !service.isEmpty {
            return "\(project)/\(service)"
        }
        return project
    }

    private func action(_ args: [String]) {
        busy = true
        defer { busy = false }
        do {
            _ = try PmgrClient.run(args)
            refresh()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    private func bootAutostart() {
        DispatchQueue.global().async {
            _ = try? PmgrClient.run(["boot"])
            DispatchQueue.main.async { self.refresh() }
        }
    }

    private func startWatch() {
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: PmgrClient.binaryPath)
        proc.arguments = ["watch"]
        proc.standardOutput = Pipe()
        proc.standardError = Pipe()
        do {
            try proc.run()
            watchTask = proc
        } catch {
            // watch is best-effort
        }
    }
}
