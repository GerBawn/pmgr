import Foundation

enum PmgrClient {
    static var binaryPath: String {
        if let env = ProcessInfo.processInfo.environment["PMGR_BIN"], !env.isEmpty {
            return env
        }
        let bundled = Bundle.main.bundleURL
            .appendingPathComponent("Contents/Resources/pmgr")
            .path
        if FileManager.default.isExecutableFile(atPath: bundled) {
            return bundled
        }
        let home = FileManager.default.homeDirectoryForCurrentUser
        let local = home.appendingPathComponent("person_code/pmgr/bin/pmgr").path
        if FileManager.default.isExecutableFile(atPath: local) {
            return local
        }
        return "pmgr"
    }

    @discardableResult
    static func run(_ args: [String]) throws -> String {
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: binaryPath)
        proc.arguments = args
        let out = Pipe()
        let err = Pipe()
        proc.standardOutput = out
        proc.standardError = err
        try proc.run()
        proc.waitUntilExit()
        let data = out.fileHandleForReading.readDataToEndOfFile()
        let errData = err.fileHandleForReading.readDataToEndOfFile()
        if proc.terminationStatus != 0 {
            let msg = String(data: errData, encoding: .utf8) ?? "pmgr failed"
            throw NSError(domain: "pmgr", code: Int(proc.terminationStatus), userInfo: [NSLocalizedDescriptionKey: msg])
        }
        return String(data: data, encoding: .utf8) ?? ""
    }

    static func listJSON() throws -> [ProjectDTO] {
        let raw = try run(["json"])
        let data = Data(raw.utf8)
        let decoder = JSONDecoder()
        // Go exports exported fields with capital letters by default
        return try decoder.decode([ProjectDTO].self, from: data)
    }
}
