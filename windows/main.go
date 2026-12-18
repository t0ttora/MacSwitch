//go:build windows

package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	trayMsg         = WM_APP + 1
	wmUpdateUI      = WM_APP + 2
	wmNotify        = WM_APP + 3
	wmCaptureDone   = WM_APP + 4
	trayIconID      = 1
	notifyTimeoutMS = 4000
	captureTimerID  = 1
)

// Notification codes
const (
	notifyMacMode = iota + 1
	notifyWindowsMode
	notifyNoClient
	notifyConnected
	notifyDisconnected
	notifyPortError
	notifyStartupError
	notifyStarted
)

// Menu command IDs
const (
	idStatus     = 1000
	idToggle     = 1001
	idStartup    = 1020
	idOpenLog    = 1021
	idShowWindow = 1022
	idQuit       = 1099

	// Main window controls
	idUiTitle        = 2000
	idUiSubtitle     = 2001
	idUiStatus       = 2002
	idUiToggle       = 2003
	idUiHotkeyValue  = 2004
	idUiHotkeyBtn    = 2005
	idUiLayoutValue  = 2006
	idUiLayoutDesc   = 2007
	idUiLayoutBtn    = 2008
	idUiStartupValue = 2009
	idUiStartupBtn   = 2010
	idUiHint         = 2011
	idUiOpenLog      = 2012
	idUiQuit         = 2013
)

var (
	hwndMain          uintptr
	hInstance         uintptr
	hTrayIcon         uintptr
	hKbHook           uintptr
	hMouseHook        uintptr
	mutexHandle       uintptr
	wndProcCB         uintptr
	kbHookCB          uintptr
	mouseHookCB       uintptr
	trayAdded         bool
	taskbarCreatedMsg uint32
	rawBuf            []byte
	logFile           *os.File
	hwndTitle         uintptr
	hwndSubtitle      uintptr
	hwndStatus        uintptr
	hwndToggle        uintptr
	hwndHotkeyVal     uintptr
	hwndHotkeyBtn     uintptr
	hwndLayoutVal     uintptr
	hwndLayoutDesc    uintptr
	hwndLayoutBtn     uintptr
	hwndStartupVal    uintptr
	hwndStartupBtn    uintptr
	hwndHint          uintptr
	uiNotice          string

	fontTitle    uintptr
	fontBody     uintptr
	fontBodyBold uintptr
	fontButton   uintptr
	fontSmall    uintptr

	modeMac         atomic.Bool
	clientConnected atomic.Bool
	hotkeyDown      atomic.Bool
	hotkeyVK        atomic.Uint32
	hotkeyMods      atomic.Uint32
	pressedMods     atomic.Uint32
	startupEnabled  atomic.Bool

	captureActive atomic.Bool
	captureMods   atomic.Uint32
	capturedVK    atomic.Uint32
	capturedMods  atomic.Uint32

	clientMu   sync.Mutex
	clientConn net.Conn
	clientName string
	cfg        config
)

func main() {
	runtime.LockOSThread()

	initLogging()
	defer closeLogging()

	if !acquireOrReplaceInstance() {
		log.Printf("another instance is still running; exiting")
		return
	}

	cfg = loadConfig()
	hotkeyVK.Store(cfg.HotkeyVK)
	hotkeyMods.Store(cfg.HotkeyMods)
	log.Printf("%s %s starting (hotkey=%s, layout=%s, tcp=%d, udp=%d)",
		appName, appVersion, hotkeyConfigLabel(cfg.HotkeyVK, cfg.HotkeyMods), cfg.Layout, cfg.TCPPort, cfg.UDPPort)

	hInstance, _, _ = procGetModuleHandleW.Call(0)

	classNamePtr, _ := syscall.UTF16PtrFromString("MacSwitchMainWindow")
	titlePtr, _ := syscall.UTF16PtrFromString(appName)

	wndProcCB = syscall.NewCallback(wndProc)
	var wc WNDCLASSEXW
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	wc.style = 0x0003 // CS_VREDRAW | CS_HREDRAW
	wc.lpfnWndProc = wndProcCB
	wc.hInstance = hInstance
	wc.hIcon = loadAppIcon()
	wc.hIconSm = wc.hIcon
	wc.hCursor, _, _ = procLoadCursorW.Call(0, 32512)
	wc.hbrBackground = COLOR_WINDOW + 1
	wc.lpszClassName = classNamePtr

	atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(&wc)
	runtime.KeepAlive(classNamePtr)
	if atom == 0 {
		log.Printf("RegisterClassExW failed: %v", regErr)
		return
	}

	created, _, createErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(classNamePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		uintptr(WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX),
		uintptr(CW_USEDEFAULT), uintptr(CW_USEDEFAULT), 536, 482,
		0, 0, hInstance, 0,
	)
	runtime.KeepAlive(classNamePtr)
	runtime.KeepAlive(titlePtr)
	if created == 0 {
		log.Printf("CreateWindowExW failed: %v", createErr)
		return
	}
	hwndMain = created
	createMainControls(hwndMain)

	taskbarPtr, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	r, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(taskbarPtr)))
	runtime.KeepAlive(taskbarPtr)
	taskbarCreatedMsg = uint32(r)

	// Raw mouse input is used for relative deltas and buttons while the low-level
	// mouse hook suppresses legacy mouse input in Mac mode.
	rid := RAWINPUTDEVICE{
		usUsagePage: 0x01,
		usUsage:     0x02,
		dwFlags:     RIDEV_INPUTSINK,
		hwndTarget:  hwndMain,
	}
	r, _, rawErr := procRegisterRawInputDevices.Call(uintptr(unsafe.Pointer(&rid)), 1, uintptr(unsafe.Sizeof(rid)))
	runtime.KeepAlive(&rid)
	if r == 0 {
		log.Printf("RegisterRawInputDevices failed: %v", rawErr)
	}

	kbHookCB = syscall.NewCallback(keyboardHook)
	mouseHookCB = syscall.NewCallback(mouseHook)
	kbH, _, kbErr := procSetWindowsHookExW.Call(WH_KEYBOARD_LL, kbHookCB, hInstance, 0)
	hKbHook = kbH
	if kbH == 0 {
		log.Printf("keyboard hook failed: %v", kbErr)
	}
	msH, _, msErr := procSetWindowsHookExW.Call(WH_MOUSE_LL, mouseHookCB, hInstance, 0)
	hMouseHook = msH
	if msH == 0 {
		log.Printf("mouse hook failed: %v", msErr)
	}

	// Modifier+key hotkeys are registered with Windows so that the modifier
	// keys are consumed cleanly and never stick in the foreground app.
	if !configureHotkey(cfg.HotkeyVK, cfg.HotkeyMods, false) {
		log.Printf("hotkey registration failed at startup: %s", hotkeyConfigLabel(cfg.HotkeyVK, cfg.HotkeyMods))
		uiNotice = "Kayıtlı kısayol kullanılamıyor; farklı bir kısayol seç."
	}

	queryStartup()
	addTray()

	minimized := false
	for _, arg := range os.Args[1:] {
		if strings.EqualFold(arg, "--minimized") {
			minimized = true
		}
	}
	if minimized {
		procShowWindow.Call(hwndMain, SW_SHOWMINNOACTIVE)
	} else {
		procShowWindow.Call(hwndMain, SW_SHOWNORMAL)
	}
	procUpdateWindow.Call(hwndMain)
	updateUI()

	if err := startNetwork(cfg.TCPPort, cfg.UDPPort); err != nil {
		log.Printf("network start failed: %v", err)
		postUI(wmNotify, notifyPortError)
	}
	postUI(wmNotify, notifyStarted)

	var msg MSG
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	log.Printf("shutting down")
	removeTray()
	if hKbHook != 0 {
		procUnhookWindowsHookEx.Call(hKbHook)
	}
	if hMouseHook != 0 {
		procUnhookWindowsHookEx.Call(hMouseHook)
	}
	clientMu.Lock()
	if clientConn != nil {
		clientConn.Close()
		clientConn = nil
	}
	clientMu.Unlock()
	if mutexHandle != 0 {
		procCloseHandle.Call(mutexHandle)
		mutexHandle = 0
	}
}

func acquireSingleInstance() bool {
	namePtr, _ := syscall.UTF16PtrFromString(`Local\MacSwitch_SingleInstance`)
	h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(namePtr)))
	runtime.KeepAlive(namePtr)
	if h == 0 {
		return true
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 183 { // ERROR_ALREADY_EXISTS
		procCloseHandle.Call(h)
		return false
	}
	mutexHandle = h
	return true
}

func acquireOrReplaceInstance() bool {
	if acquireSingleInstance() {
		return true
	}
	log.Printf("existing instance found; replacing it")
	terminateOtherInstances()
	for i := 0; i < 50; i++ {
		time.Sleep(100 * time.Millisecond)
		if acquireSingleInstance() {
			return true
		}
	}
	return false
}

func terminateOtherInstances() {
	snap, _, _ := procCreateToolhelp32Snapshot.Call(TH32CS_SNAPPROCESS, 0)
	if snap == 0 || snap == ^uintptr(0) {
		return
	}
	defer procCloseHandle.Call(snap)
	self, _, _ := procGetCurrentProcessId.Call()
	var pe PROCESSENTRY32W
	pe.dwSize = uint32(unsafe.Sizeof(pe))
	r, _, _ := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&pe)))
	for r != 0 {
		name := syscall.UTF16ToString(pe.szExeFile[:])
		if pe.th32ProcessID != uint32(self) && strings.HasPrefix(strings.ToLower(name), "macswitch") {
			h, _, _ := procOpenProcess.Call(PROCESS_TERMINATE, 0, uintptr(pe.th32ProcessID))
			if h != 0 {
				procTerminateProcess.Call(h, 1)
				procCloseHandle.Call(h)
				log.Printf("terminated previous instance %q pid=%d", name, pe.th32ProcessID)
			}
		}
		r, _, _ = procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&pe)))
	}
	runtime.KeepAlive(&pe)
}

func setControlText(hwnd uintptr, text string) {
	if hwnd == 0 {
		return
	}
	p, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}

func createUIFont(height int32, weight uint32, face string) uintptr {
	facePtr, _ := syscall.UTF16PtrFromString(face)
	h, _, _ := procCreateFontW.Call(
		uintptr(height), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(facePtr)),
	)
	runtime.KeepAlive(facePtr)
	if h == 0 {
		h, _, _ = procGetStockObject.Call(DEFAULT_GUI_FONT)
	}
	return h
}

func createControl(class, text string, style uintptr, x, y, w, h int32, id uintptr, font uintptr) uintptr {
	classPtr, _ := syscall.UTF16PtrFromString(class)
	textPtr, _ := syscall.UTF16PtrFromString(text)
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(classPtr)),
		uintptr(unsafe.Pointer(textPtr)),
		style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		hwndMain, id, hInstance, 0,
	)
	runtime.KeepAlive(classPtr)
	runtime.KeepAlive(textPtr)
	if hwnd != 0 && font != 0 {
		procSendMessageW.Call(hwnd, WM_SETFONT, font, 1)
	}
	return hwnd
}

func createMainControls(hwnd uintptr) {
	_ = hwnd
	fontTitle = createUIFont(-30, 600, "Segoe UI")
	fontBody = createUIFont(-15, 400, "Segoe UI")
	fontBodyBold = createUIFont(-15, 600, "Segoe UI")
	fontButton = createUIFont(-15, 600, "Segoe UI")
	fontSmall = createUIFont(-12, 400, "Segoe UI")

	const labelStyle = WS_CHILD | WS_VISIBLE
	const buttonStyle = WS_CHILD | WS_VISIBLE | WS_TABSTOP | BS_PUSHBUTTON
	const defaultButtonStyle = WS_CHILD | WS_VISIBLE | WS_TABSTOP | BS_DEFPUSHBUTTON

	// Coordinates are in client space of the 520x434 main window.
	hwndTitle = createControl("STATIC", "MacSwitch", labelStyle, 28, 22, 464, 38, idUiTitle, fontTitle)
	hwndSubtitle = createControl("STATIC", "Windows ↔ Mac klavye ve fare paylaşımı", labelStyle, 28, 62, 464, 20, idUiSubtitle, fontSmall)
	hwndStatus = createControl("STATIC", "Windows modu — Mac bağlı değil", labelStyle, 28, 100, 464, 26, idUiStatus, fontBodyBold)
	hwndToggle = createControl("BUTTON", "Mac'e Geç", defaultButtonStyle, 28, 138, 464, 44, idUiToggle, fontButton)

	_ = createControl("STATIC", "Kısayol", labelStyle, 28, 206, 110, 22, 0, fontBody)
	hwndHotkeyVal = createControl("STATIC", "Pause / Break", labelStyle, 150, 206, 210, 22, idUiHotkeyValue, fontBodyBold)
	hwndHotkeyBtn = createControl("BUTTON", "Değiştir", buttonStyle, 372, 200, 120, 30, idUiHotkeyBtn, fontButton)

	_ = createControl("STATIC", "Klavye düzeni", labelStyle, 28, 248, 116, 22, 0, fontBody)
	hwndLayoutVal = createControl("STATIC", "PC klavyesi", labelStyle, 150, 248, 210, 22, idUiLayoutValue, fontBodyBold)
	hwndLayoutBtn = createControl("BUTTON", "Değiştir", buttonStyle, 372, 242, 120, 30, idUiLayoutBtn, fontButton)
	hwndLayoutDesc = createControl("STATIC", "", labelStyle, 150, 272, 342, 18, idUiLayoutDesc, fontSmall)

	_ = createControl("STATIC", "Başlangıç", labelStyle, 28, 306, 110, 22, 0, fontBody)
	hwndStartupVal = createControl("STATIC", "Kapalı", labelStyle, 150, 306, 210, 22, idUiStartupValue, fontBodyBold)
	hwndStartupBtn = createControl("BUTTON", "Aç", buttonStyle, 372, 300, 120, 30, idUiStartupBtn, fontButton)

	hwndHint = createControl("STATIC", "Fn Windows'a gelmez; Fn+X → X'in ürettiği tuşu seç.", labelStyle, 28, 342, 464, 18, idUiHint, fontSmall)

	_ = createControl("BUTTON", "Günlüğü Aç", buttonStyle, 28, 380, 130, 32, idUiOpenLog, fontButton)
	_ = createControl("BUTTON", "Çıkış", buttonStyle, 372, 380, 120, 32, idUiQuit, fontButton)
}

func updateMainWindow() {
	if hwndMain == 0 {
		return
	}
	if hwndStatus != 0 {
		setControlText(hwndStatus, statusText())
	}
	if captureActive.Load() {
		setControlText(hwndHotkeyVal, "Bir tuşa bas...")
		setControlText(hwndHotkeyBtn, "Vazgeç (Esc)")
		setControlText(hwndHint, "Bir tuşa veya kombinasyona bas... (Esc: iptal)")
	} else {
		setControlText(hwndHotkeyVal, hotkeyConfigLabel(hotkeyVK.Load(), hotkeyMods.Load()))
		setControlText(hwndHotkeyBtn, "Değiştir")
		if uiNotice != "" {
			setControlText(hwndHint, uiNotice)
		} else {
			setControlText(hwndHint, "Fn Windows'a gelmez; Fn+X → X'in ürettiği tuşu seç.")
		}
	}
	if hwndToggle != 0 {
		if modeMac.Load() {
			setControlText(hwndToggle, "Windows'a Dön")
		} else {
			setControlText(hwndToggle, "Mac'e Geç")
		}
	}
	if hwndLayoutVal != 0 {
		setControlText(hwndLayoutVal, layoutDisplayName(cfg.Layout))
	}
	if hwndLayoutDesc != 0 {
		setControlText(hwndLayoutDesc, layoutDescription(cfg.Layout))
	}
	if hwndStartupVal != 0 {
		if startupEnabled.Load() {
			setControlText(hwndStartupVal, "Açık")
			setControlText(hwndStartupBtn, "Kapat")
		} else {
			setControlText(hwndStartupVal, "Kapalı")
			setControlText(hwndStartupBtn, "Aç")
		}
	}
}

func updateUI() {
	updateTray()
	updateMainWindow()
}

// ---------- Hotkey capture ----------

func modsToWinMods(mods uint32) uintptr {
	m := uintptr(MOD_NOREPEAT)
	if mods&modCtrl != 0 {
		m |= MOD_CONTROL
	}
	if mods&modAlt != 0 {
		m |= MOD_ALT
	}
	if mods&modShift != 0 {
		m |= MOD_SHIFT
	}
	if mods&modWin != 0 {
		m |= MOD_WIN
	}
	return m
}

func showMessageBox(text string) {
	titlePtr, _ := syscall.UTF16PtrFromString(appName)
	textPtr, _ := syscall.UTF16PtrFromString(text)
	procMessageBoxW.Call(
		hwndMain,
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		uintptr(MB_OK|MB_ICONWARNING),
	)
	runtime.KeepAlive(titlePtr)
	runtime.KeepAlive(textPtr)
}

// configureHotkey installs the active hotkey. Single keys are handled by the
// keyboard hook; modifier+key combos are registered with Windows.
func configureHotkey(vk, mods uint32, showError bool) bool {
	oldVK, oldMods := hotkeyVK.Load(), hotkeyMods.Load()
	procUnregisterHotKey.Call(hwndMain, hotkeyID)
	if mods != 0 {
		ok, _, _ := procRegisterHotKey.Call(hwndMain, hotkeyID, modsToWinMods(mods), uintptr(vk))
		if ok == 0 {
			if oldMods != 0 {
				procRegisterHotKey.Call(hwndMain, hotkeyID, modsToWinMods(oldMods), uintptr(oldVK))
			}
			if showError {
				showMessageBox("Bu tuş kombinasyonu Windows tarafından ayrılmış veya başka bir uygulama tarafından kullanılıyor.\nFarklı bir kombinasyon dene.")
			}
			return false
		}
	}
	hotkeyDown.Store(false)
	hotkeyVK.Store(vk)
	hotkeyMods.Store(mods)
	return true
}

func startCapture() {
	if captureActive.Swap(true) {
		return
	}
	uiNotice = ""
	captureMods.Store(modsHeldNow())
	capturedVK.Store(0)
	capturedMods.Store(0)
	procSetTimer.Call(hwndMain, captureTimerID, 10000, 0)
	log.Printf("hotkey capture started")
	updateUI()
}

func cancelCapture() {
	if !captureActive.Swap(false) {
		return
	}
	procKillTimer.Call(hwndMain, captureTimerID)
	log.Printf("hotkey capture canceled")
	updateUI()
}

func applyCapturedHotkey(vk, mods uint32) {
	if vk == 0 {
		updateUI()
		return
	}
	mods &= modCtrl | modAlt | modShift | modWin
	if !configureHotkey(vk, mods, true) {
		log.Printf("hotkey registration rejected: %s", hotkeyConfigLabel(vk, mods))
		updateUI()
		return
	}
	uiNotice = ""
	cfg.Hotkey = hotkeyNameForVK(vk)
	cfg.HotkeyVK = vk
	cfg.HotkeyMods = mods
	if err := saveConfig(cfg); err != nil {
		log.Printf("save config failed: %v", err)
	}
	log.Printf("hotkey changed to %s (vk=0x%02X mods=%d)",
		hotkeyConfigLabel(cfg.HotkeyVK, cfg.HotkeyMods), cfg.HotkeyVK, cfg.HotkeyMods)
	updateUI()
}

func cycleLayout() {
	cfg.Layout = nextLayout(cfg.Layout)
	if err := saveConfig(cfg); err != nil {
		log.Printf("save config failed: %v", err)
	}
	log.Printf("layout -> %s", cfg.Layout)
	updateUI()
}

func initLogging() {
	dir := logsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(logFilePath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	logFile = f
	log.SetOutput(f)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
}

func closeLogging() {
	if logFile != nil {
		_ = logFile.Close()
	}
}

func postUI(msg, wParam uintptr) {
	if hwndMain == 0 {
		return
	}
	procPostMessageW.Call(hwndMain, msg, wParam, 0)
}

// ---------- Hooks ----------

func callNextHook(hook, nCode, wParam, lParam uintptr) uintptr {
	r, _, _ := procCallNextHookEx.Call(hook, nCode, wParam, lParam)
	return r
}

func modifierBit(vk uint32) uint32 {
	switch vk {
	case VK_LCONTROL, VK_RCONTROL, VK_CONTROL:
		return modCtrl
	case VK_LSHIFT, VK_RSHIFT, VK_SHIFT:
		return modShift
	case VK_LMENU, VK_RMENU, VK_MENU:
		return modAlt
	case VK_LWIN, VK_RWIN:
		return modWin
	}
	return 0
}

func asyncKeyDown(vk uintptr) bool {
	r, _, _ := procGetAsyncKeyState.Call(vk)
	return r&0x8000 != 0
}

func modsHeldNow() uint32 {
	var m uint32
	if asyncKeyDown(VK_CONTROL) {
		m |= modCtrl
	}
	if asyncKeyDown(VK_MENU) {
		m |= modAlt
	}
	if asyncKeyDown(VK_SHIFT) {
		m |= modShift
	}
	if asyncKeyDown(VK_LWIN) || asyncKeyDown(VK_RWIN) {
		m |= modWin
	}
	return m
}

// remapKeyForLayout maps physical left-side modifiers to the positions the Mac
// should interpret (Mac maps Win -> Command, Alt -> Option, Ctrl -> Control).
func remapKeyForLayout(sc byte, extended bool, layout string) (byte, bool) {
	switch normalizeLayout(layout) {
	case layoutMac:
		if !extended && sc == 0x38 { // left Alt -> Win position (Command)
			return 0x5B, true
		}
		if extended && sc == 0x5B { // left Win -> Alt position (Option)
			return 0x38, false
		}
	case layoutWinCtrl:
		if !extended && sc == 0x1D { // left Ctrl -> Win position (Command)
			return 0x5B, true
		}
		if extended && sc == 0x5B { // left Win -> Ctrl position (Control)
			return 0x1D, false
		}
	}
	return sc, extended
}

func keyboardHook(nCode, wParam, lParam uintptr) uintptr {
	if int32(nCode) < 0 {
		return callNextHook(hKbHook, nCode, wParam, lParam)
	}
	kb := (*KBDLLHOOKSTRUCT)(unsafe.Pointer(lParam))
	msg := uint32(wParam)
	isDown := msg == WM_KEYDOWN || msg == WM_SYSKEYDOWN
	isUp := msg == WM_KEYUP || msg == WM_SYSKEYUP
	vk := kb.vkCode

	// Never intercept synthetic events (e.g. our own modifier releases).
	if kb.flags&LLKHF_INJECTED != 0 {
		return callNextHook(hKbHook, nCode, wParam, lParam)
	}

	// Track physical modifiers ourselves: in Mac mode the hook swallows them,
	// so GetAsyncKeyState cannot be trusted to report them.
	if bit := modifierBit(vk); bit != 0 {
		if isDown {
			pressedMods.Or(bit)
		} else if isUp {
			pressedMods.And(^bit)
		}
	}

	// Hotkey capture mode: swallow keys and record one chord.
	if captureActive.Load() {
		if bit := modifierBit(vk); bit != 0 {
			if isDown {
				captureMods.Or(bit)
			} else if isUp {
				captureMods.And(^bit)
			}
			return 1
		}
		if isDown {
			if vk == VK_ESCAPE {
				captureActive.Store(false)
				postUI(wmCaptureDone, 0)
			} else {
				capturedVK.Store(vk)
				capturedMods.Store(captureMods.Load())
				captureActive.Store(false)
				postUI(wmCaptureDone, 1)
			}
		}
		return 1
	}

	hkVK := hotkeyVK.Load()
	hMods := hotkeyMods.Load()
	if vk == hkVK {
		if isDown {
			if pressedMods.Load() == hMods {
				// In Windows mode, modifier+key combos are handled by
				// RegisterHotKey/WM_HOTKEY so modifiers never stick or leak.
				// In Mac mode the OS never sees the keys, so handle them here.
				if modeMac.Load() || hMods == 0 {
					if !hotkeyDown.Swap(true) {
						toggleMode()
					}
					return 1
				}
			}
		} else if isUp {
			if hotkeyDown.Swap(false) {
				return 1
			}
		}
	}

	if modeMac.Load() {
		if isDown || isUp {
			scancode := byte(kb.scanCode & 0xFF)
			extended := kb.flags&LLKHF_EXTENDED != 0
			scancode, extended = remapKeyForLayout(scancode, extended, cfg.Layout)
			enqueue(eventKey(isDown, scancode, extended))
		}
		return 1
	}
	return callNextHook(hKbHook, nCode, wParam, lParam)
}

func mouseHook(nCode, wParam, lParam uintptr) uintptr {
	if int32(nCode) < 0 {
		return callNextHook(hMouseHook, nCode, wParam, lParam)
	}
	if modeMac.Load() {
		// Swallow all legacy mouse input; raw input still delivers the data we forward.
		return 1
	}
	return callNextHook(hMouseHook, nCode, wParam, lParam)
}

func handleRawInput(hRaw uintptr) {
	if !modeMac.Load() {
		return
	}
	headerSize := uintptr(unsafe.Sizeof(RAWINPUTHEADER{}))
	var size uint32
	r, _, _ := procGetRawInputData.Call(hRaw, RID_INPUT, 0, uintptr(unsafe.Pointer(&size)), headerSize)
	if uint32(r) == 0xFFFFFFFF || size == 0 {
		return
	}
	if cap(rawBuf) < int(size) {
		rawBuf = make([]byte, size)
	} else {
		rawBuf = rawBuf[:size]
	}
	r, _, _ = procGetRawInputData.Call(hRaw, RID_INPUT, uintptr(unsafe.Pointer(&rawBuf[0])), uintptr(unsafe.Pointer(&size)), headerSize)
	if uint32(r) == 0xFFFFFFFF || uint32(size) < uint32(unsafe.Sizeof(RAWINPUT{})) {
		return
	}
	raw := (*RAWINPUT)(unsafe.Pointer(&rawBuf[0]))
	if raw.header.dwType != RIM_TYPEMOUSE {
		return
	}
	m := &raw.mouse

	if m.usFlags&MOUSE_MOVE_ABSOLUTE == 0 {
		if m.lLastX != 0 || m.lLastY != 0 {
			enqueue(eventMove(m.lLastX, m.lLastY))
		}
	}

	flags := uint16(m.ulButtons & 0xFFFF)
	data := int16(m.ulButtons >> 16)

	if flags&RI_MOUSE_LEFT_BUTTON_DOWN != 0 {
		enqueue(eventButton(1, true))
	}
	if flags&RI_MOUSE_LEFT_BUTTON_UP != 0 {
		enqueue(eventButton(1, false))
	}
	if flags&RI_MOUSE_RIGHT_BUTTON_DOWN != 0 {
		enqueue(eventButton(2, true))
	}
	if flags&RI_MOUSE_RIGHT_BUTTON_UP != 0 {
		enqueue(eventButton(2, false))
	}
	if flags&RI_MOUSE_MIDDLE_BUTTON_DOWN != 0 {
		enqueue(eventButton(3, true))
	}
	if flags&RI_MOUSE_MIDDLE_BUTTON_UP != 0 {
		enqueue(eventButton(3, false))
	}
	if flags&RI_MOUSE_BUTTON_4_DOWN != 0 {
		enqueue(eventButton(4, true))
	}
	if flags&RI_MOUSE_BUTTON_4_UP != 0 {
		enqueue(eventButton(4, false))
	}
	if flags&RI_MOUSE_BUTTON_5_DOWN != 0 {
		enqueue(eventButton(5, true))
	}
	if flags&RI_MOUSE_BUTTON_5_UP != 0 {
		enqueue(eventButton(5, false))
	}
	if flags&RI_MOUSE_WHEEL != 0 && data != 0 {
		enqueue(eventWheel(data, false))
	}
	if flags&RI_MOUSE_HWHEEL != 0 && data != 0 {
		enqueue(eventWheel(data, true))
	}
}

func enqueue(ev [8]byte) {
	select {
	case events <- ev:
	default:
		// Queue full (slow or stalled link). Drop the event rather than block
		// the low-level hook and risk Windows removing it.
	}
}

func toggleMode() {
	if modeMac.Load() {
		if !modeMac.CompareAndSwap(true, false) {
			return
		}
		enqueue(eventReleaseAll())
		enqueue(eventMode(false))
		log.Printf("mode -> Windows")
		postUI(wmUpdateUI, 0)
		postUI(wmNotify, notifyWindowsMode)
		return
	}

	clientMu.Lock()
	if clientConn == nil {
		clientMu.Unlock()
		postUI(wmNotify, notifyNoClient)
		return
	}
	modeMac.Store(true)
	clientMu.Unlock()

	enqueue(eventReleaseAll())
	enqueue(eventMode(true))
	log.Printf("mode -> Mac")
	postUI(wmUpdateUI, 0)
	postUI(wmNotify, notifyMacMode)
}

// ---------- Window procedure ----------

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	if taskbarCreatedMsg != 0 && uint32(msg) == taskbarCreatedMsg {
		trayAdded = false
		addTray()
		updateUI()
		return 0
	}
	switch uint32(msg) {
	case WM_INPUT:
		handleRawInput(lParam)
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	case WM_CTLCOLORSTATIC:
		procSetBkMode.Call(wParam, TRANSPARENT)
		textColor := rgb(0x1A, 0x1A, 0x1C)
		switch lParam {
		case hwndSubtitle, hwndLayoutDesc, hwndHint:
			textColor = rgb(0x6B, 0x6B, 0x70)
		case hwndStatus:
			if !clientConnected.Load() {
				textColor = rgb(0x9A, 0x5B, 0x00)
			} else if modeMac.Load() {
				textColor = rgb(0x0B, 0x7A, 0x5A)
			} else {
				textColor = rgb(0x1F, 0x5F, 0xBF)
			}
		}
		procSetTextColor.Call(wParam, textColor)
		brush, _, _ := procGetSysColorBrush.Call(COLOR_WINDOW)
		return brush
	case WM_ACTIVATE:
		if uint32(wParam)&0xFFFF == 0 && captureActive.Load() {
			cancelCapture()
		}
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	case WM_TIMER:
		if uint32(wParam) == captureTimerID && captureActive.Load() {
			cancelCapture()
			return 0
		}
	case wmCaptureDone:
		procKillTimer.Call(hwnd, captureTimerID)
		if wParam == 1 {
			applyCapturedHotkey(capturedVK.Load(), capturedMods.Load())
		} else {
			captureActive.Store(false)
			updateUI()
		}
		return 0
	case trayMsg:
		ev := uint32(lParam) & 0xFFFF
		switch ev {
		case WM_RBUTTONUP, WM_CONTEXTMENU:
			showTrayMenu(hwnd)
		case WM_LBUTTONDBLCLK:
			toggleMode()
		}
		return 0
	case WM_COMMAND:
		id := int(uint32(wParam) & 0xFFFF)
		handleCommand(id)
		return 0
	case WM_HOTKEY:
		if int(wParam) == hotkeyID && !modeMac.Load() {
			toggleMode()
		}
		return 0
	case wmUpdateUI:
		updateUI()
		return 0
	case wmNotify:
		showBalloon(int(uint32(wParam)))
		return 0
	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func handleCommand(id int) {
	switch id {
	case idToggle, idUiToggle:
		toggleMode()
	case idUiHotkeyBtn:
		if captureActive.Load() {
			cancelCapture()
		} else {
			startCapture()
		}
	case idUiLayoutBtn:
		cycleLayout()
	case idStartup, idUiStartupBtn:
		toggleStartupTask()
	case idOpenLog, idUiOpenLog:
		openLogFile()
	case idShowWindow:
		procShowWindow.Call(hwndMain, SW_SHOWNORMAL)
		procSetForegroundWindow.Call(hwndMain)
	case idQuit, idUiQuit:
		quitApp()
	}
}

func quitApp() {
	if captureActive.Load() {
		cancelCapture()
	}
	removeTray()
	procDestroyWindow.Call(hwndMain)
}

func toggleStartupTask() {
	if err := setStartup(!startupEnabled.Load()); err != nil {
		log.Printf("startup setting failed: %v", err)
		postUI(wmNotify, notifyStartupError)
	}
	updateUI()
}

func rgb(r, g, b uintptr) uintptr {
	return r | (g << 8) | (b << 16)
}

// ---------- Tray ----------

func loadAppIcon() uintptr {
	if hInstance != 0 {
		// rsrc assigns ID 1 to the manifest and ID 2 to the first icon group.
		for _, id := range []uintptr{2, 1} {
			if icon, _, _ := procLoadIconW.Call(hInstance, id); icon != 0 {
				return icon
			}
		}
	}
	icon, _, _ := procLoadIconW.Call(0, 32512)
	return icon
}

func copyUTF16(dst []uint16, s string) {
	for i := range dst {
		dst[i] = 0
	}
	u, err := syscall.UTF16FromString(s)
	if err != nil || len(u) == 0 {
		return
	}
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func trayTooltip() string {
	conn, name := currentClient()
	switch {
	case modeMac.Load():
		return "MacSwitch — Mac modu (harici klavye/fare Mac'te)"
	case conn != nil:
		return "MacSwitch — Windows modu (Mac bağlı: " + name + ")"
	default:
		return "MacSwitch — Windows modu (Mac bağlı değil)"
	}
}

func addTray() {
	if trayAdded || hwndMain == 0 {
		return
	}
	if hTrayIcon == 0 {
		hTrayIcon = loadAppIcon()
	}
	var nid NOTIFYICONDATAW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwndMain
	nid.uID = trayIconID
	nid.uFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	nid.uCallbackMessage = trayMsg
	nid.hIcon = hTrayIcon
	copyUTF16(nid.szTip[:], trayTooltip())
	r, _, err := procShellNotifyIconW.Call(NIM_ADD, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(&nid)
	if r == 0 {
		log.Printf("Shell_NotifyIcon NIM_ADD failed: %v", err)
		return
	}
	trayAdded = true
}

func updateTray() {
	if !trayAdded {
		return
	}
	var nid NOTIFYICONDATAW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwndMain
	nid.uID = trayIconID
	nid.uFlags = NIF_TIP
	copyUTF16(nid.szTip[:], trayTooltip())
	r, _, err := procShellNotifyIconW.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(&nid)
	if r == 0 {
		log.Printf("Shell_NotifyIcon NIM_MODIFY failed: %v", err)
	}
}

func removeTray() {
	if !trayAdded {
		return
	}
	var nid NOTIFYICONDATAW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwndMain
	nid.uID = trayIconID
	procShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(&nid)
	trayAdded = false
}

func showBalloon(code int) {
	if !trayAdded {
		return
	}
	hk := hotkeyConfigLabel(hotkeyVK.Load(), hotkeyMods.Load())
	var title, info string
	flags := uint32(NIIF_INFO)
	switch code {
	case notifyMacMode:
		title = "Mac modu"
		info = "Harici klavye ve fare artık Mac'te. Windows'a dönmek için " + hk + " tuşuna bas."
	case notifyWindowsMode:
		title = "Windows modu"
		info = "Harici klavye ve fare Windows'ta."
	case notifyNoClient:
		title = "Mac bağlı değil"
		info = "Mac'te MacSwitch uygulamasını aç ve aynı ağa bağlan."
	case notifyConnected:
		title = "Mac bağlandı"
		info = "Mac moduna geçmek için " + hk + " tuşuna bas."
	case notifyDisconnected:
		title = "Bağlantı koptu"
		info = "Windows moduna dönüldü."
	case notifyPortError:
		title = "Başlatma hatası"
		info = "Ağ portu kullanılamıyor. Günlük dosyasına bak."
		flags = NIIF_ERROR
	case notifyStartupError:
		title = "Giriş ayarı değiştirilemedi"
		info = "Günlük dosyasına bak."
		flags = NIIF_WARNING
	case notifyStarted:
		title = "MacSwitch çalışıyor"
		info = "Mac uygulaması bağlanınca " + hk + " ile geçiş yapabilirsin."
	default:
		return
	}

	var nid NOTIFYICONDATAW
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	nid.hWnd = hwndMain
	nid.uID = trayIconID
	nid.uFlags = NIF_INFO
	nid.dwInfoFlags = flags
	nid.uTimeoutOrVersion = notifyTimeoutMS
	copyUTF16(nid.szInfoTitle[:], title)
	copyUTF16(nid.szInfo[:], info)
	r, _, err := procShellNotifyIconW.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(&nid)
	if r == 0 {
		log.Printf("Shell_NotifyIcon balloon failed: %v", err)
	}
}

func statusText() string {
	conn, name := currentClient()
	switch {
	case modeMac.Load():
		return "Mac modu — harici klavye/fare Mac'te"
	case conn != nil:
		return "Windows modu — Mac bağlı (" + name + ")"
	default:
		return "Windows modu — Mac bağlı değil"
	}
}

func menuAdd(hmenu, flags, id uintptr, text string) {
	p, _ := syscall.UTF16PtrFromString(text)
	procAppendMenuW.Call(hmenu, flags, id, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}

func showTrayMenu(hwnd uintptr) {
	hmenu, _, _ := procCreatePopupMenu.Call()
	if hmenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hmenu)

	menuAdd(hmenu, MF_STRING|MF_GRAYED, idStatus, statusText())
	menuAdd(hmenu, MF_STRING, idToggle, map[bool]string{true: "Windows'a Dön", false: "Mac'e Geç"}[modeMac.Load()])
	menuAdd(hmenu, MF_STRING, idShowWindow, "Pencereyi Göster")
	procAppendMenuW.Call(hmenu, MF_SEPARATOR, 0, 0)

	startupFlags := uintptr(MF_STRING)
	if startupEnabled.Load() {
		startupFlags |= MF_CHECKED
	}
	menuAdd(hmenu, startupFlags, idStartup, "Windows ile başlat")
	menuAdd(hmenu, MF_STRING, idOpenLog, "Günlük dosyasını aç")
	procAppendMenuW.Call(hmenu, MF_SEPARATOR, 0, 0)
	menuAdd(hmenu, MF_STRING, idQuit, "Çıkış")

	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)
	procTrackPopupMenuEx.Call(
		hmenu,
		uintptr(TPM_RIGHTBUTTON|TPM_RIGHTALIGN|TPM_BOTTOMALIGN),
		uintptr(pt.X),
		uintptr(pt.Y),
		hwnd,
		0,
	)
	procPostMessageW.Call(hwnd, WM_NULL, 0, 0)
}

func openLogFile() {
	path := logFilePath()
	filePtr, _ := syscall.UTF16PtrFromString(path)
	verbPtr, _ := syscall.UTF16PtrFromString("open")
	r, _, err := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(filePtr)),
		0, 0, 1,
	)
	runtime.KeepAlive(filePtr)
	runtime.KeepAlive(verbPtr)
	if r <= 32 {
		log.Printf("open log failed: %v", err)
	}
}

// ---------- Autostart (Task Scheduler, elevated at logon) ----------

const startupTaskName = "MacSwitch"

func schtasks(args ...string) ([]byte, error) {
	cmd := exec.Command("schtasks.exe", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd.CombinedOutput()
}

func startupTaskExists() bool {
	out, err := schtasks("/Query", "/TN", startupTaskName)
	if err != nil {
		log.Printf("schtasks query failed: %v: %s", err, strings.TrimSpace(string(out)))
		return false
	}
	return true
}

func queryStartup() {
	startupEnabled.Store(startupTaskExists())
}

func setStartup(enable bool) error {
	if enable {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		out, err := schtasks("/Create", "/SC", "ONLOGON", "/RL", "HIGHEST", "/TN", startupTaskName, "/TR", `"`+exe+`" --minimized`, "/F")
		if err != nil {
			log.Printf("schtasks create failed: %v: %s", err, strings.TrimSpace(string(out)))
			return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
		startupEnabled.Store(true)
		log.Printf("startup task created: %s", exe)
		return nil
	}

	out, err := schtasks("/Delete", "/TN", startupTaskName, "/F")
	startupEnabled.Store(false)
	if err != nil && startupTaskExists() {
		log.Printf("schtasks delete failed: %v: %s", err, strings.TrimSpace(string(out)))
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	log.Printf("startup task removed")
	return nil
}
