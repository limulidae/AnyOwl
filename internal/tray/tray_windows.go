package tray

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user     = syscall.NewLazyDLL("user32.dll")
	shell    = syscall.NewLazyDLL("shell32.dll")
	kernel   = syscall.NewLazyDLL("kernel32.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")
	advapi   = syscall.NewLazyDLL("advapi32.dll")
	notify   = shell.NewProc("Shell_NotifyIconW")
	getValue = advapi.NewProc("RegGetValueW")

	appendMenu      = user.NewProc("AppendMenuW")
	allowMessage    = user.NewProc("ChangeWindowMessageFilterEx")
	createIcon      = user.NewProc("CreateIconFromResourceEx")
	createMenu      = user.NewProc("CreatePopupMenu")
	createWindow    = user.NewProc("CreateWindowExW")
	defWindow       = user.NewProc("DefWindowProcW")
	destroyIcon     = user.NewProc("DestroyIcon")
	destroyMenu     = user.NewProc("DestroyMenu")
	destroyWindow   = user.NewProc("DestroyWindow")
	dispatchMessage = user.NewProc("DispatchMessageW")
	findWindow      = user.NewProc("FindWindowW")
	getDpi          = user.NewProc("GetDpiForWindow")
	getMessage      = user.NewProc("GetMessageW")
	metrics         = user.NewProc("GetSystemMetrics")
	metricsFor      = user.NewProc("GetSystemMetricsForDpi")
	postMessage     = user.NewProc("PostMessageW")
	postQuit        = user.NewProc("PostQuitMessage")
	registerClass   = user.NewProc("RegisterClassExW")
	registerMessage = user.NewProc("RegisterWindowMessageW")
	setAware        = user.NewProc("SetThreadDpiAwarenessContext")
	setDefault      = user.NewProc("SetMenuDefaultItem")
	setForeground   = user.NewProc("SetForegroundWindow")
	setTimer        = user.NewProc("SetTimer")
	trackMenu       = user.NewProc("TrackPopupMenuEx")
)

const (
	wmNull          = 0x0000
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmEndSession    = 0x0016
	wmSettingChange = 0x001a
	wmContextMenu   = 0x007b
	wmDisplayChange = 0x007e
	wmTimer         = 0x0113
	wmDpiChanged    = 0x02e0
	wmPressed       = 0x8001 // Ours, for what happens to the owl.
	wmChanged       = 0x8002 // Ours: there is something new to show.
	wmOver          = 0x8003 // Ours: AnyOwl ends.
	selected        = 0x0400 // NIN_SELECT
	selectedByKey   = 0x0401 // NIN_KEYSELECT

	id = 7717
)

// icon is NOTIFYICONDATAW.
type icon struct {
	size               uint32
	window             uintptr
	id, flags, message uint32
	icon               uintptr
	tip                [128]uint16
	state, stateMask   uint32
	info               [256]uint16
	version            uint32
	infoTitle          [64]uint16
	infoFlags          uint32
	guid               [16]byte
	balloon            uintptr
}

type owlWindow struct {
	window  uintptr
	taskbar uintptr // The message by which Windows says that there is a new taskbar.
	note    string  // The file with the number of the window.
	views   *latest
	press   func(string)
	there   bool // The owl is shown.
	drawn   uintptr
	was     string // How it was drawn.
	pressed time.Time
}

// words is a text as Windows takes it.
func words(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func (w *owlWindow) tell(what uintptr, more func(*icon)) bool {
	d := icon{window: w.window, id: id}
	d.size = uint32(unsafe.Sizeof(d))
	if more != nil {
		more(&d)
	}
	r, _, _ := notify.Call(what, uintptr(unsafe.Pointer(&d)))
	return r != 0
}

// light tells whether the taskbar is a light one.
func light(what string) bool {
	var v, n uint32 = 0, 4
	r, _, _ := getValue.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(words(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`))), uintptr(unsafe.Pointer(words(what))), 0x10, 0, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&n)))
	return r == 0 && v == 1
}

// dots is how wide the owl is on the screen with the taskbar.
func dots() int {
	const small = 49 // SM_CXSMICON
	if bar, _, _ := findWindow.Call(uintptr(unsafe.Pointer(words("Shell_TrayWnd"))), 0); bar != 0 && getDpi.Find() == nil && metricsFor.Find() == nil {
		if dpi, _, _ := getDpi.Call(bar); dpi != 0 {
			if n, _, _ := metricsFor.Call(small, dpi); n != 0 {
				return int(n)
			}
		}
	}
	n, _, _ := metrics.Call(small)
	return max(16, int(n))
}

// show brings what is seen up to what there is.
func (w *owlWindow) show() {
	v := w.views.get()
	if v.Look == "" {
		if w.there {
			w.tell(2, nil)
			w.there = false
		}
		return
	}
	bar, n := Dark, dots()
	if light("SystemUsesLightTheme") {
		bar = Light
	}
	fresh, old := uintptr(0), uintptr(0)
	if how := string(v.Look) + string(bar) + strconv.Itoa(n); how != w.was {
		b := PNG(v.Look, bar, n)
		if fresh, _, _ = createIcon.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 1, 0x30000, uintptr(n), uintptr(n), 0); fresh != 0 {
			old, w.drawn, w.was = w.drawn, fresh, how
		}
	}
	fill := func(d *icon) {
		d.flags, d.message, d.icon = 0x1|0x2|0x4|0x80, wmPressed, w.drawn
		tip, _ := syscall.UTF16FromString(v.Tip)
		copy(d.tip[:len(d.tip)-1], tip)
	}
	if !w.there || !w.tell(1, fill) {
		w.tell(2, nil) // Windows 10 says that there is a new taskbar also when another size of all things came, and has kept the owl.
		if w.there = w.tell(0, fill); w.there {
			w.tell(4, func(d *icon) { d.version = 4 })
		} else {
			// Just after a person has signed in there may be no taskbar yet.
			_, _, _ = setTimer.Call(w.window, 1, 2000, 0)
		}
	}
	if old != 0 {
		_, _, _ = destroyIcon.Call(old)
	}
}

// menu shows the menu, and gives what was chosen.
func (w *owlWindow) menu(x, y int16) {
	darken()
	items := w.views.get().Items
	n := 0
	var fill func([]Item) uintptr
	fill = func(items []Item) uintptr {
		m, _, _ := createMenu.Call()
		for _, i := range items {
			n++
			number, flags, text := uintptr(n), uintptr(0), words(strings.ReplaceAll(i.Text, "&", "&&"))
			switch {
			case i.Text == "":
				flags = 0x800
			case i.Sub != nil:
				number, flags = fill(i.Sub), 0x10
			} // Words that do nothing are not gray: on a dark menu nobody could read them.
			_, _, _ = appendMenu.Call(m, flags, number, uintptr(unsafe.Pointer(text)))
			if i.Main {
				_, _, _ = setDefault.Call(m, number, 0)
			}
		}
		return m
	}
	m := fill(items)
	_, _, _ = setForeground.Call(w.window) // Else it would not go away when the person presses elsewhere.
	chosen, _, _ := trackMenu.Call(m, 0x100|0x80|0x2|0x20, uintptr(int(x)), uintptr(int(y)), w.window, 0)
	_, _, _ = postMessage.Call(w.window, wmNull, 0, 0)
	_, _, _ = destroyMenu.Call(m)
	if all := flat(items); chosen > 0 && int(chosen) <= len(all) && all[chosen-1].ID != "" {
		go w.press(all[chosen-1].ID)
	}
}

// darken lets the menu be dark where the person has dark apps. Windows gives this to programs by number only, since a certain version.
func darken() {
	var v struct {
		size, major, minor, build, platform uint32
		pack                                [128]uint16
	}
	v.size = uint32(unsafe.Sizeof(v))
	if r, _, _ := syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion").Call(uintptr(unsafe.Pointer(&v))); r != 0 || v.build < 18362 || uxtheme.Load() != nil {
		return
	}
	byNumber := kernel.NewProc("GetProcAddress")
	mode, _, _ := byNumber.Call(uxtheme.Handle(), 135)
	flush, _, _ := byNumber.Call(uxtheme.Handle(), 136)
	if mode != 0 && flush != 0 {
		_, _, _ = syscall.SyscallN(mode, 1) // As the person has it.
		_, _, _ = syscall.SyscallN(flush)
	}
}

func (w *owlWindow) hear(window, message, a, b uintptr) uintptr {
	switch message {
	case wmPressed:
		switch b & 0xffff {
		case selected, selectedByKey:
			if time.Since(w.pressed) > time.Second { // A double press is one.
				w.pressed = time.Now()
				go w.press(Open)
			}
		case wmContextMenu:
			w.menu(int16(a), int16(a>>16))
		}
		return 0
	case w.taskbar: // Explorer has begun anew, and has forgotten all owls.
		w.there = false
		w.show()
		return 0
	case wmTimer:
		_, _, _ = user.NewProc("KillTimer").Call(window, 1)
		w.show()
		return 0
	case wmChanged, wmSettingChange, wmDisplayChange, wmDpiChanged:
		w.show()
	case wmClose: // Somebody asks the program to end, as "taskkill" does.
		go w.press(Quit)
		return 0
	case wmEndSession: // The person signs out, or an installer needs the files. When this returns, Windows ends the program.
		if a != 0 {
			w.press(Quit)
			time.Sleep(700 * time.Millisecond)
		}
		return 0
	case wmOver:
		w.tell(2, nil)
		_ = os.Remove(w.note)
		_, _, _ = destroyWindow.Call(window)
		return 0
	case wmDestroy:
		_, _, _ = postQuit.Call(0)
		return 0
	}
	r, _, _ := defWindow.Call(window, message, a, b)
	return r
}

// Run shows the owl until ctx is over, and takes it away before it returns.
func Run(ctx context.Context, dir string, views <-chan View, press func(string)) {
	// Windows, its messages and its menus belong to one thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if setAware.Find() == nil {
		_, _, _ = setAware.Call(^uintptr(3)) // Each screen as it is, so that nothing is blown up.
	}
	w := &owlWindow{note: filepath.Join(dir, "owl"), views: follow(ctx, views), press: press}
	// One that was ended by force could not take its owl along. Windows would show it until a pointer comes near, and so two of them.
	if b, err := os.ReadFile(w.note); err == nil {
		if old, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64); err == nil {
			(&owlWindow{window: uintptr(old)}).tell(2, nil)
		}
	}
	var module uintptr
	module, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	class := struct {
		size, style                uint32
		hear                       uintptr
		more, moreWindow           int32
		module, icon, cursor, back uintptr
		menu, name                 *uint16
		small                      uintptr
	}{hear: syscall.NewCallback(w.hear), module: module, name: words("AnyOwl")}
	class.size = uint32(unsafe.Sizeof(class))
	_, _, _ = registerClass.Call(uintptr(unsafe.Pointer(&class)))
	w.taskbar, _, _ = registerMessage.Call(uintptr(unsafe.Pointer(words("TaskbarCreated"))))
	// It is never seen. But only a window of its own hears that there is a new taskbar.
	w.window, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(class.name)), uintptr(unsafe.Pointer(class.name)), 0, 0, 0, 0, 0, 0, 0, module, 0)
	if w.window == 0 {
		return
	}
	for _, m := range []uintptr{w.taskbar, wmPressed} { // Also where AnyOwl was started by an administrator.
		_, _, _ = allowMessage.Call(w.window, m, 1, 0)
	}
	_ = os.WriteFile(w.note, []byte(strconv.FormatUint(uint64(w.window), 10)), 0o600)
	place.Store(true)
	go func() {
		for {
			select {
			case <-w.views.new:
				_, _, _ = postMessage.Call(w.window, wmChanged, 0, 0)
			case <-ctx.Done():
				_, _, _ = postMessage.Call(w.window, wmOver, 0, 0)
				return
			}
		}
	}()
	var m [12]uintptr // MSG, and more than that.
	for {
		if r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m[0])), 0, 0, 0); int32(r) <= 0 {
			return
		}
		_, _, _ = dispatchMessage.Call(uintptr(unsafe.Pointer(&m[0])))
	}
}

// Child is for a Mac.
func Child() error { return nil }
