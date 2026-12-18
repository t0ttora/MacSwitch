import Foundation
import Darwin

struct ClientStatus: Equatable {
    enum State: Equatable {
        case searching
        case connecting
        case connected
        case disconnected
    }

    var state: State
    var detail: String
}

final class NetworkClient {
    static let defaultPort: UInt16 = 47321
    private let manualHostKey = "manualHost"

    private let injector: EventInjector
    private var onStatus: ((ClientStatus) -> Void)?
    private var onModeChange: ((Bool) -> Void)?

    private let lock = NSLock()
    private var manualHost: String?
    private var activeFD: Int32 = -1
    private var generation: UInt64 = 0
    private var stopped = false

    init(injector: EventInjector) {
        self.injector = injector
        let saved = UserDefaults.standard.string(forKey: manualHostKey)?.trimmingCharacters(in: .whitespacesAndNewlines)
        if let s = saved, !s.isEmpty {
            manualHost = s
        }
    }

    func start() {
        let thread = Thread { [weak self] in self?.runLoop() }
        thread.qualityOfService = .userInteractive
        thread.start()
    }

    func setCallbacks(status: @escaping (ClientStatus) -> Void, mode: @escaping (Bool) -> Void) {
        lock.lock()
        onStatus = status
        onModeChange = mode
        lock.unlock()
    }

    var manualHostValue: String? {
        lock.lock()
        defer { lock.unlock() }
        return manualHost
    }

    func setManualHost(_ host: String?) {
        let trimmed = host?.trimmingCharacters(in: .whitespacesAndNewlines)
        let value: String? = (trimmed?.isEmpty ?? true) ? nil : trimmed
        if let v = value {
            UserDefaults.standard.set(v, forKey: manualHostKey)
        } else {
            UserDefaults.standard.removeObject(forKey: manualHostKey)
        }

        var fd: Int32 = -1
        lock.lock()
        manualHost = value
        generation &+= 1
        fd = activeFD
        activeFD = -1
        lock.unlock()

        if fd >= 0 {
            shutdown(fd, SHUT_RDWR)
            close(fd)
        }
    }

    func stop() {
        var fd: Int32 = -1
        lock.lock()
        stopped = true
        generation &+= 1
        fd = activeFD
        activeFD = -1
        lock.unlock()
        if fd >= 0 {
            shutdown(fd, SHUT_RDWR)
            close(fd)
        }
    }

    private func emitStatus(_ status: ClientStatus) {
        DispatchQueue.main.async { [weak self] in
            self?.onStatus?(status)
        }
    }

    private func emitMode(_ active: Bool) {
        DispatchQueue.main.async { [weak self] in
            self?.onModeChange?(active)
        }
    }

    private func snapshot() -> (stopped: Bool, generation: UInt64, host: String?) {
        lock.lock()
        defer { lock.unlock() }
        return (stopped, generation, manualHost)
    }

    private func isStillCurrent(generation gen: UInt64) -> Bool {
        lock.lock()
        defer { lock.unlock() }
        return !stopped && generation == gen
    }

    private func activate(fd: Int32, generation gen: UInt64) -> Bool {
        lock.lock()
        if stopped || generation != gen {
            lock.unlock()
            close(fd)
            return false
        }
        activeFD = fd
        lock.unlock()
        return true
    }

    private func deactivate(fd: Int32) {
        lock.lock()
        if activeFD == fd {
            activeFD = -1
            lock.unlock()
            close(fd)
        } else {
            lock.unlock()
        }
    }

    // MARK: - Worker loop

    private func runLoop() {
        while true {
            let snap = snapshot()
            if snap.stopped { return }

            var target: (host: String, port: UInt16, name: String)?
            if let manual = snap.host, !manual.isEmpty {
                target = parseHost(manual)
            } else {
                emitStatus(ClientStatus(state: .searching, detail: "Windows aranıyor..."))
                target = discover(timeout: 1.4, port: Self.defaultPort, generation: snap.generation)
            }

            guard let t = target else {
                usleep(300_000)
                continue
            }
            if !isStillCurrent(generation: snap.generation) { continue }

            emitStatus(ClientStatus(state: .connecting, detail: "Bağlanıyor: \(t.host)"))
            guard let fd = connectTCP(host: t.host, port: t.port, timeout: 3.0) else {
                emitStatus(ClientStatus(state: .disconnected, detail: "Bağlanamadı: \(t.host)"))
                usleep(700_000)
                continue
            }
            if !activate(fd: fd, generation: snap.generation) { continue }

            handleConnection(fd: fd, host: t.host, generation: snap.generation)
            deactivate(fd: fd)
            injector.releaseAll()
            emitMode(false)

            if isStillCurrent(generation: snap.generation) {
                emitStatus(ClientStatus(state: .disconnected, detail: "Bağlantı kesildi — yeniden deneniyor..."))
            }
            usleep(700_000)
        }
    }

    private func parseHost(_ raw: String) -> (host: String, port: UInt16, name: String) {
        let s = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        let colons = s.filter { $0 == ":" }.count
        if colons == 1, let idx = s.lastIndex(of: ":") {
            let host = String(s[..<idx])
            let portStr = String(s[s.index(after: idx)...])
            let port = UInt16(portStr) ?? Self.defaultPort
            if !host.isEmpty {
                return (host, port, host)
            }
        }
        return (s, Self.defaultPort, s)
    }

    // MARK: - Discovery (UDP broadcast)

    private func broadcastTargets() -> [in_addr] {
        var result: [in_addr] = []
        var ifaddr: UnsafeMutablePointer<ifaddrs>?
        if getifaddrs(&ifaddr) == 0, let first = ifaddr {
            var ptr: UnsafeMutablePointer<ifaddrs>? = first
            while let p = ptr {
                let flags = Int32(p.pointee.ifa_flags)
                if (flags & IFF_UP) != 0, (flags & IFF_BROADCAST) != 0,
                   let addr = p.pointee.ifa_addr, addr.pointee.sa_family == UInt8(AF_INET),
                   let dst = p.pointee.ifa_dstaddr {
                    let sin = dst.withMemoryRebound(to: sockaddr_in.self, capacity: 1) { $0.pointee }
                    result.append(sin.sin_addr)
                }
                ptr = p.pointee.ifa_next
            }
            freeifaddrs(ifaddr)
        }
        result.append(in_addr(s_addr: UInt32.max))
        return result
    }

    private func discover(timeout: TimeInterval, port: UInt16, generation gen: UInt64) -> (host: String, port: UInt16, name: String)? {
        let fd = socket(AF_INET, SOCK_DGRAM, 0)
        if fd < 0 { return nil }
        defer { close(fd) }

        var yes: Int32 = 1
        setsockopt(fd, SOL_SOCKET, SO_BROADCAST, &yes, socklen_t(MemoryLayout<Int32>.size))

        var base = sockaddr_in()
        base.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
        base.sin_family = sa_family_t(AF_INET)
        base.sin_port = port.bigEndian

        let msg = Array("MACSWITCH/1 DISCOVER\n".utf8)
        for target in broadcastTargets() {
            var addr = base
            addr.sin_addr = target
            _ = withUnsafePointer(to: &addr) { ptr in
                ptr.withMemoryRebound(to: sockaddr.self, capacity: 1) { sa in
                    msg.withUnsafeBytes { raw in
                        sendto(fd, raw.baseAddress, msg.count, 0, sa, socklen_t(MemoryLayout<sockaddr_in>.size))
                    }
                }
            }
        }

        let deadline = Date().addingTimeInterval(timeout)
        while true {
            if !isStillCurrent(generation: gen) { return nil }
            let remaining = deadline.timeIntervalSinceNow
            if remaining <= 0 { return nil }
            var pfd = pollfd(fd: fd, events: Int16(POLLIN), revents: 0)
            let pr = poll(&pfd, 1, Int32(max(1, min(remaining * 1000, 1500))))
            if pr <= 0 {
                if pr < 0 && errno == EINTR { continue }
                return nil
            }
            var buf = [UInt8](repeating: 0, count: 512)
            var from = sockaddr_in()
            var fromLen = socklen_t(MemoryLayout<sockaddr_in>.size)
            var n: ssize_t = 0
            let bufSize = buf.count
            withUnsafeMutablePointer(to: &from) { ptr in
                ptr.withMemoryRebound(to: sockaddr.self, capacity: 1) { sa in
                    buf.withUnsafeMutableBytes { raw in
                        n = recvfrom(fd, raw.baseAddress, bufSize, 0, sa, &fromLen)
                    }
                }
            }
            if n <= 0 { continue }
            let text = String(decoding: buf[0..<Int(n)], as: UTF8.self).trimmingCharacters(in: .whitespacesAndNewlines)
            let parts = text.split(separator: " ", omittingEmptySubsequences: true).map(String.init)
            if parts.count >= 3, parts[0] == "MACSWITCH/1", let p = UInt16(parts[2]) {
                let ip = String(cString: inet_ntoa(from.sin_addr))
                return (ip, p, parts[1])
            }
        }
    }

    // MARK: - TCP

    private func connectTCP(host: String, port: UInt16, timeout: TimeInterval) -> Int32? {
        let fd = socket(AF_INET, SOCK_STREAM, 0)
        if fd < 0 { return nil }

        var addr = sockaddr_in()
        addr.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
        addr.sin_family = sa_family_t(AF_INET)
        addr.sin_port = port.bigEndian
        let conv = host.withCString { inet_pton(AF_INET, $0, &addr.sin_addr) }
        if conv != 1 {
            close(fd)
            return nil
        }

        let oldFlags = fcntl(fd, F_GETFL, 0)
        _ = fcntl(fd, F_SETFL, oldFlags | O_NONBLOCK)

        let rc = withUnsafePointer(to: &addr) { ptr in
            ptr.withMemoryRebound(to: sockaddr.self, capacity: 1) { sa in
                connect(fd, sa, socklen_t(MemoryLayout<sockaddr_in>.size))
            }
        }
        if rc != 0 {
            if errno != EINPROGRESS {
                close(fd)
                return nil
            }
            var pfd = pollfd(fd: fd, events: Int16(POLLOUT), revents: 0)
            let pr = poll(&pfd, 1, Int32(timeout * 1000))
            if pr <= 0 {
                close(fd)
                return nil
            }
            var soErr: Int32 = 0
            var len = socklen_t(MemoryLayout<Int32>.size)
            if getsockopt(fd, SOL_SOCKET, SO_ERROR, &soErr, &len) != 0 || soErr != 0 {
                close(fd)
                return nil
            }
        }
        _ = fcntl(fd, F_SETFL, oldFlags)

        var yes: Int32 = 1
        let intSize = socklen_t(MemoryLayout<Int32>.size)
        setsockopt(fd, SOL_SOCKET, SO_NOSIGPIPE, &yes, intSize)
        setsockopt(fd, IPPROTO_TCP, TCP_NODELAY, &yes, intSize)
        setsockopt(fd, SOL_SOCKET, SO_KEEPALIVE, &yes, intSize)
        var idle: Int32 = 5
        setsockopt(fd, IPPROTO_TCP, TCP_KEEPALIVE, &idle, intSize)
        var count: Int32 = 3
        setsockopt(fd, IPPROTO_TCP, TCP_KEEPCNT, &count, intSize)
        var interval: Int32 = 2
        setsockopt(fd, IPPROTO_TCP, TCP_KEEPINTVL, &interval, intSize)

        return fd
    }

    private func sendAll(fd: Int32, text: String) -> Bool {
        let data = Array(text.utf8)
        var sent = 0
        while sent < data.count {
            let n = data.withUnsafeBytes { raw in
                send(fd, raw.baseAddress!.advanced(by: sent), data.count - sent, 0)
            }
            if n > 0 {
                sent += n
            } else if n < 0 && errno == EINTR {
                continue
            } else {
                return false
            }
        }
        return true
    }

    private func recvExact(fd: Int32, count: Int) -> [UInt8]? {
        if count == 0 { return [] }
        var data = [UInt8](repeating: 0, count: count)
        var got = 0
        while got < count {
            let n = data.withUnsafeMutableBytes { raw in
                recv(fd, raw.baseAddress!.advanced(by: got), count - got, 0)
            }
            if n > 0 {
                got += n
            } else if n < 0 && errno == EINTR {
                continue
            } else {
                return nil
            }
        }
        return data
    }

    private func readLine(fd: Int32, timeout: TimeInterval) -> String? {
        var bytes: [UInt8] = []
        let deadline = Date().addingTimeInterval(timeout)
        while bytes.count < 512 {
            let remaining = deadline.timeIntervalSinceNow
            if remaining <= 0 { return nil }
            var pfd = pollfd(fd: fd, events: Int16(POLLIN), revents: 0)
            let pr = poll(&pfd, 1, Int32(max(1, remaining * 1000)))
            if pr <= 0 {
                if pr < 0 && errno == EINTR { continue }
                return nil
            }
            var b: UInt8 = 0
            let n = recv(fd, &b, 1, 0)
            if n == 1 {
                if b == 0x0A {
                    return String(decoding: bytes, as: UTF8.self)
                }
                bytes.append(b)
            } else if n < 0 && errno == EINTR {
                continue
            } else {
                return nil
            }
        }
        return nil
    }

    private func handleConnection(fd: Int32, host: String, generation gen: UInt64) {
        guard sendAll(fd: fd, text: "MACSWITCH/1 HELLO Mac\n") else { return }
        guard let line = readLine(fd: fd, timeout: 4.0) else { return }
        let parts = line.trimmingCharacters(in: .whitespacesAndNewlines)
            .split(separator: " ", omittingEmptySubsequences: true).map(String.init)
        guard parts.count >= 3, parts[0] == "MACSWITCH/1", parts[1] == "OK" else { return }

        let serverName = parts[2...].joined(separator: " ")
        emitStatus(ClientStatus(state: .connected, detail: "Bağlı: \(serverName) (\(host))"))

        while isStillCurrent(generation: gen) {
            guard let first = recvExact(fd: fd, count: 1) else { break }
            let typ = first[0]
            let restLen: Int
            switch typ {
            case 1: restLen = 2
            case 2: restLen = 4
            case 3: restLen = 2
            case 4: restLen = 3
            case 5: restLen = 0
            case 6: restLen = 1
            default: return
            }

            var payload: [UInt8] = []
            if restLen > 0 {
                guard let p = recvExact(fd: fd, count: restLen) else { break }
                payload = p
            }

            switch typ {
            case 1:
                let flags = payload[0]
                let down = (flags & 1) != 0
                let extended = (flags & 2) != 0
                injector.key(scancode: payload[1], extended: extended, down: down)
            case 2:
                let dx = Int32(Int16(bitPattern: UInt16(payload[0]) | (UInt16(payload[1]) << 8)))
                let dy = Int32(Int16(bitPattern: UInt16(payload[2]) | (UInt16(payload[3]) << 8)))
                injector.move(dx: dx, dy: dy)
            case 3:
                injector.button(Int(payload[0]), down: payload[1] != 0)
            case 4:
                let delta = Int16(bitPattern: UInt16(payload[0]) | (UInt16(payload[1]) << 8))
                injector.wheel(delta: delta, horizontal: payload[2] != 0)
            case 5:
                injector.releaseAll()
            case 6:
                let active = payload[0] != 0
                if !active {
                    injector.releaseAll()
                }
                emitMode(active)
            default:
                break
            }
        }
    }
}
