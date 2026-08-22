package process

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	procEnumWindows              = user32.NewProc("EnumWindows")
	procGetWindowTextW           = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW     = user32.NewProc("GetWindowTextLengthW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procShowWindow               = user32.NewProc("ShowWindow")
	procSetForeground            = user32.NewProc("SetForegroundWindow")
	procPostMessage              = user32.NewProc("PostMessageW")
)

var enumWindowsCallback = syscall.NewCallback(enumWindowsProc)

const (
	SW_HIDE            = 0
	SW_SHOWNORMAL      = 1
	SW_SHOWMINIMIZED   = 2
	SW_SHOWMAXIMIZED   = 3
	SW_SHOWNOACTIVATE  = 4
	SW_SHOW            = 5
	SW_MINIMIZE        = 6
	SW_SHOWMINNOACTIVE = 7
	SW_SHOWNA          = 8
	SW_RESTORE         = 9
	SW_SHOWDEFAULT     = 10
	WM_CLOSE           = 0x0010
)

type WindowInfo struct {
	Handle uintptr
	PID    int32
	Title  string
}

func getWindowText(hwnd uintptr) string {

	length, _, _ := procGetWindowTextLengthW.Call(hwnd)

	if length == 0 {
		return ""
	}

	buffer := make([]uint16, length+1)

	procGetWindowTextW.Call(
		hwnd,
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(length+1),
	)

	return syscall.UTF16ToString(buffer)

}

func isWindowVisible(hwnd uintptr) bool {

	ret, _, _ := procIsWindowVisible.Call(hwnd)

	return ret != 0

}

func getWindowPID(hwnd uintptr) int32 {

	var pid uint32

	procGetWindowThreadProcessId.Call(
		hwnd,
		uintptr(unsafe.Pointer(&pid)),
	)

	return int32(pid)

}

func (m *Manager) GetApplications() ([]Process, error) {
	processes, _ := m.GetProcesses()

	visible := make([]Process, 0)

	for _, p := range processes {

		if !p.HasWindow {
			continue
		}

		if p.Title == "" {
			continue
		}

		if p.Exe == "" {
			continue
		}

		visible = append(visible, p)
	}

	return visible, nil
}

var enumResult *[]WindowInfo

func enumWindowsProc(hwnd uintptr, lparam uintptr) uintptr {

	result := (*[]WindowInfo)(unsafe.Pointer(lparam))

	if !isWindowVisible(hwnd) {
		return 1
	}

	title := getWindowText(hwnd)

	if title == "" {
		return 1
	}

	*result = append(*result, WindowInfo{
		Handle: hwnd,
		PID:    getWindowPID(hwnd),
		Title:  title,
	})

	return 1
}

func EnumVisibleWindows() ([]WindowInfo, error) {

	result := make([]WindowInfo, 0, 32)

	ret, _, err := procEnumWindows.Call(
		enumWindowsCallback,
		uintptr(unsafe.Pointer(&result)),
	)

	if ret == 0 {
		return nil, err
	}

	return result, nil
}

func showWindow(hwnd uintptr, cmd int) error {

	ret, _, err := procShowWindow.Call(
		hwnd,
		uintptr(cmd),
	)

	if ret == 0 {
		return err
	}

	return nil
}

func MinimizeWindow(hwnd uintptr) error {
	return showWindow(hwnd, SW_MINIMIZE)
}

func RestoreWindow(hwnd uintptr) error {
	return showWindow(hwnd, SW_RESTORE)
}

func FocusWindow(hwnd uintptr) error {

	ret, _, err := procSetForeground.Call(hwnd)

	if ret == 0 {
		return err
	}

	return nil
}

func CloseWindow(hwnd uintptr) error {

	ret, _, err := procPostMessage.Call(
		hwnd,
		WM_CLOSE,
		0,
		0,
	)

	if ret == 0 {
		return err
	}

	return nil
}
