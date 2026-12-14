import SwiftUI
import AppKit
import ServiceManagement

@main
struct ProjectManagerApp: App {
    @StateObject private var store = ProjectStore()

    var body: some Scene {
        MenuBarExtra {
            MenuPanelView()
                .environmentObject(store)
                .frame(width: 392, height: 520)
        } label: {
            MenuBarIcon()
        }
        .menuBarExtraStyle(.window)

        // Hidden settings window unused; keep for future
        Settings {
            EmptyView()
        }
    }

    init() {
        // Register login item when possible (macOS 13+)
        if #available(macOS 13.0, *) {
            try? SMAppService.mainApp.register()
        }
    }
}
