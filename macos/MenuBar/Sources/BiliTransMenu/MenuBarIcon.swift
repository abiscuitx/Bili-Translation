import AppKit

@MainActor
enum MenuBarIcon {
    static func make() -> NSImage {
        let size = NSSize(width: 20, height: 19)
        let image = NSImage(size: size, flipped: true) { _ in
            NSColor.black.setFill()
            NSColor.black.setStroke()

            let antenna = NSBezierPath()
            antenna.move(to: NSPoint(x: 6.5, y: 1.75))
            antenna.line(to: NSPoint(x: 10, y: 5.5))
            antenna.line(to: NSPoint(x: 13.5, y: 1.75))
            antenna.lineWidth = 1.8
            antenna.lineCapStyle = .round
            antenna.lineJoinStyle = .round
            antenna.stroke()

            let screen = NSBezierPath(
                roundedRect: NSRect(x: 1, y: 5, width: 18, height: 13),
                xRadius: 3.5, yRadius: 3.5
            )
            screen.appendOval(in: NSRect(x: 5, y: 6.5, width: 10, height: 10))
            screen.windingRule = .evenOdd
            screen.fill()

            let globe = NSBezierPath(ovalIn: NSRect(x: 7.7, y: 6.75, width: 4.6, height: 9.5))
            globe.move(to: NSPoint(x: 5, y: 11.5))
            globe.line(to: NSPoint(x: 15, y: 11.5))
            globe.lineWidth = 1.1
            globe.stroke()
            return true
        }
        image.isTemplate = true
        image.accessibilityDescription = "BiliTrans"
        return image
    }
}
