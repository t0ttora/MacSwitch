import CoreGraphics

enum KeyMap {
    // Windows set-1 scan code -> macOS virtual key code (ANSI physical positions).
    // Characters are produced by the active macOS keyboard layout (e.g. Turkish Q).
    private static let normal: [Int: Int] = [
        0x01: 53, // Esc
        0x02: 18, 0x03: 19, 0x04: 20, 0x05: 21, 0x06: 23, 0x07: 22, 0x08: 26, 0x09: 28, 0x0A: 25, 0x0B: 29,
        0x0C: 27, 0x0D: 24, // - =
        0x0E: 51, 0x0F: 48, // Backspace Tab
        0x10: 12, 0x11: 13, 0x12: 14, 0x13: 15, 0x14: 17, 0x15: 16, 0x16: 32, 0x17: 34, 0x18: 31, 0x19: 35,
        0x1A: 33, 0x1B: 30, // [ ]
        0x1C: 36, 0x1D: 59, // Return LeftControl
        0x1E: 0, 0x1F: 1, 0x20: 2, 0x21: 3, 0x22: 5, 0x23: 4, 0x24: 38, 0x25: 40, 0x26: 37,
        0x27: 41, 0x28: 39, 0x29: 50, // ; ' `
        0x2A: 56, 0x2B: 42, // LeftShift backslash
        0x2C: 6, 0x2D: 7, 0x2E: 8, 0x2F: 9, 0x30: 11, 0x31: 45, 0x32: 46,
        0x33: 43, 0x34: 47, 0x35: 44, // , . /
        0x36: 60, 0x37: 67, 0x38: 58, 0x39: 49, 0x3A: 57, // RightShift keypad* LeftAlt Space CapsLock
        0x3B: 122, 0x3C: 120, 0x3D: 99, 0x3E: 118, 0x3F: 96, 0x40: 97, 0x41: 98, 0x42: 100, 0x43: 101, 0x44: 109, // F1..F10
        0x47: 89, 0x48: 91, 0x49: 92, 0x4A: 78, // keypad 7 8 9 -
        0x4B: 86, 0x4C: 87, 0x4D: 88, 0x4E: 69, // keypad 4 5 6 +
        0x4F: 83, 0x50: 84, 0x51: 85, 0x52: 82, 0x53: 65, // keypad 1 2 3 0 .
        0x56: 10, // ISO extra key (left of Z)
        0x57: 103, 0x58: 111, // F11 F12
    ]

    private static let extended: [Int: Int] = [
        0x1C: 76, // keypad Enter
        0x1D: 62, // RightControl
        0x35: 75, // keypad /
        0x38: 61, // RightOption
        0x47: 115, 0x48: 126, 0x49: 116, // Home Up PageUp
        0x4B: 123, 0x4D: 124, // Left Right
        0x4F: 119, 0x50: 125, 0x51: 121, // End Down PageDown
        0x52: 114, 0x53: 117, // Insert/Help ForwardDelete
        0x5B: 55, 0x5C: 54, // Left/Right Windows key -> Command
    ]

    static func macKeycode(scancode: UInt8, extended: Bool) -> Int? {
        let key = Int(scancode)
        if extended {
            return KeyMap.extended[key]
        }
        return normal[key]
    }

    static func modifierFlag(for keycode: Int) -> CGEventFlags? {
        switch keycode {
        case 55, 54:
            return .maskCommand
        case 56, 60:
            return .maskShift
        case 58, 61:
            return .maskAlternate
        case 59, 62:
            return .maskControl
        default:
            return nil
        }
    }
}
