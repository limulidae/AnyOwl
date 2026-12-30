// looks makes the parts of the program that only the system shows: the icon and the details of the .exe on Windows, and the icon of the
// application on a Mac. It runs from build.sh.
//
//	go run ./pack/looks windows <version> <folder>   writes looks_windows_amd64.syso and looks_windows_arm64.syso, which go build takes in
//	go run ./pack/looks mac <file.icns>
//	go run ./pack/looks ico <file.ico> <size>...
//	go run ./pack/looks app <AnyOwl.app>             on a Mac: the application that opens the page
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"unicode/utf16"

	"github.com/limulidae/AnyOwl/internal/boot"
	"github.com/limulidae/AnyOwl/internal/keep"
)

func main() {
	var err error
	switch {
	case len(os.Args) == 4 && os.Args[1] == "windows":
		err = windows(os.Args[2], os.Args[3])
	case len(os.Args) == 3 && os.Args[1] == "mac":
		err = mac(os.Args[2])
	case len(os.Args) > 3 && os.Args[1] == "ico":
		err = ico(os.Args[2], os.Args[3:])
	case len(os.Args) == 3 && os.Args[1] == "app":
		err = boot.MakeApp(os.Args[2], "")
	default:
		err = fmt.Errorf("use: looks windows <version> <folder> | looks mac <file.icns> | looks ico <file.ico> <size>... | looks app <AnyOwl.app>")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "looks:", err)
		os.Exit(1)
	}
}

func icon(size int) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join("pack", "icons", strconv.Itoa(size)+".png"))
	if err != nil {
		return nil, err
	}
	if c, err := png.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width != size {
		return nil, fmt.Errorf("the icon of %d is not one: %v", size, err)
	}
	return b, nil
}

// mac writes an .icns: a list of pictures, each with four letters for its size.
func mac(to string) error {
	var all bytes.Buffer
	for _, p := range []struct {
		kind string
		size int
	}{{"ic11", 32}, {"ic12", 64}, {"ic07", 128}, {"ic08", 256}, {"ic13", 256}, {"ic09", 512}, {"ic14", 512}, {"ic10", 1024}} {
		b, err := icon(p.size)
		if err != nil {
			return err
		}
		all.WriteString(p.kind)
		_ = binary.Write(&all, binary.BigEndian, uint32(len(b)+8))
		all.Write(b)
	}
	head := binary.BigEndian.AppendUint32([]byte("icns"), uint32(all.Len()+8))
	return os.WriteFile(to, append(head, all.Bytes()...), 0o644)
}

// ico writes the icon as a file of its own, for the installer.
func ico(to string, sizes []string) error {
	head := binary.LittleEndian.AppendUint16([]byte{0, 0, 1, 0}, uint16(len(sizes)))
	var all []byte
	for _, given := range sizes {
		size, _ := strconv.Atoi(given)
		b, err := icon(size)
		if err != nil {
			return err
		}
		head = append(head, byte(size), byte(size), 0, 0, 1, 0, 32, 0) // 256 is written as 0.
		head = binary.LittleEndian.AppendUint32(head, uint32(len(b)))
		head = binary.LittleEndian.AppendUint32(head, uint32(6+16*len(sizes)+len(all)))
		all = append(all, b...)
	}
	return os.WriteFile(to, append(head, all...), 0o644)
}

// These are the kinds of resource that are used, as Windows numbers them.
const (
	kindIcon     = 3
	kindGroup    = 14
	kindVersion  = 16
	kindManifest = 24
	english      = 0x0409
)

type resource struct {
	kind, id uint32
	data     []byte
}

const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
<trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo>
<compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1"><application><supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/></application></compatibility>
<application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings><dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness></windowsSettings></application>
<dependency><dependentAssembly><assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/></dependentAssembly></dependency>
</assembly>`

func windows(version, to string) error {
	var all []resource
	group := []byte{0, 0, 1, 0}
	sizes := []int{16, 24, 32, 48, 64, 256}
	group = binary.LittleEndian.AppendUint16(group, uint16(len(sizes)))
	for i, size := range sizes {
		b, err := icon(size)
		if err != nil {
			return err
		}
		group = append(group, byte(size), byte(size), 0, 0, 1, 0, 32, 0) // 256 is written as 0, which is what is left of it in a byte.
		group = binary.LittleEndian.AppendUint32(group, uint32(len(b)))
		group = binary.LittleEndian.AppendUint16(group, uint16(i+1))
		all = append(all, resource{kindIcon, uint32(i + 1), b})
	}
	all = append(all, resource{kindGroup, 1, group}, resource{kindVersion, 1, details(version)}, resource{kindManifest, 1, []byte(manifest)})
	for arch, machine := range map[string][2]uint16{"amd64": {0x8664, 3}, "arm64": {0xaa64, 2}} {
		if err := os.WriteFile(filepath.Join(to, "looks_windows_"+arch+".syso"), object(all, machine[0], machine[1]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// object is a file for the linker with one section: the resources in a tree of kind, number and language. Where the data is, the linker
// has to write in, since only it knows where the section goes: machine and fix are how that is said for a processor.
func object(all []resource, machine, fix uint16) []byte {
	le := binary.LittleEndian
	var kinds []uint32
	of := map[uint32][]resource{}
	for _, r := range all {
		if of[r.kind] == nil {
			kinds = append(kinds, r.kind)
		}
		of[r.kind] = append(of[r.kind], r)
	}
	const table, entry, leaf = 16, 8, 16
	second := table + entry*len(kinds)
	third := second + table*len(kinds) + entry*len(all)
	leaves := third + (table+entry)*len(all)
	data := leaves + leaf*len(all)
	head := func(b []byte, n int) []byte { return le.AppendUint16(append(b, make([]byte, 14)...), uint16(n)) }
	var one, two, three, four, five []byte
	var fixes []uint32
	one = head(one, len(kinds))
	at := 0
	for i, k := range kinds {
		one = le.AppendUint32(one, k)
		one = le.AppendUint32(one, uint32(second+table*i+entry*at)|1<<31)
		two = head(two, len(of[k]))
		for _, r := range of[k] {
			two = le.AppendUint32(two, r.id)
			two = le.AppendUint32(two, uint32(third+(table+entry)*at)|1<<31)
			three = head(three, 1)
			three = le.AppendUint32(three, english)
			three = le.AppendUint32(three, uint32(leaves+leaf*at))
			fixes = append(fixes, uint32(leaves+leaf*at))
			four = le.AppendUint32(four, uint32(data+len(five)))
			four = le.AppendUint32(four, uint32(len(r.data)))
			four = append(four, make([]byte, 8)...)
			five = append(five, r.data...)
			five = append(five, make([]byte, (8-len(r.data)%8)%8)...)
			at++
		}
	}
	body := bytes.Join([][]byte{one, two, three, four, five}, nil)
	const header, section = 20, 40
	b := le.AppendUint16(nil, machine)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint32(b, 0)
	b = le.AppendUint32(b, uint32(header+section+len(body)+10*len(fixes)))
	b = le.AppendUint32(b, 1) // One name: that of the section.
	b = le.AppendUint32(b, 0)
	b = append(b, ".rsrc\x00\x00\x00"...)
	b = append(b, make([]byte, 8)...)
	b = le.AppendUint32(b, uint32(len(body)))
	b = le.AppendUint32(b, header+section)
	b = le.AppendUint32(b, uint32(header+section+len(body)))
	b = le.AppendUint32(b, 0)
	b = le.AppendUint16(b, uint16(len(fixes)))
	b = le.AppendUint16(b, 0)
	b = le.AppendUint32(b, 0x40000040) // Data that is read.
	b = append(b, body...)
	for _, f := range fixes {
		b = le.AppendUint32(b, f)
		b = le.AppendUint32(b, 0)
		b = le.AppendUint16(b, fix)
	}
	b = append(b, ".rsrc\x00\x00\x00"...)
	b = le.AppendUint32(b, 0)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint16(b, 0)
	b = append(b, 3, 0)
	return le.AppendUint32(b, 4) // And no longer names.
}

// details is what the properties of the file show.
func details(version string) []byte {
	le := binary.LittleEndian
	var n [4]uint16
	for i, s := range regexp.MustCompile(`\d+`).FindAllString(regexp.MustCompile(`^[\d.]*`).FindString(version), 4) {
		v, _ := strconv.Atoi(s)
		n[i] = uint16(v)
	}
	fixed := le.AppendUint32(nil, 0xfeef04bd)
	for _, v := range []uint32{0x10000, uint32(n[0])<<16 | uint32(n[1]), uint32(n[2])<<16 | uint32(n[3]), uint32(n[0])<<16 | uint32(n[1]), uint32(n[2])<<16 | uint32(n[3]), 0x3f, 0, 0x40004, 1, 0, 0, 0} {
		fixed = le.AppendUint32(fixed, v)
	}
	var words [][]byte
	for _, w := range [][2]string{{"FileDescription", keep.Title}, {"FileVersion", version}, {"LegalCopyright", "Apache License 2.0"}, {"ProductName", keep.Title}, {"ProductVersion", version}} {
		words = append(words, block(w[0], true, wide(w[1])))
	}
	return block("VS_VERSION_INFO", false, fixed,
		block("StringFileInfo", true, nil, block("040904b0", true, nil, words...)),
		block("VarFileInfo", true, nil, block("Translation", false, []byte{0x09, 0x04, 0xb0, 0x04})))
}

func wide(s string) []byte {
	var b []byte
	for _, u := range append(utf16.Encode([]rune(s)), 0) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return b
}

// block is how these details are written: a length, a name, a value and more blocks, each begun at a multiple of four.
func block(name string, text bool, value []byte, more ...[]byte) []byte {
	fill := func(b []byte) []byte { return append(b, make([]byte, (4-len(b)%4)%4)...) }
	b := make([]byte, 6)
	size := len(value)
	if text {
		size /= 2
		b[4] = 1
	}
	binary.LittleEndian.PutUint16(b[2:], uint16(size))
	b = fill(append(b, wide(name)...))
	b = append(b, value...)
	for _, m := range more {
		b = append(fill(b), m...)
	}
	binary.LittleEndian.PutUint16(b, uint16(len(b)))
	return b
}
