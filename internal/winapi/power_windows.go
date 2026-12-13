//go:build windows

package winapi

import (
	"encoding/binary"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procRegisterClassExW                 = user32.NewProc("RegisterClassExW")
	procCreateWindowExW                  = user32.NewProc("CreateWindowExW")
	procDestroyWindow                    = user32.NewProc("DestroyWindow")
	procDefWindowProcW                   = user32.NewProc("DefWindowProcW")
	procPostQuitMessage                  = user32.NewProc("PostQuitMessage")
	procRegisterPowerSettingNotification = user32.NewProc("RegisterPowerSettingNotification")
	procUnregisterPowerSettingNotif      = user32.NewProc("UnregisterPowerSettingNotification")
	procGetModuleHandleW                 = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy            = 0x0002
	wmClose              = 0x0010
	wmPowerBroadcast     = 0x0218
	pbtApmResumeAuto     = 0x0012
	pbtPowerSettingChg   = 0x8013
	deviceNotifyWinHandl = 0
	wsOverlapped         = 0x00000000
)

// GUID_SESSION_DISPLAY_STATUS = {2B84C20E-AD23-4DDF-93DB-05FFBD7EFCA5}
var guidSessionDisplayStatus = windows.GUID{
	Data1: 0x2B84C20E,
	Data2: 0xAD23,
	Data3: 0x4DDF,
	Data4: [8]byte{0x93, 0xDB, 0x05, 0xFF, 0xBD, 0x7E, 0xFC, 0xA5},
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type powerBroadcastSetting struct {
	PowerSetting windows.GUID
	DataLength   uint32
	Data         [4]byte
}

var (
	powerClassOnce sync.Once
	powerClassPtr  *uint16
	powerWndProcCB uintptr

	powerLifecycleMu sync.Mutex
	powerMu          sync.Mutex
	powerCallback    func(PowerEvent)
	activePower      *winPowerWatcher
	powerWindows     = map[uintptr]*winPowerWatcher{}
)

type winPowerWatcher struct {
	mu         sync.Mutex
	hwnd       uintptr
	reg        uintptr
	firstEvent bool
	destroyed  bool
	done       chan struct{}
	stopped    bool
}

func initPowerClass() (*uint16, uintptr) {
	powerClassOnce.Do(func() {
		powerWndProcCB = syscall.NewCallback(powerWndProc)
		clsName, _ := windows.UTF16PtrFromString("GoTwinkleTrayPowerWatcher")
		powerClassPtr = clsName
		hInst, _, _ := procGetModuleHandleW.Call(0)
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			LpfnWndProc:   powerWndProcCB,
			HInstance:     hInst,
			LpszClassName: clsName,
		}
		_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
	return powerClassPtr, powerWndProcCB
}

func StartPowerWatcher(cb func(PowerEvent)) PowerWatcher {
	powerLifecycleMu.Lock()
	defer powerLifecycleMu.Unlock()

	powerMu.Lock()
	prev := activePower
	powerCallback = cb
	w := &winPowerWatcher{
		firstEvent: true,
		done:       make(chan struct{}),
	}
	activePower = w
	powerMu.Unlock()

	if prev != nil {
		prev.Stop()
	}

	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(w.done)

		w.mu.Lock()
		alreadyStopped := w.stopped
		w.mu.Unlock()
		if alreadyStopped {
			close(ready)
			return
		}

		clsPtr, _ := initPowerClass()
		hInst, _, _ := procGetModuleHandleW.Call(0)
		winTitle, _ := windows.UTF16PtrFromString("GoTwinklePower")
		hwnd, _, _ := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(clsPtr)),
			uintptr(unsafe.Pointer(winTitle)),
			wsOverlapped,
			0, 0, 0, 0,
			0, 0, hInst, 0,
		)

		var reg uintptr
		if hwnd != 0 {
			powerMu.Lock()
			powerWindows[hwnd] = w
			powerMu.Unlock()
			reg, _, _ = procRegisterPowerSettingNotification.Call(
				hwnd,
				uintptr(unsafe.Pointer(&guidSessionDisplayStatus)),
				deviceNotifyWinHandl,
			)
		}

		w.mu.Lock()
		w.hwnd = hwnd
		w.reg = reg
		stopNow := w.stopped
		w.mu.Unlock()
		close(ready)

		if hwnd != 0 {
			if stopNow {
				_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
			}
			var msg winMsg
			for {
				ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
				if int32(ret) <= 0 {
					break
				}
				_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
				_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
			}
			w.mu.Lock()
			remReg := w.reg
			w.reg = 0
			wasDestroyed := w.destroyed
			w.destroyed = true
			w.mu.Unlock()
			if remReg != 0 {
				_, _, _ = procUnregisterPowerSettingNotif.Call(remReg)
			}
			if !wasDestroyed {
				_, _, _ = procDestroyWindow.Call(hwnd)
			}
			powerMu.Lock()
			delete(powerWindows, hwnd)
			powerMu.Unlock()
		}
	}()
	<-ready
	return w
}

func (w *winPowerWatcher) Stop() {
	w.mu.Lock()
	if w.stopped {
		done := w.done
		w.mu.Unlock()
		if done != nil {
			select {
			case <-done:
			case <-time.After(time.Second):
			}
		}
		return
	}
	w.stopped = true
	hwnd := w.hwnd
	done := w.done
	w.mu.Unlock()

	powerMu.Lock()
	if activePower == w {
		activePower = nil
		powerCallback = nil
	}
	powerMu.Unlock()

	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
		if done != nil {
			select {
			case <-done:
			case <-time.After(time.Second):
			}
		}
	}
}

func powerWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	powerMu.Lock()
	w := powerWindows[hwnd]
	powerMu.Unlock()

	switch msg {
	case wmClose:
		if w != nil {
			w.mu.Lock()
			r := w.reg
			w.reg = 0
			w.mu.Unlock()
			if r != 0 {
				_, _, _ = procUnregisterPowerSettingNotif.Call(r)
			}
		}
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if w != nil {
			w.mu.Lock()
			w.destroyed = true
			r := w.reg
			w.reg = 0
			w.mu.Unlock()
			if r != 0 {
				_, _, _ = procUnregisterPowerSettingNotif.Call(r)
			}
		}
		powerMu.Lock()
		delete(powerWindows, hwnd)
		powerMu.Unlock()
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	case wmPowerBroadcast:
		var ev *PowerEvent
		switch uint32(wParam) {
		case pbtApmResumeAuto:
			e := PowerResume
			ev = &e
		case pbtPowerSettingChg:
			if lParam != 0 {
				pbs := (*powerBroadcastSetting)(*(*unsafe.Pointer)(unsafe.Pointer(&lParam)))
				if pbs.PowerSetting == guidSessionDisplayStatus && pbs.DataLength >= 4 {
					val := binary.LittleEndian.Uint32(pbs.Data[:4])
					var e PowerEvent
					var matched bool
					switch val {
					case 0:
						e, matched = PowerMonitorOff, true
					case 1:
						e, matched = PowerMonitorOn, true
					case 2:
						e, matched = PowerMonitorDim, true
					}
					if matched {
						if w != nil {
							w.mu.Lock()
							if w.firstEvent {
								w.firstEvent = false
								w.mu.Unlock()
								return 1
							}
							w.mu.Unlock()
						}
						ev = &e
					}
				}
			}
		}
		if ev != nil {
			powerMu.Lock()
			cb := powerCallback
			powerMu.Unlock()
			if cb != nil {
				e := *ev
				go cb(e)
			}
			return 1
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
