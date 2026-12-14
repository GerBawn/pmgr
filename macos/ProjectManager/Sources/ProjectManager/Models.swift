import Foundation

struct ProjectDTO: Codable, Identifiable {
    var id: String
    var name: String
    var path: String
    var source: String
    var services: [ServiceDTO]
}

struct ServiceDTO: Codable, Identifiable {
    var projectId: String
    var projectName: String
    var projectPath: String
    var service: String
    var source: String
    var command: String
    var stopCmd: String
    var reloadCmd: String
    var port: Int
    var autostart: Bool
    var single: Bool
    var status: StatusDTO

    var id: String { projectId + "/" + service }
}

struct StatusDTO: Codable {
    var kind: String
    var pid: Int
    var port: Int
    var portPID: Int
    var managedBy: String
    var message: String
    var autostart: Bool
}

extension StatusDTO {
    var zh: String {
        switch kind {
        case "running": return "运行中"
        case "stopped": return "已停止"
        case "crashed": return "异常"
        case "port_occupied": return "端口被占用"
        case "port_not_listening": return "端口未监听"
        default: return "未知"
        }
    }
}
