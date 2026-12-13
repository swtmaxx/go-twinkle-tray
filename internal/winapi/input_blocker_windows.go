//go:build windows

package winapi

import (
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"go-twinkle-tray/internal/config"
)

var (
	procSetWindowsHookExW   = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32.NewProc("CallNextHookEx")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procPeekMessageW        = user32.NewProc("PeekMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procPostThreadMessageW  = user32.NewProc("PostThreadMessageW")
	procGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	procGetCurrentThreadId  = kernel32.NewProc("GetCurrentThreadId")
)

const (
	whKeyboardLL = 13
	whMouseLL    = 14
	hcAction     = 0
	wmQuit       = 0x0012
	wmKeyDown    = 0x0100
	wmKeyUp      = 0x0101
	wmSysKeyDown = 0x0104
	wmSysKeyUp   = 0x0105

	vkShift    = 0x10
	vkControl  = 0x11
	vkMenu     = 0x12
	vkEscape   = 0x1B
	vkLWin     = 0x5B
	vkRWin     = 0x5C
	vkLShift   = 0xA0
	vkRShift   = 0xA1
	vkLControl = 0xA2
	vkRControl = 0xA3
	vkLMenu    = 0xA4
	vkRMenu    = 0xA5
)

type kbdLLHookStruct struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type parsedCombo struct {
	ctrl, alt, shift, win bool
	vk                    uint32
}

type blockerInstance struct {
	mu           sync.Mutex
	threadID     uint32
	done         chan struct{}
	stopped      bool
	mode         config.InputBlockMode
	unlockCombos []parsedCombo
	escTimes     []time.Time
	escDown      bool
	ctrlDown     bool
	altDown      bool
	shiftDown    bool
	winDown      bool
	triggered    bool
	onUnlock     func()
}

var (
	blockerLifecycleMu sync.Mutex
	activeBlockerMu    sync.Mutex
	activeBlocker      *blockerInstance
	hookCBOnce         sync.Once
	mouseHookCB        uintptr
	kbdHookCB          uintptr
)

func getHookCallbacks() (uintptr, uintptr) {
	hookCBOnce.Do(func() {
		mouseHookCB = syscall.NewCallback(mouseHookProc)
		kbdHookCB = syscall.NewCallback(keyboardHookProc)
	})
	return mouseHookCB, kbdHookCB
}

func StartInputBlocker(mode config.InputBlockMode, unlockCombos []string, onUnlock func()) InputBlocker {
	blockerLifecycleMu.Lock()
	defer blockerLifecycleMu.Unlock()

	combos := make([]parsedCombo, 0, len(unlockCombos))
	for _, s := range unlockCombos {
		if c, ok := parseCombo(s); ok {
			combos = append(combos, c)
		}
	}
	inst := &blockerInstance{
		done:         make(chan struct{}),
		mode:         mode,
		unlockCombos: combos,
		onUnlock:     onUnlock,
	}

	activeBlockerMu.Lock()
	prev := activeBlocker
	activeBlocker = inst
	activeBlockerMu.Unlock()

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
		// Force creation of the Windows message queue on this thread before publishing threadID.
		_, _, _ = procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)

		tid, _, _ := procGetCurrentThreadId.Call()
		inst.mu.Lock()
		inst.threadID = uint32(tid)
		stopNow := inst.stopped
		inst.mu.Unlock()

		var hMouse, hKbd uintptr
		if !stopNow {
			mouseCB, kbdCB := getHookCallbacks()
			hMouse, _, _ = procSetWindowsHookExW.Call(whMouseLL, mouseCB, 0, 0)
			hKbd, _, _ = procSetWindowsHookExW.Call(whKeyboardLL, kbdCB, 0, 0)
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

		if hMouse != 0 {
			_, _, _ = procUnhookWindowsHookEx.Call(hMouse)
		}
		if hKbd != 0 {
			_, _, _ = procUnhookWindowsHookEx.Call(hKbd)
		}
	}()
	<-ready
	return inst
}

func (b *blockerInstance) Stop() {
	b.mu.Lock()
	if b.stopped {
		done := b.done
		b.mu.Unlock()
		if done != nil {
			select {
			case <-done:
			case <-time.After(time.Second):
			}
		}
		return
	}
	b.stopped = true
	tid := b.threadID
	done := b.done
	b.mu.Unlock()

	activeBlockerMu.Lock()
	if activeBlocker == b {
		activeBlocker = nil
	}
	activeBlockerMu.Unlock()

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

func mouseHookProc(code int32, wParam, lParam uintptr) uintptr {
	if code == hcAction {
		activeBlockerMu.Lock()
		b := activeBlocker
		activeBlockerMu.Unlock()
		if b != nil {
			return 1
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
}

func keyboardHookProc(code int32, wParam, lParam uintptr) uintptr {
	if code != hcAction {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}

	activeBlockerMu.Lock()
	b := activeBlocker
	activeBlockerMu.Unlock()
	if b == nil {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}

	kbd := *(*kbdLLHookStruct)(*(*unsafe.Pointer)(unsafe.Pointer(&lParam)))
	msg := uint32(wParam)
	isDown := msg == wmKeyDown || msg == wmSysKeyDown
	isUp := msg == wmKeyUp || msg == wmSysKeyUp

	var unlockFn func()
	blockAll := false

	b.mu.Lock()
	blockAll = b.mode == config.BlockAll

	switch kbd.VkCode {
	case vkControl, vkLControl, vkRControl:
		if isUp {
			b.ctrlDown = false
		} else if isDown {
			b.ctrlDown = true
		}
	case vkMenu, vkLMenu, vkRMenu:
		if isUp {
			b.altDown = false
		} else if isDown {
			b.altDown = true
		}
	case vkShift, vkLShift, vkRShift:
		if isUp {
			b.shiftDown = false
		} else if isDown {
			b.shiftDown = true
		}
	case vkLWin, vkRWin:
		if isUp {
			b.winDown = false
		} else if isDown {
			b.winDown = true
		}
	}

	if kbd.VkCode == vkEscape {
		if isUp {
			b.escDown = false
		} else if isDown && !b.escDown {
			b.escDown = true
			now := time.Now()
			kept := b.escTimes[:0]
			for _, t := range b.escTimes {
				if now.Sub(t) <= 1500*time.Millisecond {
					kept = append(kept, t)
				}
			}
			b.escTimes = append(kept, now)
			if len(b.escTimes) >= 3 && !b.triggered {
				b.escTimes = nil
				b.triggered = true
				unlockFn = b.onUnlock
			}
		}
	}

	if unlockFn == nil && isDown && !b.triggered {
		ctrl := b.ctrlDown || isVkDown(vkControl)
		alt := b.altDown || isVkDown(vkMenu)
		shift := b.shiftDown || isVkDown(vkShift)
		win := b.winDown || isVkDown(vkLWin) || isVkDown(vkRWin)
		for _, c := range b.unlockCombos {
			if c.vk == kbd.VkCode && c.ctrl == ctrl && c.alt == alt && c.shift == shift && c.win == win {
				b.triggered = true
				unlockFn = b.onUnlock
				break
			}
		}
	}
	b.mu.Unlock()

	if unlockFn != nil {
		go unlockFn()
	}

	if blockAll && !isUp {
		return 1
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
}

func isVkDown(vk int32) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return (uint16(r) & 0x8000) != 0
}

func parseCombo(s string) (parsedCombo, bool) {
	var c parsedCombo
	parts := strings.Split(s, "+")
	if len(parts) == 0 {
		return c, false
	}
	keyPart := strings.TrimSpace(parts[len(parts)-1])
	for _, p := range parts[:len(parts)-1] {
		tok := strings.ToLower(strings.TrimSpace(p))
		if tok == "" {
			return c, false
		}
		switch tok {
		case "ctrl", "control":
			c.ctrl = true
		case "alt":
			c.alt = true
		case "shift":
			c.shift = true
		case "win", "super":
			c.win = true
		default:
			return c, false
		}
	}
	vk, ok := parseKeyName(keyPart)
	if !ok {
		return c, false
	}
	c.vk = vk
	return c, true
}

func parseKeyName(k string) (uint32, bool) {
	u := strings.ToUpper(strings.TrimSpace(k))
	switch u {
	case "ESC", "ESCAPE":
		return 0x1B, true
	case "TAB":
		return 0x09, true
	case "HOME":
		return 0x24, true
	case "END":
		return 0x23, true
	case "UP":
		return 0x26, true
	case "DOWN":
		return 0x28, true
	case "LEFT":
		return 0x25, true
	case "RIGHT":
		return 0x27, true
	case "SPACE":
		return 0x20, true
	case "ENTER", "RETURN":
		return 0x0D, true
	case "PGUP", "PAGEUP":
		return 0x21, true
	case "PGDN", "PAGEDOWN":
		return 0x22, true
	case "CAPSLOCK", "CAPS":
		return 0x14, true
	case "INSERT", "INS":
		return 0x2D, true
	case "DELETE", "DEL":
		return 0x2E, true
	case "PRINTSCREEN", "PRTSC":
		return 0x2C, true
	case "SCROLLLOCK":
		return 0x91, true
	case "PAUSE":
		return 0x13, true
	case "NUMLOCK":
		return 0x90, true
	case "-":
		return 0xBD, true
	case "=":
		return 0xBB, true
	case "[":
		return 0xDB, true
	case "]":
		return 0xDD, true
	case `\`:
		return 0xDC, true
	case ";":
		return 0xBA, true
	case "'":
		return 0xDE, true
	case "`":
		return 0xC0, true
	case ",":
		return 0xBC, true
	case ".":
		return 0xBE, true
	case "/":
		return 0xBF, true
	}
	if strings.HasPrefix(u, "F") {
		if n, err := strconv.Atoi(u[1:]); err == nil && n >= 1 && n <= 24 {
			return uint32(0x70 + n - 1), true
		}
	}
	if len(u) == 1 && ((u[0] >= 'A' && u[0] <= 'Z') || (u[0] >= '0' && u[0] <= '9')) {
		return uint32(u[0]), true
	}
	if strings.HasPrefix(u, "0X") {
		if v, err := strconv.ParseUint(u[2:], 16, 32); err == nil {
			return uint32(v), true
		}
	}
	return 0, false
}
