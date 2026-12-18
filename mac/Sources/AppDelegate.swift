import AppKit
import ApplicationServices
import ServiceManagement

final class AppDelegate: NSObject, NSApplicationDelegate, NSMenuDelegate {
    private var statusItem: NSStatusItem!
    private let injector = EventInjector()
    private var network: NetworkClient!

    private var status = ClientStatus(state: .searching, detail: "Windows aranıyor...")
    private var macActive = false
    private var trusted = false
    private var permissionTimer: Timer?
    private var promptedPermission = false

    private let sensitivityOptions: [Double] = [0.5, 0.75, 1.0, 1.25, 1.5, 2.0]
    private let sensitivityKey = "sensitivity"
    private let windowsScrollKey = "windowsScroll"

    func applicationDidFinishLaunching(_ notification: Notification) {
        NSApp.setActivationPolicy(.accessory)

        let savedSensitivity = UserDefaults.standard.double(forKey: sensitivityKey)
        if savedSensitivity > 0 {
            injector.sensitivity = CGFloat(savedSensitivity)
        }
        if UserDefaults.standard.object(forKey: windowsScrollKey) != nil {
            injector.invertScroll = UserDefaults.standard.bool(forKey: windowsScrollKey)
        }

        statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        if let button = statusItem.button {
            button.imagePosition = .imageLeading
            button.imageHugsTitle = true
        }

        let menu = NSMenu()
        menu.delegate = self
        menu.autoenablesItems = false
        statusItem.menu = menu

        trusted = EventInjector.isTrusted(prompt: false)
        Log.write("launch: trusted=\(trusted)")

        network = NetworkClient(injector: injector)
        network.setCallbacks(
            status: { [weak self] newStatus in
                guard let self = self else { return }
                if self.status != newStatus {
                    Log.write("status: \(newStatus.detail)")
                }
                self.status = newStatus
                if self.status.state != .connected && self.macActive {
                    self.macActive = false
                    self.injector.releaseAll()
                }
                self.refreshStatusItem()
            },
            mode: { [weak self] active in
                guard let self = self else { return }
                if self.macActive != active {
                    Log.write("mode -> \(active ? "mac" : "windows")")
                }
                self.macActive = active
                if !active {
                    self.injector.releaseAll()
                }
                self.refreshStatusItem()
            }
        )
        network.start()

        refreshStatusItem()

        permissionTimer = Timer.scheduledTimer(withTimeInterval: 1.0, repeats: true) { [weak self] _ in
            self?.checkPermission()
        }

        if !trusted && !promptedPermission {
            promptedPermission = true
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.4) { [weak self] in
                let result = EventInjector.isTrusted(prompt: true)
                self?.trusted = result
                self?.refreshStatusItem()
                Log.write("accessibility prompt result: \(result)")
            }
        }
    }

    func applicationWillTerminate(_ notification: Notification) {
        permissionTimer?.invalidate()
        network?.stop()
        Log.write("terminate")
    }

    private func checkPermission() {
        let nowTrusted = EventInjector.isTrusted(prompt: false)
        if nowTrusted != trusted {
            trusted = nowTrusted
            Log.write("trusted -> \(trusted)")
            refreshStatusItem()
        }
    }

    private func refreshStatusItem() {
        guard let button = statusItem.button else { return }
        let image = NSImage(systemSymbolName: "arrow.left.arrow.right", accessibilityDescription: "MacSwitch")
        let config = NSImage.SymbolConfiguration(pointSize: 14, weight: .regular)
        button.image = image?.withSymbolConfiguration(config)
        button.image?.isTemplate = true
        button.title = macActive ? " Mac" : ""

        var tip = "MacSwitch — \(status.detail)"
        if macActive {
            tip = "MacSwitch — Mac modu (harici klavye/fare burada)"
        }
        if !trusted {
            tip += " · Erişilebilirlik izni gerekli"
        }
        button.toolTip = tip
    }

    // MARK: - Menu

    func menuNeedsUpdate(_ menu: NSMenu) {
        menu.removeAllItems()

        let header = NSMenuItem(title: headerTitle(), action: nil, keyEquivalent: "")
        header.isEnabled = false
        menu.addItem(header)

        if status.state == .connected {
            let detail = NSMenuItem(title: status.detail, action: nil, keyEquivalent: "")
            detail.isEnabled = false
            menu.addItem(detail)
        }

        if !trusted {
            menu.addItem(NSMenuItem.separator())
            let warn = makeItem("⚠︎ Erişilebilirlik izni gerekli — Ayarları Aç...", #selector(openAccessibility))
            menu.addItem(warn)
        }

        menu.addItem(NSMenuItem.separator())
        menu.addItem(makeItem(macActive ? "Windows'a Dön (yeniden bağlan)" : "Yeniden Bağlan", #selector(reconnect)))

        if let manual = network.manualHostValue {
            menu.addItem(makeItem("Otomatik Bul (şu an: \(manual))", #selector(autoDiscover)))
        } else {
            menu.addItem(makeItem("Windows IP'si Gir...", #selector(enterManualIP)))
        }

        menu.addItem(NSMenuItem.separator())

        let speedItem = NSMenuItem(title: "Fare Hızı", action: nil, keyEquivalent: "")
        let speedMenu = NSMenu()
        let currentSens = Double(injector.sensitivity)
        for value in sensitivityOptions {
            var number = String(format: "%.2f", value)
            while number.hasSuffix("0") { number.removeLast() }
            if number.hasSuffix(".") { number.removeLast() }
            let title = number + "x"
            let item = NSMenuItem(title: title, action: #selector(setSensitivity(_:)), keyEquivalent: "")
            item.target = self
            item.representedObject = NSNumber(value: value)
            item.state = abs(currentSens - value) < 0.001 ? .on : .off
            speedMenu.addItem(item)
        }
        speedItem.submenu = speedMenu
        menu.addItem(speedItem)

        let scrollItem = makeItem("Windows Tarzı Kaydırma", #selector(toggleWindowsScroll))
        scrollItem.state = injector.invertScroll ? .on : .off
        menu.addItem(scrollItem)

        let startupTitle = startupItemTitle()
        let startupItem = makeItem(startupTitle, #selector(toggleStartup))
        if SMAppService.mainApp.status == .enabled {
            startupItem.state = .on
        }
        menu.addItem(startupItem)

        menu.addItem(makeItem("Günlüğü Aç", #selector(openLog)))

        menu.addItem(NSMenuItem.separator())
        menu.addItem(makeItem("Çıkış", #selector(quit)))
    }

    private func makeItem(_ title: String, _ action: Selector) -> NSMenuItem {
        let item = NSMenuItem(title: title, action: action, keyEquivalent: "")
        item.target = self
        item.isEnabled = true
        return item
    }

    private func headerTitle() -> String {
        switch status.state {
        case .connected:
            return macActive ? "Mac modu aktif — harici klavye/fare burada" : "Bağlı — Windows modu"
        case .searching:
            return "Windows aranıyor..."
        case .connecting:
            return status.detail
        case .disconnected:
            return "Bağlı değil — yeniden deneniyor..."
        }
    }

    private func startupItemTitle() -> String {
        switch SMAppService.mainApp.status {
        case .enabled:
            return "Girişte Başlat"
        case .requiresApproval:
            return "Girişte Başlat (onay bekliyor)"
        default:
            return "Girişte Başlat"
        }
    }

    // MARK: - Actions

    @objc private func openAccessibility() {
        Log.write("opening accessibility settings")
        EventInjector.openAccessibilitySettings()
    }

    @objc private func reconnect() {
        Log.write("manual reconnect")
        network.setManualHost(network.manualHostValue)
    }

    @objc private func autoDiscover() {
        Log.write("switching to auto discovery")
        network.setManualHost(nil)
    }

    @objc private func enterManualIP() {
        NSApp.activate(ignoringOtherApps: true)
        let alert = NSAlert()
        alert.messageText = "Windows Bilgisayarının IP Adresi"
        alert.informativeText = "Aynı ağdaki Windows bilgisayarının IP adresini yaz (isteğe bağlı :port). Boş bırakırsan otomatik keşif kullanılır."
        alert.addButton(withTitle: "Bağlan")
        alert.addButton(withTitle: "Otomatik Bul")
        alert.addButton(withTitle: "İptal")

        let field = NSTextField(frame: NSRect(x: 0, y: 0, width: 260, height: 24))
        field.stringValue = network.manualHostValue ?? ""
        field.placeholderString = "192.168.1.25"
        alert.accessoryView = field
        alert.window.initialFirstResponder = field

        let response = alert.runModal()
        switch response {
        case .alertFirstButtonReturn:
            let value = field.stringValue.trimmingCharacters(in: .whitespacesAndNewlines)
            Log.write("manual host set: \(value.isEmpty ? "(auto)" : value)")
            network.setManualHost(value.isEmpty ? nil : value)
        case .alertSecondButtonReturn:
            Log.write("switching to auto discovery")
            network.setManualHost(nil)
        default:
            break
        }
    }

    @objc private func setSensitivity(_ sender: NSMenuItem) {
        guard let number = sender.representedObject as? NSNumber else { return }
        let value = number.doubleValue
        injector.sensitivity = CGFloat(value)
        UserDefaults.standard.set(value, forKey: sensitivityKey)
        Log.write("sensitivity -> \(value)")
    }

    @objc private func toggleWindowsScroll() {
        let value = !injector.invertScroll
        injector.invertScroll = value
        UserDefaults.standard.set(value, forKey: windowsScrollKey)
        Log.write("windows-style scroll -> \(value)")
    }

    @objc private func toggleStartup() {
        let service = SMAppService.mainApp
        do {
            if service.status == .enabled || service.status == .requiresApproval {
                try service.unregister()
                Log.write("login item unregistered")
            } else {
                try service.register()
                Log.write("login item registered")
            }
        } catch {
            Log.write("login item error: \(error.localizedDescription)")
            showInfoAlert(
                title: "Girişte Başlat ayarlanamadı",
                text: "Uygulamayı /Applications klasörüne taşıdıktan sonra tekrar dene.\n\n\(error.localizedDescription)"
            )
        }
    }

    @objc private func openLog() {
        NSWorkspace.shared.open(Log.url)
    }

    @objc private func quit() {
        NSApp.terminate(nil)
    }

    private func showInfoAlert(title: String, text: String) {
        NSApp.activate(ignoringOtherApps: true)
        let alert = NSAlert()
        alert.messageText = title
        alert.informativeText = text
        alert.addButton(withTitle: "Tamam")
        alert.runModal()
    }
}
