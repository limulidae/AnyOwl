package tray

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// A Mac gives its menu bar only to a program whose first thread waits for what happens on the screen. So a second AnyOwl does that: it is
// told what to show, line by line, says what was pressed, and ends when the first one does, which closes the line.

type shown struct {
	View
	Pictures [][]byte `json:"pictures"` // The same owl for a plain screen and for finer ones.
}

const high = 18 // How high the owl is in the menu bar.

// Run shows the owl until ctx is over.
func Run(ctx context.Context, dir string, views <-chan View, press func(string)) {
	place.Store(true)
	defer os.RemoveAll(filepath.Join(dir, "AnyOwl.app")) // See bundle.
	l := follow(ctx, views)
	wait := 2 * time.Second
	for ctx.Err() == nil {
		began := time.Now()
		if l.get().Look != "" {
			one(ctx, dir, l, press)
		}
		if time.Since(began) > time.Minute {
			wait = 2 * time.Second
		}
		select {
		case <-time.After(wait):
			if l.get().Look != "" { // It ended by itself, as it does where there is no desktop. It is tried again, less and less often.
				wait = min(2*wait, 10*time.Minute)
			}
		case <-ctx.Done():
		}
	}
}

// bundle makes the second AnyOwl a program that the system calls by its name and knows by its picture. Nothing is copied: it is the same file
// in one more place.
func bundle(dir, self string) string {
	at := filepath.Join(dir, "AnyOwl.app", "Contents")
	program := filepath.Join(at, "MacOS", "AnyOwl")
	if os.MkdirAll(filepath.Dir(program), 0o700) != nil {
		return self
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleDisplayName</key><string>AnyOwl</string>
<key>CFBundleExecutable</key><string>AnyOwl</string>
<key>CFBundleIconFile</key><string>owl</string>
<key>CFBundleIdentifier</key><string>dev.anyowl.bar</string>
<key>CFBundleName</key><string>AnyOwl</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>LSUIElement</key><true/>
</dict></plist>
`
	_ = os.Remove(program)
	_ = os.MkdirAll(filepath.Join(at, "Resources"), 0o700)
	_ = os.WriteFile(filepath.Join(at, "Resources", "owl.icns"), Icon, 0o600)
	if os.WriteFile(filepath.Join(at, "Info.plist"), []byte(plist), 0o600) != nil || os.Link(self, program) != nil {
		return self
	}
	return program
}

func one(ctx context.Context, dir string, l *latest, press func(string)) {
	self, err := os.Executable()
	if err == nil {
		self, err = filepath.EvalSymlinks(self)
	}
	if err != nil {
		return
	}
	c := exec.Command(bundle(dir, self), "owl")
	to, err := c.StdinPipe()
	if err != nil {
		return
	}
	from, err := c.StdoutPipe()
	if err != nil || c.Start() != nil {
		return
	}
	over := make(chan struct{})
	go func() {
		defer close(over)
		lines := bufio.NewScanner(from)
		for lines.Scan() {
			go press(lines.Text())
		}
		_ = c.Wait()
	}()
	defer func() {
		_ = to.Close()
		select {
		case <-over:
		case <-time.After(2 * time.Second): // It has a menu open.
			_ = c.Process.Kill()
			<-over
		}
	}()
	say := json.NewEncoder(to)
	for {
		v := l.get()
		if v.Look == "" {
			return
		}
		if say.Encode(shown{v, [][]byte{PNG(v.Look, Plain, high), PNG(v.Look, Plain, 2*high), PNG(v.Look, Plain, 3*high)}}) != nil {
			return
		}
		select {
		case <-l.new:
		case <-over:
			return
		case <-ctx.Done():
			return
		}
	}
}

// What follows runs in the second AnyOwl. It calls the system's own AppKit the way Go calls the rest of the system on a Mac, without a
// compiler for C. Nothing of the system ever calls back into Go: what is pressed goes into a list, and the list is looked at after each event.

//go:cgo_import_dynamic libobjc_msgSend objc_msgSend "/usr/lib/libobjc.A.dylib"
//go:cgo_import_dynamic libobjc_getClass objc_getClass "/usr/lib/libobjc.A.dylib"
//go:cgo_import_dynamic libobjc_registerName sel_registerName "/usr/lib/libobjc.A.dylib"
//go:cgo_import_dynamic libc_dlopen dlopen "/usr/lib/libSystem.B.dylib"

var msgSend, getClass, registerName, dlopen uintptr

//go:linkname syscall6 syscall.syscall6
func syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno)

func init() {
	if len(os.Args) == 2 && os.Args[1] == "owl" {
		runtime.LockOSThread() // This is the first thread, and main stays on it.
	}
}

type id uintptr

// heap has Go keep what the system is given an address of where it cannot move.
var heap any

func letters(s string) *byte {
	p := &append([]byte(s), 0)[0]
	heap = p
	return p
}

func class(name string) id {
	p := letters(name)
	r, _, _ := syscall6(getClass, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0)
	runtime.KeepAlive(p)
	return id(r)
}

var selectors = map[string]uintptr{}

func selector(name string) uintptr {
	if s := selectors[name]; s != 0 {
		return s
	}
	p := letters(name)
	r, _, _ := syscall6(registerName, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0)
	runtime.KeepAlive(p)
	selectors[name] = r
	return r
}

// send is [to what:a b c d]. Whole numbers and objects go this way.
func (to id) send(what string, a ...uintptr) id {
	var all [4]uintptr
	copy(all[:], a)
	r, _, _ := syscall6(msgSend, uintptr(to), selector(what), all[0], all[1], all[2], all[3])
	return id(r)
}

// invoke is the same for what holds broken numbers, which would have to lie elsewhere in the processor. Each argument is given as its bytes.
func (to id) invoke(what string, args ...[]byte) id {
	s := to.send("methodSignatureForSelector:", selector(what))
	i := class("NSInvocation").send("invocationWithMethodSignature:", uintptr(s))
	i.send("setSelector:", selector(what))
	i.send("setTarget:", uintptr(to))
	heap = args
	for n, a := range args {
		i.send("setArgument:atIndex:", uintptr(unsafe.Pointer(&a[0])), uintptr(n+2))
	}
	i.send("invoke")
	runtime.KeepAlive(args)
	if s.send("methodReturnLength") != 8 {
		return 0
	}
	out := new(id)
	heap = out
	i.send("getReturnValue:", uintptr(unsafe.Pointer(out)))
	return *out
}

func numbers(f ...float64) []byte {
	b := make([]byte, 0, 8*len(f))
	for _, x := range f {
		u := math.Float64bits(x)
		for i := range 8 {
			b = append(b, byte(u>>(8*i)))
		}
	}
	return b
}

func whole(n int) []byte {
	b := make([]byte, 8)
	for i := range b {
		b[i] = byte(uint64(n) >> (8 * i))
	}
	return b
}

func text(s string) uintptr {
	p := letters(s)
	r := class("NSString").send("stringWithUTF8String:", uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
	return uintptr(r)
}

// Child is the second AnyOwl. It returns only when it cannot begin.
func Child() error {
	for _, f := range []string{"Foundation", "AppKit"} {
		p := letters("/System/Library/Frameworks/" + f + ".framework/" + f)
		r, _, _ := syscall6(dlopen, uintptr(unsafe.Pointer(p)), 1, 0, 0, 0, 0)
		runtime.KeepAlive(p)
		if r == 0 {
			return errors.New("there is no " + f)
		}
	}
	class("NSAutoreleasePool").send("new")
	app := class("NSApplication").send("sharedApplication")
	if app == 0 {
		return errors.New("there is no desktop")
	}
	app.send("setActivationPolicy:", 1) // It has no place in the Dock.
	app.send("finishLaunching")

	// The first thing that comes tells what to show. An event of our own wakes the first thread for each.
	views := make(chan shown, 16)
	wake := class("NSEvent").invoke("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:",
		whole(15), numbers(0, 0), whole(0), numbers(0), whole(0), whole(0), whole(0), whole(0), whole(0)).send("retain")
	post := selector("postEvent:atStart:")
	go func() {
		runtime.LockOSThread()
		from := json.NewDecoder(bufio.NewReader(os.Stdin))
		for {
			var v shown
			if err := from.Decode(&v); err != nil {
				if err != io.EOF {
					fmt.Fprintln(os.Stderr, err)
				}
				os.Exit(0) // The first AnyOwl has ended. The system takes the owl away with this one.
			}
			views <- v
			_, _, _ = syscall6(msgSend, uintptr(app), post, uintptr(wake), 0, 0, 0)
		}
	}()

	item := class("NSStatusBar").send("systemStatusBar").invoke("statusItemWithLength:", numbers(-1)).send("retain")
	item.send("setAutosaveName:", text("AnyOwl")) // Where the person drags it, it stays.
	pressed := class("NSMutableArray").send("new")
	button := item.send("button")
	button.send("setTarget:", uintptr(pressed))
	button.send("setAction:", selector("addObject:"))
	button.send("sendActionOn:", 1<<2|1<<4) // When the button of the mouse comes up again: the left one, the right one.
	mode := class("NSString").send("stringWithUTF8String:", uintptr(unsafe.Pointer(letters("kCFRunLoopDefaultMode")))).send("retain")
	forever := class("NSDate").send("distantFuture").send("retain")

	var now shown
	menu, was := id(0), ""
	press := func(what string) { fmt.Println(what) }
	for {
		pool := class("NSAutoreleasePool").send("new")
		event := app.send("nextEventMatchingMask:untilDate:inMode:dequeue:", ^uintptr(0), uintptr(forever), uintptr(mode), 1)
		if event != 0 {
			app.send("sendEvent:", uintptr(event))
		}
		for more := true; more; {
			select {
			case now = <-views:
				if how := string(now.Look); how != was {
					button.send("setImage:", uintptr(template(now.Pictures)))
					was = how
				}
				button.send("setToolTip:", text(now.Tip))
				button.send("setAccessibilityLabel:", text(now.Tip))
				if menu != 0 {
					menu.send("release")
				}
				n := 0
				menu = list(now.Items, pressed, &n)
			default:
				more = false
			}
		}
		for pressed.send("count") != 0 {
			from := pressed.send("objectAtIndex:", 0)
			pressed.send("removeObjectAtIndex:", 0)
			if from != button {
				if n, all := int(from.send("tag")), flat(now.Items); n > 0 && n <= len(all) {
					press(all[n-1].ID)
				}
				continue
			}
			last := app.send("currentEvent")
			if kind := last.send("type"); menu != 0 && (kind == 3 || kind == 4 || last.send("modifierFlags")&(1<<18) != 0) { // Or with Control.
				item.send("setMenu:", uintptr(menu))
				button.send("performClick:", 0) // It comes back when the menu is shut.
				item.send("setMenu:", 0)
			} else {
				press(Open)
			}
		}
		pool.send("drain")
	}
}

// template is a picture that the system colors by itself, as the menu bar needs it.
func template(files [][]byte) id {
	all := class("NSImage").send("alloc").invoke("initWithSize:", numbers(high, high))
	for _, f := range files {
		data := class("NSData").send("dataWithBytes:length:", uintptr(unsafe.Pointer(&f[0])), uintptr(len(f)))
		one := class("NSBitmapImageRep").send("imageRepWithData:", uintptr(data))
		one.invoke("setSize:", numbers(high, high))
		all.send("addRepresentation:", uintptr(one))
	}
	all.send("setTemplate:", 1)
	return all.send("autorelease")
}

// readable is a line that cannot be chosen and is there to be read. By itself the system makes it almost invisible.
func readable(s string) id {
	look := class("NSMutableDictionary").send("dictionary")
	look.send("setObject:forKey:", uintptr(class("NSColor").send("secondaryLabelColor")), text("NSColor"))
	look.send("setObject:forKey:", uintptr(class("NSFont").invoke("menuFontOfSize:", numbers(0))), text("NSFont"))
	return class("NSAttributedString").send("alloc").send("initWithString:attributes:", text(s), uintptr(look)).send("autorelease")
}

// list makes a menu. Each item has the number that flat gives it.
func list(items []Item, target id, n *int) id {
	menu := class("NSMenu").send("new")
	menu.send("setAutoenablesItems:", 0)
	for _, i := range items {
		*n++
		if i.Text == "" {
			menu.send("addItem:", uintptr(class("NSMenuItem").send("separatorItem")))
			continue
		}
		action := uintptr(0)
		if i.ID != "" {
			action = selector("addObject:")
		}
		one := menu.send("addItemWithTitle:action:keyEquivalent:", text(i.Text), action, text(""))
		one.send("setTarget:", uintptr(target))
		one.send("setTag:", uintptr(*n))
		if i.Sub != nil {
			sub := list(i.Sub, target, n)
			one.send("setSubmenu:", uintptr(sub))
			sub.send("release")
		} else if i.ID == "" {
			one.send("setEnabled:", 0)
			one.send("setAttributedTitle:", uintptr(readable(i.Text)))
		}
	}
	return menu
}
