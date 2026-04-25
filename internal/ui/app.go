// +build windows

package ui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/code-bobbo/winstatgo/internal/collector"
	"github.com/code-bobbo/winstatgo/internal/config"
	"github.com/getlantern/systray"
	"golang.org/x/sys/windows"
)

// App represents the main application.
type App struct {
	config     *config.Config

	// Collectors
	networkCollector *collector.NetworkCollector
	cpuCollector     *collector.CPUCollector
	memoryCollector  *collector.MemoryCollector
	tempCollector    *collector.TemperatureCollector

	// Floating window
	hwnd        windows.HWND
	windowClass string

	// State
	mu            sync.RWMutex
	running       bool
	ctx           context.Context
	cancel        context.CancelFunc
	windowVisible bool

	// Current data
	lastData UpdateData

	// Window data for display
	displayLines []string
}

// UpdateData contains the data to display in the UI.
type UpdateData struct {
	Timestamp     time.Time
	UploadSpeed   uint64
	DownloadSpeed uint64
	CPUUsage      float64
	MemoryUsage   float64
	MemoryUsed    uint64
	MemoryTotal   uint64
	CPUTemp       float64
	GPUTemp       float64
	DiskTemp      float64
}

// NewApp creates a new application instance.
func NewApp(cfg *config.Config) (*App, error) {
	a := &App{
		config:         cfg,
		windowClass:    "WinStatGoWindow",
		windowVisible:  true,
		displayLines:   make([]string, 4),
	}

	if err := a.initCollectors(); err != nil {
		return nil, fmt.Errorf("failed to initialize collectors: %w", err)
	}

	return a, nil
}

func (a *App) initCollectors() error {
	a.networkCollector = collector.NewNetworkCollector()
	cpuCollector, err := collector.NewCPUCollector()
	if err != nil {
		return fmt.Errorf("failed to create CPU collector: %w", err)
	}
	a.cpuCollector = cpuCollector
	a.memoryCollector = collector.NewMemoryCollector()
	a.tempCollector = collector.NewTemperatureCollector()
	return nil
}

func (a *App) Run() error {
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return fmt.Errorf("application already running")
	}
	a.running = true
	a.mu.Unlock()

	a.ctx, a.cancel = context.WithCancel(context.Background())
	go a.collectLoop()
	go a.createFloatingWindow()
	systray.Run(a.onReady, a.onExit)
	return nil
}

var appInstance *App

func wndProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	if appInstance == nil {
		return defWindowProc(hwnd, msg, wParam, lParam)
	}
	return appInstance.handleMessage(hwnd, msg, wParam, lParam)
}

func (a *App) handleMessage(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case 0x0002: // WM_DESTROY
		postQuitMessage(0)
		return 0
	case 0x0010: // WM_CLOSE
		showWindow(hwnd, 0)
		a.mu.Lock()
		a.windowVisible = false
		a.mu.Unlock()
		return 0
	case 0x000F: // WM_PAINT
		a.paintWindow(hwnd)
		return 0
	case 0x0113: // WM_TIMER
		if wParam == 1 {
			a.mu.RLock()
			data := a.lastData
			a.mu.RUnlock()
			// Display speed in MB/s
			upMB := float64(data.UploadSpeed) / 1024 / 1024
			downMB := float64(data.DownloadSpeed) / 1024 / 1024
			a.displayLines = []string{
				fmt.Sprintf("↑%.1fM", upMB),
				fmt.Sprintf("↓%.1fM", downMB),
				fmt.Sprintf("C:%.0f%%", data.CPUUsage),
				fmt.Sprintf("M:%.0f%%", data.MemoryUsage),
			}
			fmt.Printf("Display: ↑%.1fM ↓%.1fM | CPU:%.0f%% MEM:%.0f%%\n", upMB, downMB, data.CPUUsage, data.MemoryUsage)
			invalidateRect(hwnd, nil, true)
		}
		// Timer 2: Keep window on top
		if wParam == 2 {
			setWindowPos(hwnd, -1, 0, 0, 0, 0, 0x0001|0x0002|0x0004|0x0020) // HWND_TOPMOST, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE|SWP_NOOWNERZORDER
		}
		return 0
	}
	return defWindowProc(hwnd, msg, wParam, lParam)
}

func (a *App) paintWindow(hwnd windows.HWND) {
	var ps paintStruct
	hdc := beginPaint(hwnd, &ps)
	if hdc == 0 {
		return
	}
	defer endPaint(hwnd, &ps)

	var r rect
	getClientRect(hwnd, &r)

	// Fill background with taskbar-like color (dark gray)
	hBrush := createSolidBrush(0x00202020) // Dark gray
	fillRect(hdc, &r, hBrush)
	deleteObject(windows.Handle(hBrush))

	// White text
	setTextColor(hdc, 0x00FFFFFF)
	setBkMode(hdc, 1) // Transparent text background

	// Create font
	hFont := createFont(-12, 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 0, 0, "Segoe UI")
	if hFont != 0 {
		oldFont := selectObject(hdc, hFont)
		defer func() {
			selectObject(hdc, oldFont)
			deleteObject(hFont)
		}()
	}

	a.mu.RLock()
	lines := a.displayLines
	a.mu.RUnlock()

	// 2x2 grid layout
	colWidth := int32(75)
	rowHeight := int32(14)

	if len(lines) > 0 {
		textOut(hdc, 4, 2, lines[0])
	}
	if len(lines) > 1 {
		textOut(hdc, colWidth+4, 2, lines[1])
	}
	if len(lines) > 2 {
		textOut(hdc, 4, rowHeight+2, lines[2])
	}
	if len(lines) > 3 {
		textOut(hdc, colWidth+4, rowHeight+2, lines[3])
	}
}

func (a *App) createFloatingWindow() {
	appInstance = a
	hInstance := getModuleHandle(nil)
	className, _ := windows.UTF16PtrFromString(a.windowClass)

	wc := wndClassEx{
		style:         0x0003,
		lpfnWndProc:   windows.NewCallback(wndProc),
		hInstance:     hInstance,
		hCursor:       loadCursor(0, 32512),
		hbrBackground: HBRUSH(5),
		lpszClassName: className,
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
	}
	registerClassEx(&wc)

	// Get screen and taskbar info
	taskbarRect := getTaskbarRect()
	screenWidth := getSystemMetrics(0)
	screenHeight := getSystemMetrics(1)

	windowWidth := int32(160)
	windowHeight := int32(32)

	// Calculate position: left of tray notification area
	var x, y int32
	taskbarHeight := taskbarRect.bottom - taskbarRect.top

	// Find the tray notification area ("TrayNotifyWnd")
	trayX := screenWidth - 80 // Default estimate for tray width
	trayRect := getTrayNotifyRect()
	if trayRect.left > 0 {
		trayX = trayRect.left
	}

	if taskbarRect.top > 0 {
		// Taskbar at bottom - place window left of tray
		x = trayX - windowWidth - 5
		y = taskbarRect.top + (taskbarHeight-windowHeight)/2
	} else {
		// Fallback
		x = screenWidth - windowWidth - 150
		y = screenHeight - windowHeight - 40
	}

	fmt.Printf("Creating window at (%d, %d) size %dx%d\n", x, y, windowWidth, windowHeight)
	fmt.Printf("Screen: %dx%d, Taskbar: %+v, Tray: %+v\n", screenWidth, screenHeight, taskbarRect, trayRect)

	title, _ := windows.UTF16PtrFromString("WinStatGo")

	// Create as top-level window that stays above taskbar
	// WS_EX_TOPMOST ensures it stays on top
	// WS_EX_TOOLWINDOW prevents it from appearing in Alt+Tab
	// WS_EX_LAYERED allows transparency
	a.hwnd = createWindowEx(
		0x00000008|0x00000080|0x00000020, // WS_EX_LAYERED | WS_EX_TOOLWINDOW | WS_EX_TOPMOST
		className,
		title,
		0x80000000|0x10000000, // WS_POPUP | WS_VISIBLE
		x, y, windowWidth, windowHeight,
		0, 0, hInstance, 0,
	)

	if a.hwnd == 0 {
		fmt.Fprintf(os.Stderr, "Failed to create window, error: %d\n", getLastError())
		return
	}

	fmt.Printf("Window created: hwnd=%v\n", a.hwnd)

	// Set window transparency (alpha = 254, almost fully visible)
	// Don't use DWM blur to avoid ghosting
	setLayeredWindowAttributes(a.hwnd, 0, 254, 2)

	// Set timer for updates (every 500ms)
	setTimer(a.hwnd, 1, 500, 0)
	// Set timer to keep window on top (every 2 seconds)
	setTimer(a.hwnd, 2, 2000, 0)

	showWindow(a.hwnd, 5)
	updateWindow(a.hwnd)

	fmt.Println("Window shown, entering message loop")

	var m msg
	for getMessage(&m, 0, 0, 0) != 0 {
		translateMessage(&m)
		dispatchMessage(&m)
	}
}

func (a *App) onReady() {
	systray.SetTitle("📊")
	systray.SetTooltip("WinStatGo - System Monitor")

	mShow := systray.AddMenuItem("Show/Hide", "Toggle floating window")
	systray.AddSeparator()
	mStats := systray.AddMenuItem("Show Stats", "Show statistics")
	mSettings := systray.AddMenuItem("Settings", "Open settings")
	systray.AddSeparator()
	mAutoStart := systray.AddMenuItemCheckbox("Auto Start", "Start with Windows", a.config.General.AutoStart)
	systray.AddSeparator()
	mAbout := systray.AddMenuItem("About", "About")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit WinStatGo")

	go func() {
		for {
			select {
			case <-mShow.ClickedCh:
				a.toggleWindow()
			case <-mStats.ClickedCh:
				a.showStats()
			case <-mSettings.ClickedCh:
				a.openSettings()
			case <-mAutoStart.ClickedCh:
				if mAutoStart.Checked() {
					mAutoStart.Uncheck()
					a.config.General.AutoStart = false
				} else {
					mAutoStart.Check()
					a.config.General.AutoStart = true
				}
				a.config.Save()
			case <-mAbout.ClickedCh:
				a.showAbout()
			case <-mQuit.ClickedCh:
				a.Exit()
			}
		}
	}()
}

func (a *App) onExit() {
	a.Stop()
}

func (a *App) toggleWindow() {
	if a.hwnd == 0 {
		return
	}
	a.mu.RLock()
	visible := a.windowVisible
	a.mu.RUnlock()

	if visible {
		showWindow(a.hwnd, 0)
		a.mu.Lock()
		a.windowVisible = false
		a.mu.Unlock()
	} else {
		showWindow(a.hwnd, 5)
		setForegroundWindow(a.hwnd)
		a.mu.Lock()
		a.windowVisible = true
		a.mu.Unlock()
	}
}

func (a *App) showStats() {
	a.mu.RLock()
	data := a.lastData
	a.mu.RUnlock()
	fmt.Printf("\n[WinStatGo] ↑%s ↓%s | CPU:%.1f%% MEM:%.1f%%\n",
		collector.FormatSpeed(data.UploadSpeed),
		collector.FormatSpeed(data.DownloadSpeed),
		data.CPUUsage, data.MemoryUsage)
}

func (a *App) openSettings() {
	configDir := a.config.GetFilePath()
	for i := len(configDir) - 1; i >= 0; i-- {
		if configDir[i] == '\\' || configDir[i] == '/' {
			configDir = configDir[:i]
			break
		}
	}
	fmt.Printf("Settings: %s\n", configDir)
	if runtime.GOOS == "windows" {
		exec.Command("explorer", configDir).Start()
	}
}

func (a *App) showAbout() {
	fmt.Println("\nWinStatGo v1.0.0 - https://github.com/code-bobbo/winstatgo")
}

func (a *App) collectLoop() {
	interval := time.Duration(a.config.Network.UpdateInterval) * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	time.Sleep(100 * time.Millisecond)
	a.collect()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			a.collect()
		}
	}
}

func (a *App) collect() {
	data := UpdateData{Timestamp: time.Now()}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if a.config.Display.ShowNetwork && a.networkCollector != nil {
		metrics, _ := a.networkCollector.Collect(ctx)
		for _, m := range metrics {
			if m.Name == "upload_speed" {
				data.UploadSpeed = uint64(m.Value)
			}
			if m.Name == "download_speed" {
				data.DownloadSpeed = uint64(m.Value)
			}
		}
	}
	if a.config.Display.ShowCPU && a.cpuCollector != nil {
		metrics, _ := a.cpuCollector.Collect(ctx)
		for _, m := range metrics {
			if m.Name == "usage" {
				data.CPUUsage = m.Value
			}
		}
	}
	if a.config.Display.ShowMemory && a.memoryCollector != nil {
		stats, _ := a.memoryCollector.GetStats()
		data.MemoryUsage = stats.Usage
		data.MemoryUsed = stats.Used
	}

	a.mu.Lock()
	a.lastData = data
	a.mu.Unlock()
}

func (a *App) Stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.running {
		return
	}
	a.running = false
	if a.cancel != nil {
		a.cancel()
	}
	if a.hwnd != 0 {
		destroyWindow(a.hwnd)
	}
	collector.Cleanup()
}

func (a *App) GetConfig() *config.Config { return a.config }
func (a *App) SaveConfig() error        { return a.config.Save() }
func (a *App) Exit() {
	a.Stop()
	systray.Quit()
	os.Exit(0)
}

// Win32 types and functions
type HBRUSH uintptr

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     windows.Handle
	hIcon         windows.Handle
	hCursor       windows.Handle
	hbrBackground HBRUSH
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       windows.Handle
}

type paintStruct struct {
	hdc         windows.Handle
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type rect struct{ left, top, right, bottom int32 }

type msg struct {
	hwnd     windows.HWND
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       struct{ x, y int32 }
	lPrivate uintptr
}

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassExW        = user32.NewProc("RegisterClassExW")
	procCreateWindowExW         = user32.NewProc("CreateWindowExW")
	procDefWindowProcW          = user32.NewProc("DefWindowProcW")
	procGetMessageW             = user32.NewProc("GetMessageW")
	procTranslateMessage        = user32.NewProc("TranslateMessage")
	procDispatchMessageW        = user32.NewProc("DispatchMessageW")
	procPostQuitMessage         = user32.NewProc("PostQuitMessage")
	procShowWindow              = user32.NewProc("ShowWindow")
	procUpdateWindow            = user32.NewProc("UpdateWindow")
	procDestroyWindow           = user32.NewProc("DestroyWindow")
	procInvalidateRect          = user32.NewProc("InvalidateRect")
	procGetClientRect           = user32.NewProc("GetClientRect")
	procSetTimer                = user32.NewProc("SetTimer")
	procLoadCursorW             = user32.NewProc("LoadCursorW")
	procSetForegroundWindow     = user32.NewProc("SetForegroundWindow")
	procBeginPaint              = user32.NewProc("BeginPaint")
	procEndPaint                = user32.NewProc("EndPaint")
	procFindWindowW             = user32.NewProc("FindWindowW")
	procGetWindowRect           = user32.NewProc("GetWindowRect")
	procGetSystemMetrics        = user32.NewProc("GetSystemMetrics")
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	procFindWindowExW            = user32.NewProc("FindWindowExW")
	procSetWindowPos             = user32.NewProc("SetWindowPos")

	procTextOutW        = gdi32.NewProc("TextOutW")
	procSetTextColor    = gdi32.NewProc("SetTextColor")
	procSetBkMode       = gdi32.NewProc("SetBkMode")
	procCreateFontW     = gdi32.NewProc("CreateFontW")
	procSelectObject    = gdi32.NewProc("SelectObject")
	procDeleteObject    = gdi32.NewProc("DeleteObject")
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procFillRect        = user32.NewProc("FillRect")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procGetLastError     = kernel32.NewProc("GetLastError")
)

func getModuleHandle(name *uint16) windows.Handle {
	r, _, _ := procGetModuleHandleW.Call(uintptr(unsafe.Pointer(name)))
	return windows.Handle(r)
}
func getLastError() uint32 {
	r, _, _ := procGetLastError.Call()
	return uint32(r)
}
func registerClassEx(wc *wndClassEx) uint16 {
	r, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(wc)))
	return uint16(r)
}
func createWindowEx(exStyle uint32, className, title *uint16, style uint32, x, y, w, h int32, parent, menu windows.Handle, instance windows.Handle, param uintptr) windows.HWND {
	r, _, _ := procCreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(parent), uintptr(menu), uintptr(instance), param)
	return windows.HWND(r)
}
func defWindowProc(hwnd windows.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r
}
func getMessage(m *msg, hwnd windows.HWND, min, max uint32) int32 {
	r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(m)), uintptr(hwnd), uintptr(min), uintptr(max))
	return int32(r)
}
func translateMessage(m *msg) bool {
	r, _, _ := procTranslateMessage.Call(uintptr(unsafe.Pointer(m)))
	return r != 0
}
func dispatchMessage(m *msg) uintptr {
	r, _, _ := procDispatchMessageW.Call(uintptr(unsafe.Pointer(m)))
	return r
}
func postQuitMessage(code int32) { procPostQuitMessage.Call(uintptr(code)) }
func showWindow(hwnd windows.HWND, cmdShow int32) bool {
	r, _, _ := procShowWindow.Call(uintptr(hwnd), uintptr(cmdShow))
	return r != 0
}
func updateWindow(hwnd windows.HWND) bool {
	r, _, _ := procUpdateWindow.Call(uintptr(hwnd))
	return r != 0
}
func destroyWindow(hwnd windows.HWND) bool {
	r, _, _ := procDestroyWindow.Call(uintptr(hwnd))
	return r != 0
}
func invalidateRect(hwnd windows.HWND, rc *rect, erase bool) bool {
	var e uintptr
	if erase {
		e = 1
	}
	r, _, _ := procInvalidateRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(rc)), e)
	return r != 0
}
func getClientRect(hwnd windows.HWND, rc *rect) bool {
	r, _, _ := procGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(rc)))
	return r != 0
}
func setTimer(hwnd windows.HWND, id uintptr, ms uint32, proc uintptr) uintptr {
	r, _, _ := procSetTimer.Call(uintptr(hwnd), id, uintptr(ms), proc)
	return r
}
func loadCursor(instance windows.Handle, id uintptr) windows.Handle {
	r, _, _ := procLoadCursorW.Call(uintptr(instance), id)
	return windows.Handle(r)
}
func setForegroundWindow(hwnd windows.HWND) bool {
	r, _, _ := procSetForegroundWindow.Call(uintptr(hwnd))
	return r != 0
}
func beginPaint(hwnd windows.HWND, ps *paintStruct) windows.Handle {
	r, _, _ := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(ps)))
	return windows.Handle(r)
}
func endPaint(hwnd windows.HWND, ps *paintStruct) bool {
	r, _, _ := procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(ps)))
	return r != 0
}
func textOut(hdc windows.Handle, x, y int32, text string) bool {
	ptr, _ := windows.UTF16PtrFromString(text)
	r, _, _ := procTextOutW.Call(uintptr(hdc), uintptr(x), uintptr(y), uintptr(unsafe.Pointer(ptr)), uintptr(len(text)))
	return r != 0
}
func setTextColor(hdc windows.Handle, color uint32) uint32 {
	r, _, _ := procSetTextColor.Call(uintptr(hdc), uintptr(color))
	return uint32(r)
}
func setBkMode(hdc windows.Handle, mode int32) int32 {
	r, _, _ := procSetBkMode.Call(uintptr(hdc), uintptr(mode))
	return int32(r)
}
func createFont(height, width, esc, orient int32, weight int32, italic, underline, strikeout, charset, output, clip, quality, pitch uint32, face string) windows.Handle {
	ptr, _ := windows.UTF16PtrFromString(face)
	r, _, _ := procCreateFontW.Call(uintptr(height), uintptr(width), uintptr(esc), uintptr(orient), uintptr(weight), uintptr(italic), uintptr(underline), uintptr(strikeout), uintptr(charset), uintptr(output), uintptr(clip), uintptr(quality), uintptr(pitch), uintptr(unsafe.Pointer(ptr)))
	return windows.Handle(r)
}
func selectObject(hdc, obj windows.Handle) windows.Handle {
	r, _, _ := procSelectObject.Call(uintptr(hdc), uintptr(obj))
	return windows.Handle(r)
}
func deleteObject(obj windows.Handle) bool {
	r, _, _ := procDeleteObject.Call(uintptr(obj))
	return r != 0
}
func createSolidBrush(color uint32) HBRUSH {
	r, _, _ := procCreateSolidBrush.Call(uintptr(color))
	return HBRUSH(r)
}
func fillRect(hdc windows.Handle, rc *rect, brush HBRUSH) int32 {
	r, _, _ := procFillRect.Call(uintptr(hdc), uintptr(unsafe.Pointer(rc)), uintptr(brush))
	return int32(r)
}
func getTaskbarRect() rect {
	var r rect
	className, _ := windows.UTF16PtrFromString("Shell_TrayWnd")
	hTaskbar, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(className)), 0)
	if hTaskbar != 0 {
		procGetWindowRect.Call(hTaskbar, uintptr(unsafe.Pointer(&r)))
	}
	return r
}

// getTrayNotifyRect finds the tray notification area (clock, icons, etc.)
func getTrayNotifyRect() rect {
	var r rect

	// Find taskbar first
	taskbarClass, _ := windows.UTF16PtrFromString("Shell_TrayWnd")
	hTaskbar, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(taskbarClass)), 0)
	if hTaskbar == 0 {
		return r
	}

	// Find TrayNotifyWnd child window (contains clock and tray icons)
	trayClass, _ := windows.UTF16PtrFromString("TrayNotifyWnd")
	hTray := findWindowEx(hTaskbar, 0, trayClass, nil)
	if hTray != 0 {
		procGetWindowRect.Call(hTray, uintptr(unsafe.Pointer(&r)))
		return r
	}

	// Alternative: look for "Clock" window
	clockClass, _ := windows.UTF16PtrFromString("Clock")
	hClock := findWindowEx(hTaskbar, 0, clockClass, nil)
	if hClock != 0 {
		procGetWindowRect.Call(hClock, uintptr(unsafe.Pointer(&r)))
		return r
	}

	// Fallback: estimate tray area from taskbar
	taskbarRect := getTaskbarRect()
	if taskbarRect.right > 0 {
		// Estimate: tray is last ~150 pixels of taskbar
		r.left = taskbarRect.right - 150
		r.right = taskbarRect.right
		r.top = taskbarRect.top
		r.bottom = taskbarRect.bottom
	}

	return r
}
func getSystemMetrics(index int32) int32 {
	r, _, _ := procGetSystemMetrics.Call(uintptr(index))
	return int32(r)
}
func setLayeredWindowAttributes(hwnd windows.HWND, crKey uint32, bAlpha byte, dwFlags uint32) bool {
	r, _, _ := procSetLayeredWindowAttributes.Call(uintptr(hwnd), uintptr(crKey), uintptr(bAlpha), uintptr(dwFlags))
	return r != 0
}
func findWindowEx(parent uintptr, childAfter uintptr, className *uint16, title *uint16) uintptr {
	r, _, _ := procFindWindowExW.Call(parent, childAfter, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)))
	return r
}
func setWindowPos(hwnd windows.HWND, insertAfter int32, x, y, w, h int32, flags uint32) bool {
	r, _, _ := procSetWindowPos.Call(uintptr(hwnd), uintptr(insertAfter), uintptr(x), uintptr(y), uintptr(w), uintptr(h), uintptr(flags))
	return r != 0
}
