import SwiftUI
import AppKit

struct MenuBarIcon: View {
    var body: some View {
        // Template image: rounded square with 3 status dots + lines
        Image(nsImage: MenuBarIconImage.template)
            .renderingMode(.template)
            .frame(width: 18, height: 18)
    }
}

enum MenuBarIconImage {
    static var template: NSImage {
        let size = NSSize(width: 18, height: 18)
        let img = NSImage(size: size, flipped: false) { rect in
            let inset = rect.insetBy(dx: 1.5, dy: 1.5)
            let path = NSBezierPath(roundedRect: inset, xRadius: 3, yRadius: 3)
            NSColor.black.setStroke()
            path.lineWidth = 1.2
            path.stroke()

            let rows: [CGFloat] = [5.2, 9.0, 12.8]
            for y in rows {
                let dot = NSBezierPath(ovalIn: NSRect(x: 4.2, y: y - 1.1, width: 2.2, height: 2.2))
                NSColor.black.setFill()
                dot.fill()
                let line = NSBezierPath()
                line.move(to: NSPoint(x: 7.6, y: y))
                line.line(to: NSPoint(x: 13.8, y: y))
                line.lineWidth = 1.1
                NSColor.black.setStroke()
                line.stroke()
            }
            return true
        }
        img.isTemplate = true
        return img
    }
}
