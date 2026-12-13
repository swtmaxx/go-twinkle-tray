//go:build windows

package winapi

import (
	"runtime"
	"sync"
	"time"
	"unsafe"

	"go-twinkle-tray/internal/config"
)

var (
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey = user32.NewProc("UnregisterHotKey")
)

const (
	wmHotKey  = 0x0312
	modAlt    = 0x0001
	modCtrl   = 0x0002
	modShift  = 0x0004
	modWin    = 0x0008
	modNoRep  = 0x4000
)

type winHotkeyManager struct {
	lifecycleMu sync.Mutex
	mu          sync.Mutex
	threadID    uint32
	done        chan struct{}
}

func NewHotkeyManager() HotkeyManager {
	return &winHotkeyManager{}
}

func (m *winHotkeyManager) Reload(enabled bool, bindings []config.HotkeyBinding, onTrigger func(action, target, arg string)) {
	m.lifecycleMu.Lock()
	defer m.lifecycleMu.Unlock()
	m.stopLocked()
	if !enabled || len(bindings) == 0 {
		return
	}

	done := make(chan struct{})
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)

		var msg winMsg
		// Initialize thread message queue before advertising threadID.
		_, _, _ = procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)

		tid, _, _ := procGetCurrentThreadId.Call()
		m.mu.Lock()
		m.threadID = uint32(tid)
		m.done = done
		m.mu.Unlock()

		registered := make(map[int]config.HotkeyBinding)
		for i, b := range bindings {
			c, ok := parseCombo(b.Combo)
			if !ok {
				continue
			}
			var mods uint32 = modNoRep
			if c.alt {
				mods |= modAlt
			}
			if c.ctrl {
				mods |= modCtrl
			}
			if c.shift {
				mods |= modShift
			}
			if c.win {
				mods |= modWin
			}
			id := i + 1
			r, _, _ := procRegisterHotKey.Call(0, uintptr(id), uintptr(mods), uintptr(c.vk))
			if r != 0 {
				registered[id] = b
			}
		}
		close(ready)

		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			if msg.Message == wmHotKey {
				id := int(msg.WParam)
				if b, ok := registered[id]; ok && onTrigger != nil {
					go onTrigger(b.Action, b.Target, b.Arg)
				}
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}

		for id := range registered {
			_, _, _ = procUnregisterHotKey.Call(0, uintptr(id))
		}
	}()
	<-ready
}

func (m *winHotkeyManager) Stop() {
	m.lifecycleMu.Lock()
	defer m.lifecycleMu.Unlock()
	m.stopLocked()
}

func (m *winHotkeyManager) stopLocked() {
	m.mu.Lock()
	tid := m.threadID
	done := m.done
	m.threadID = 0
	m.done = nil
	m.mu.Unlock()
	if tid != 0 {
		_, _, _ = procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
		if done != nil {
			select {
			case <-done:
			case <-time.After(time.Second):
			}
		}
	}
}
