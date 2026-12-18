import Foundation
import AppKit
import CoreGraphics
import ApplicationServices

final class EventInjector {
    private let source: CGEventSource?
    private let lock = NSLock()

    private var flags: CGEventFlags = []
    private var pressedKeys = Set<Int>()
    private var buttonDown: [Int: Bool] = [:]
    private var upClickState: [Int: Int] = [:]
    private var clickCount = 0
    private var lastClickButton = 0
    private var lastClickTime = 0.0
    private var lastClickPos = CGPoint.zero
    private var _sensitivity: CGFloat = 0.75
    private var _invertScroll = true

    init() {
        source = CGEventSource(stateID: .hidSystemState)
    }

    var sensitivity: CGFloat {
        get {
            lock.lock()
            defer { lock.unlock() }
            return _sensitivity
        }
        set {
            lock.lock()
            _sensitivity = newValue
            lock.unlock()
        }
    }

    /// When true, wheel away scrolls toward the top of the document, matching Windows.
    var invertScroll: Bool {
        get {
            lock.lock()
            defer { lock.unlock() }
            return _invertScroll
        }
        set {
            lock.lock()
            _invertScroll = newValue
            lock.unlock()
        }
    }

    static func isTrusted(prompt: Bool) -> Bool {
        if prompt {
            let opts = [kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String: true] as CFDictionary
            return AXIsProcessTrustedWithOptions(opts)
        }
        return AXIsProcessTrusted()
    }

    static func openAccessibilitySettings() {
        if let url = URL(string: "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility") {
            NSWorkspace.shared.open(url)
        }
    }

    // MARK: - Keyboard

    private func currentEventFlags() -> CGEventFlags {
        var f = flags
        if CGEventSource.flagsState(.combinedSessionState).contains(.maskAlphaShift) {
            f.insert(.maskAlphaShift)
        }
        return f
    }

    func key(scancode: UInt8, extended: Bool, down: Bool) {
        lock.lock()
        defer { lock.unlock() }

        guard let code = KeyMap.macKeycode(scancode: scancode, extended: extended) else { return }

        if let modifier = KeyMap.modifierFlag(for: code) {
            if down {
                flags.insert(modifier)
            } else {
                flags.remove(modifier)
            }
        }
        if down {
            pressedKeys.insert(code)
        } else {
            pressedKeys.remove(code)
        }

        guard let event = CGEvent(keyboardEventSource: source, virtualKey: CGKeyCode(code), keyDown: down) else { return }
        event.flags = currentEventFlags()
        event.post(tap: .cghidEventTap)
    }

    // MARK: - Mouse

    private func currentPosition() -> CGPoint {
        return CGEvent(source: nil)?.location ?? .zero
    }

    private func mouseInfo(_ button: Int) -> (down: CGEventType, up: CGEventType, drag: CGEventType, cg: CGMouseButton) {
        switch button {
        case 1:
            return (.leftMouseDown, .leftMouseUp, .leftMouseDragged, .left)
        case 2:
            return (.rightMouseDown, .rightMouseUp, .rightMouseDragged, .right)
        case 3:
            return (.otherMouseDown, .otherMouseUp, .otherMouseDragged, .center)
        default:
            let cg = CGMouseButton(rawValue: UInt32(max(0, button - 1))) ?? .center
            return (.otherMouseDown, .otherMouseUp, .otherMouseDragged, cg)
        }
    }

    func move(dx: Int32, dy: Int32) {
        lock.lock()
        defer { lock.unlock() }

        let pos = currentPosition()
        let newPos = CGPoint(x: pos.x + CGFloat(dx) * _sensitivity,
                             y: pos.y + CGFloat(dy) * _sensitivity)

        var type: CGEventType = .mouseMoved
        var button = 0
        if buttonDown[1] == true {
            type = .leftMouseDragged
            button = 1
        } else if buttonDown[2] == true {
            type = .rightMouseDragged
            button = 2
        } else if let b = (3...5).first(where: { buttonDown[$0] == true }) {
            type = .otherMouseDragged
            button = b
        }

        let info = mouseInfo(button)
        guard let event = CGEvent(mouseEventSource: source,
                                  mouseType: type,
                                  mouseCursorPosition: newPos,
                                  mouseButton: button == 0 ? .left : info.cg) else { return }
        event.flags = currentEventFlags()
        if button >= 3 {
            event.setIntegerValueField(.mouseEventButtonNumber, value: Int64(button - 1))
        }
        event.setIntegerValueField(.mouseEventDeltaX, value: Int64(dx))
        event.setIntegerValueField(.mouseEventDeltaY, value: Int64(dy))
        event.post(tap: .cghidEventTap)
    }

    func button(_ button: Int, down: Bool) {
        guard (1...5).contains(button) else { return }

        lock.lock()
        defer { lock.unlock() }

        let info = mouseInfo(button)
        let pos = currentPosition()

        if down {
            if buttonDown[button] == true { return }
            buttonDown[button] = true

            let now = ProcessInfo.processInfo.systemUptime
            let closeInTime = (now - lastClickTime) < 0.45
            let closeInSpace = hypot(pos.x - lastClickPos.x, pos.y - lastClickPos.y) < 6
            if button == lastClickButton && closeInTime && closeInSpace {
                clickCount += 1
            } else {
                clickCount = 1
                lastClickButton = button
                lastClickPos = pos
            }
            lastClickTime = now
            upClickState[button] = clickCount

            guard let event = CGEvent(mouseEventSource: source,
                                      mouseType: info.down,
                                      mouseCursorPosition: pos,
                                      mouseButton: info.cg) else { return }
            event.flags = currentEventFlags()
            event.setIntegerValueField(.mouseEventClickState, value: Int64(clickCount))
            event.setIntegerValueField(.mouseEventButtonNumber, value: Int64(button - 1))
            event.post(tap: .cghidEventTap)
        } else {
            if buttonDown[button] != true { return }
            buttonDown[button] = false
            let state = upClickState[button] ?? 1

            guard let event = CGEvent(mouseEventSource: source,
                                      mouseType: info.up,
                                      mouseCursorPosition: pos,
                                      mouseButton: info.cg) else { return }
            event.flags = currentEventFlags()
            event.setIntegerValueField(.mouseEventClickState, value: Int64(state))
            event.setIntegerValueField(.mouseEventButtonNumber, value: Int64(button - 1))
            event.post(tap: .cghidEventTap)
        }
    }

    func wheel(delta: Int16, horizontal: Bool) {
        lock.lock()
        defer { lock.unlock() }

        let value = Int32(delta)
        let event: CGEvent?
        if horizontal {
            // Windows HWHEEL: positive = scroll right.
            let amount = _invertScroll ? value : -value
            event = CGEvent(scrollWheelEvent2Source: source, units: .pixel, wheelCount: 2,
                            wheel1: 0, wheel2: amount, wheel3: 0)
        } else {
            let amount = _invertScroll ? -value : value
            event = CGEvent(scrollWheelEvent2Source: source, units: .pixel, wheelCount: 1,
                            wheel1: amount, wheel2: 0, wheel3: 0)
        }
        event?.location = currentPosition()
        event?.flags = flags
        event?.post(tap: .cghidEventTap)
    }

    // MARK: - Release all held keys/buttons

    func releaseAll() {
        lock.lock()
        defer { lock.unlock() }

        let keys = pressedKeys.sorted()
        for code in keys {
            if let modifier = KeyMap.modifierFlag(for: code) {
                flags.remove(modifier)
            }
            if let event = CGEvent(keyboardEventSource: source, virtualKey: CGKeyCode(code), keyDown: false) {
                event.flags = flags
                event.post(tap: .cghidEventTap)
            }
        }
        pressedKeys.removeAll()

        let pos = currentPosition()
        for button in 1...5 where buttonDown[button] == true {
            let info = mouseInfo(button)
            if let event = CGEvent(mouseEventSource: source,
                                   mouseType: info.up,
                                   mouseCursorPosition: pos,
                                   mouseButton: info.cg) {
                event.flags = flags
                event.setIntegerValueField(.mouseEventButtonNumber, value: Int64(button - 1))
                event.post(tap: .cghidEventTap)
            }
            buttonDown[button] = false
        }

        flags = []
        clickCount = 0
        lastClickButton = 0
    }
}
