//go:build windows

package main

import "syscall"

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
)

var (
	procSetWindowsHookExW       = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx          = user32.NewProc("CallNextHookEx")
	procUnhookWindowsHookEx     = user32.NewProc("UnhookWindowsHookEx")
	procGetMessageW             = user32.NewProc("GetMessageW")
	procTranslateMessage        = user32.NewProc("TranslateMessage")
	procDispatchMessageW        = user32.NewProc("DispatchMessageW")
	procRegisterClassExW        = user32.NewProc("RegisterClassExW")
	procCreateWindowExW         = user32.NewProc("CreateWindowExW")
	procDefWindowProcW          = user32.NewProc("DefWindowProcW")
	procDestroyWindow           = user32.NewProc("DestroyWindow")
	procPostQuitMessage         = user32.NewProc("PostQuitMessage")
	procPostMessageW            = user32.NewProc("PostMessageW")
	procRegisterRawInputDevices = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData         = user32.NewProc("GetRawInputData")
	procLoadIconW               = user32.NewProc("LoadIconW")
	procLoadCursorW             = user32.NewProc("LoadCursorW")
	procCreatePopupMenu         = user32.NewProc("CreatePopupMenu")
	procAppendMenuW             = user32.NewProc("AppendMenuW")
	procTrackPopupMenuEx        = user32.NewProc("TrackPopupMenuEx")
	procDestroyMenu             = user32.NewProc("DestroyMenu")
	procGetCursorPos            = user32.NewProc("GetCursorPos")
	procSetForegroundWindow     = user32.NewProc("SetForegroundWindow")
	procRegisterWindowMessageW  = user32.NewProc("RegisterWindowMessageW")
	procMessageBeep             = user32.NewProc("MessageBeep")
	procSendMessageW            = user32.NewProc("SendMessageW")
	procShowWindow              = user32.NewProc("ShowWindow")
	procUpdateWindow            = user32.NewProc("UpdateWindow")
	procSetWindowTextW          = user32.NewProc("SetWindowTextW")
	procGetSystemMetrics        = user32.NewProc("GetSystemMetrics")
	procGetDlgItem              = user32.NewProc("GetDlgItem")
	procGetSysColorBrush        = user32.NewProc("GetSysColorBrush")
	procGetAsyncKeyState        = user32.NewProc("GetAsyncKeyState")
	procSetTimer                = user32.NewProc("SetTimer")
	procKillTimer               = user32.NewProc("KillTimer")
	procRegisterHotKey          = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey        = user32.NewProc("UnregisterHotKey")
	procMessageBoxW             = user32.NewProc("MessageBoxW")

	gdi32              = syscall.NewLazyDLL("gdi32.dll")
	procGetStockObject = gdi32.NewProc("GetStockObject")
	procCreateFontW    = gdi32.NewProc("CreateFontW")
	procSetTextColor   = gdi32.NewProc("SetTextColor")
	procSetBkMode      = gdi32.NewProc("SetBkMode")

	procShellNotifyIconW         = shell32.NewProc("Shell_NotifyIconW")
	procShellExecuteW            = shell32.NewProc("ShellExecuteW")
	procGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	procCreateMutexW             = kernel32.NewProc("CreateMutexW")
	procCloseHandle              = kernel32.NewProc("CloseHandle")
	procCreateToolhelp32Snapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = kernel32.NewProc("Process32FirstW")
	procProcess32NextW           = kernel32.NewProc("Process32NextW")
	procOpenProcess              = kernel32.NewProc("OpenProcess")
	procTerminateProcess         = kernel32.NewProc("TerminateProcess")
	procGetCurrentProcessId      = kernel32.NewProc("GetCurrentProcessId")
)

// Window messages
const (
	WM_NULL           = 0x0000
	WM_DESTROY        = 0x0002
	WM_ACTIVATE       = 0x0006
	WM_CLOSE          = 0x0010
	WM_SETFONT        = 0x0030
	WM_CONTEXTMENU    = 0x007B
	WM_INPUT          = 0x00FF
	WM_CTLCOLORSTATIC = 0x0138
	WM_KEYDOWN        = 0x0100
	WM_KEYUP          = 0x0101
	WM_SYSKEYDOWN     = 0x0104
	WM_SYSKEYUP       = 0x0105
	WM_COMMAND        = 0x0111
	WM_TIMER          = 0x0113
	WM_HOTKEY         = 0x0312
	WM_LBUTTONUP      = 0x0202
	WM_LBUTTONDBLCLK  = 0x0203
	WM_RBUTTONUP      = 0x0205
	WM_APP            = 0x8000
)

// Window styles and system constants
const (
	WS_CHILD         = 0x40000000
	WS_VISIBLE       = 0x10000000
	WS_TABSTOP       = 0x00010000
	WS_OVERLAPPED    = 0x00000000
	WS_CAPTION       = 0x00C00000
	WS_SYSMENU       = 0x00080000
	WS_MINIMIZEBOX   = 0x00020000
	BS_PUSHBUTTON    = 0x00000000
	BS_DEFPUSHBUTTON = 0x00000001

	SW_SHOWNORMAL      = 1
	SW_SHOWMINNOACTIVE = 7
	CW_USEDEFAULT      = 0x80000000
	COLOR_BTNFACE      = 15
	COLOR_WINDOW       = 5
	TRANSPARENT        = 1
	DEFAULT_GUI_FONT   = 17

	WM_KILLFOCUS = 0x0008

	MOD_ALT      = 0x0001
	MOD_CONTROL  = 0x0002
	MOD_SHIFT    = 0x0004
	MOD_WIN      = 0x0008
	MOD_NOREPEAT = 0x4000

	MB_OK          = 0x00000000
	MB_ICONWARNING = 0x00000030
)

// Process snapshot constants
const (
	TH32CS_SNAPPROCESS = 0x00000002
	PROCESS_TERMINATE  = 0x0001
)

// Hook / raw input constants
const (
	WH_KEYBOARD_LL      = 13
	WH_MOUSE_LL         = 14
	LLKHF_EXTENDED      = 0x01
	LLKHF_INJECTED      = 0x10
	RID_INPUT           = 0x10000003
	RIM_TYPEMOUSE       = 0
	RIDEV_INPUTSINK     = 0x00000100
	MOUSE_MOVE_ABSOLUTE = 0x01

	RI_MOUSE_LEFT_BUTTON_DOWN   = 0x0001
	RI_MOUSE_LEFT_BUTTON_UP     = 0x0002
	RI_MOUSE_RIGHT_BUTTON_DOWN  = 0x0004
	RI_MOUSE_RIGHT_BUTTON_UP    = 0x0008
	RI_MOUSE_MIDDLE_BUTTON_DOWN = 0x0010
	RI_MOUSE_MIDDLE_BUTTON_UP   = 0x0020
	RI_MOUSE_BUTTON_4_DOWN      = 0x0040
	RI_MOUSE_BUTTON_4_UP        = 0x0080
	RI_MOUSE_BUTTON_5_DOWN      = 0x0100
	RI_MOUSE_BUTTON_5_UP        = 0x0200
	RI_MOUSE_WHEEL              = 0x0400
	RI_MOUSE_HWHEEL             = 0x0800
)

// Tray constants
const (
	NIM_ADD    = 0
	NIM_MODIFY = 1
	NIM_DELETE = 2

	NIF_MESSAGE = 0x01
	NIF_ICON    = 0x02
	NIF_TIP     = 0x04
	NIF_INFO    = 0x10

	NIIF_INFO    = 0x01
	NIIF_WARNING = 0x02
	NIIF_ERROR   = 0x03

	MF_STRING    = 0x0000
	MF_GRAYED    = 0x0001
	MF_CHECKED   = 0x0008
	MF_POPUP     = 0x0010
	MF_SEPARATOR = 0x0800

	TPM_RIGHTBUTTON = 0x0002
	TPM_RIGHTALIGN  = 0x0008
	TPM_BOTTOMALIGN = 0x0020
)

// Virtual keys
const (
	VK_SHIFT      = 0x10
	VK_CONTROL    = 0x11
	VK_MENU       = 0x12
	VK_PAUSE      = 0x13
	VK_ESCAPE     = 0x1B
	VK_INSERT     = 0x2D
	VK_LWIN       = 0x5B
	VK_RWIN       = 0x5C
	VK_F12        = 0x7B
	VK_SCROLLLOCK = 0x91
	VK_LSHIFT     = 0xA0
	VK_RSHIFT     = 0xA1
	VK_LCONTROL   = 0xA2
	VK_RCONTROL   = 0xA3
	VK_LMENU      = 0xA4
	VK_RMENU      = 0xA5
)

const hotkeyID = 1

// Win32 structures (amd64 layout)
type POINT struct {
	X int32
	Y int32
}

type MSG struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      POINT
}

type WNDCLASSEXW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type KBDLLHOOKSTRUCT struct {
	vkCode      uint32
	scanCode    uint32
	flags       uint32
	time        uint32
	dwExtraInfo uintptr
}

type RAWINPUTDEVICE struct {
	usUsagePage uint16
	usUsage     uint16
	dwFlags     uint32
	hwndTarget  uintptr
}

type RAWINPUTHEADER struct {
	dwType  uint32
	dwSize  uint32
	hDevice uintptr
	wParam  uintptr
}

type RAWMOUSE struct {
	usFlags            uint16
	_                  uint16
	ulButtons          uint32
	ulRawButtons       uint32
	lLastX             int32
	lLastY             int32
	ulExtraInformation uint32
}

type RAWINPUT struct {
	header RAWINPUTHEADER
	mouse  RAWMOUSE
}

type NOTIFYICONDATAW struct {
	cbSize            uint32
	hWnd              uintptr
	uID               uint32
	uFlags            uint32
	uCallbackMessage  uint32
	hIcon             uintptr
	szTip             [128]uint16
	dwState           uint32
	dwStateMask       uint32
	szInfo            [256]uint16
	uTimeoutOrVersion uint32
	szInfoTitle       [64]uint16
	dwInfoFlags       uint32
	guidItem          [16]byte
	hBalloonIcon      uintptr
}

type PROCESSENTRY32W struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [260]uint16
}
