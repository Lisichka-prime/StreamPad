package process

import (
	"errors"
	"sync"
	"time"

	gprocess "github.com/shirou/gopsutil/v4/process"
)

type Manager struct {
	processes []Process
	windowMap map[int32]WindowInfo
	mu        sync.RWMutex
}

func NewManager() *Manager {

	return &Manager{
		windowMap: make(map[int32]WindowInfo),
	}
}

func (m *Manager) GetProcess(pid int32) (Process, bool) {

	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, p := range m.processes {

		if p.PID == pid {
			return p, true
		}
	}

	return Process{}, false
}

func (m *Manager) GetProcesses() ([]Process, error) {

	m.mu.RLock()
	defer m.mu.RUnlock()

	procs, err := gprocess.Processes()
	if err != nil {
		return nil, err
	}

	windows, err := EnumVisibleWindows()
	if err != nil {
		return nil, err
	}

	windowMap := make(map[int32]WindowInfo)

	for _, w := range windows {
		windowMap[w.PID] = w
	}

	result := make([]Process, 0, len(procs))

	for _, p := range procs {

		name, _ := p.Name()
		exe, _ := p.Exe()

		process := Process{
			PID:  p.Pid,
			Name: name,
			Exe:  exe,
		}

		if window, ok := windowMap[p.Pid]; ok {

			process.Title = window.Title
			process.Handle = window.Handle
			process.HasWindow = true

		}

		result = append(result, process)
	}

	copy(result, m.processes)
	return result, nil
}

func (m *Manager) GetVisibleProcesses() []Process {

	processes, _ := m.GetProcesses()

	result := make([]Process, 0)

	for _, p := range processes {

		if !p.HasWindow {
			continue
		}

		result = append(result, p)
	}

	return result
}

func (m *Manager) Refresh() error {

	procs, err := gprocess.Processes()
	if err != nil {
		return err
	}

	windows, err := EnumVisibleWindows()
	if err != nil {
		return err
	}

	windowMap := make(map[int32]WindowInfo)

	for _, w := range windows {
		windowMap[w.PID] = w
	}

	list := make([]Process, 0, len(procs))

	for _, p := range procs {

		name, _ := p.Name()
		exe, _ := p.Exe()

		process := Process{
			PID:  p.Pid,
			Name: name,
			Exe:  exe,
		}

		if window, ok := windowMap[p.Pid]; ok {
			process.Title = window.Title
			process.HasWindow = true
			process.Handle = window.Handle
		}

		list = append(list, process)
	}

	m.mu.Lock()

	m.processes = list
	m.windowMap = windowMap

	m.mu.Unlock()

	return nil
}

func (m *Manager) Start() {
	_ = m.Refresh()

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for range ticker.C {
			_ = m.Refresh()
		}
	}()
}

func (m *Manager) getWindow(pid int32) (WindowInfo, bool) {

	m.mu.RLock()
	defer m.mu.RUnlock()

	window, ok := m.windowMap[pid]

	return window, ok
}

func (m *Manager) Minimize(pid int32) error {

	window, ok := m.getWindow(pid)

	if !ok {
		return errors.New("window not found")
	}

	return MinimizeWindow(window.Handle)
}

func (m *Manager) Restore(pid int32) error {

	window, ok := m.getWindow(pid)

	if !ok {
		return errors.New("window not found")
	}

	return RestoreWindow(window.Handle)
}

func (m *Manager) Focus(pid int32) error {

	window, ok := m.getWindow(pid)

	if !ok {
		return errors.New("window not found")
	}

	return FocusWindow(window.Handle)
}

func (m *Manager) Close(pid int32) error {

	window, ok := m.getWindow(pid)

	if !ok {
		return errors.New("window not found")
	}

	return CloseWindow(window.Handle)
}
