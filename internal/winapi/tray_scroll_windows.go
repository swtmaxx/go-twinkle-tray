//go:build windows

package winapi

import (
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmMouseWheel = 0x020A
	wheelDelta   = 120
)

type msllHookStruct struct {
	Pt          struct{ X, Y int32 }
	MouseData   uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type trayScrollInstance struct {
	mu       sync.Mutex
	threadID uint32
	done     chan struct{}
	stopped  bool
	hasRect  bool
	left     int32
	top      int32
	right    int32
	bottom   int32
	onWheel  func(steps int)
}

var (
	trayScrollLifecycleMu sync.Mutex
	trayScrollMu          sync.Mutex
	activeTrayScroll      *trayScrollInstance
	trayScrollCBOnce      sync.Once
	trayScrollCB          uintptr
)

func getTrayScrollCallback() uintptr {
	trayScrollCBOnce.Do(func() {
		trayScrollCB = syscall.NewCallback(trayScrollHookProc)
	})
	return trayScrollCB
}

func StartTrayScrollWatcher(onWheel func(steps int)) TrayScrollWatcher {
	trayScrollLifecycleMu.Lock()
	defer trayScrollLifecycleMu.Unlock()

	inst := &trayScrollInstance{
		done:    make(chan struct{}),
		onWheel: onWheel,
	}

	trayScrollMu.Lock()
	prev := activeTrayScroll
	activeTrayScroll = inst
	trayScrollMu.Unlock()

	if prev != nil {
		prev.Stop()
	}

	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(inst.done)

		inst.mu.Lock()
		alreadyStopped := inst.stopped
		inst.mu.Unlock()
		if alreadyStopped {
			close(ready)
			return
		}

		var msg winMsg
		_, _, _ = procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)

		tid, _, _ := procGetCurrentThreadId.Call()
		inst.mu.Lock()
		inst.threadID = uint32(tid)
		stopNow := inst.stopped
		inst.mu.Unlock()

		var hHook uintptr
		if !stopNow {
			cb := getTrayScrollCallback()
			hHook, _, _ = procSetWindowsHookExW.Call(whMouseLL, cb, 0, 0)
		}
		close(ready)

		if !stopNow {
			for {
				ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
				if int32(ret) <= 0 {
					break
				}
				_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
				_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
			}
		}

		if hHook != 0 {
			_, _, _ = procUnhookWindowsHookEx.Call(hHook)
		}
	}()
	<-ready
	return inst
}

func (w *trayScrollInstance) UpdateRect(left, top, right, bottom int32) {
	w.mu.Lock()
	w.left = left
	w.top = top
	w.right = right
	w.bottom = bottom
	w.hasRect = right > left && bottom > top
	w.mu.Unlock()
}

func (w *trayScrollInstance) Stop() {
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
	tid := w.threadID
	done := w.done
	w.mu.Unlock()

	trayScrollMu.Lock()
	if activeTrayScroll == w {
		activeTrayScroll = nil
	}
	trayScrollMu.Unlock()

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

func trayScrollHookProc(code int32, wParam, lParam uintptr) uintptr {
	if code == hcAction && uint32(wParam) == wmMouseWheel && lParam != 0 {
		trayScrollMu.Lock()
		inst := activeTrayScroll
		trayScrollMu.Unlock()

		if inst != nil {
			ms := *(*msllHookStruct)(*(*unsafe.Pointer)(unsafe.Pointer(&lParam)))
			inst.mu.Lock()
			inRect := inst.hasRect &&
				ms.Pt.X >= inst.left && ms.Pt.X <= inst.right &&
				ms.Pt.Y >= inst.top && ms.Pt.Y <= inst.bottom
			cb := inst.onWheel
			inst.mu.Unlock()

			if inRect && cb != nil {
				delta := int(int16(ms.MouseData >> 16))
				steps := delta / wheelDelta
				if steps == 0 && delta != 0 {
					if delta > 0 {
						steps = 1
					} else {
						steps = -1
					}
				}
				if steps != 0 {
					go cb(steps)
				}
				return 1
			}
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
}
