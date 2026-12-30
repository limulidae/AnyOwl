package update

import (
	"regexp"
	"slices"
)

// Why a newer version was not installed. The page has plain words for each, and one thing to do.
const (
	Admin   = "admin"   // Windows asked for an administrator, and nobody agreed.
	Busy    = "busy"    // Windows installs something else.
	Cut     = "cut"     // The download ended before its end.
	Failed  = "failed"  // None of the others.
	Full    = "full"    // No room on the disk.
	Held    = "held"    // Another program uses a file of AnyOwl.
	Odd     = "odd"     // What came is not what was published.
	Offline = "offline" // It could not be downloaded.
	Policy  = "policy"  // Whoever looks after this computer does not allow it.
	Same    = "same"    // Homebrew does not have it yet.
	Start   = "start"   // The newer version does not start here.
)

var (
	noRoom = regexp.MustCompile(`(?i)Error 1601\.|out of disk space|disk full|no space left|System error:? 112\b`)
	inUse  = regexp.MustCompile(`Error (1303|1304|1306|1310|1321)\.|being used by another process`)
	noNet  = regexp.MustCompile(`(?i)could not resolve host|failed to connect|curl: \((6|7|28|35|52|56)\)|network is unreachable|connection timed out`)
)

// WhyNot finds the reason in what the installer of Windows or Homebrew left: its number, what it wrote down, and who uses the files.
func WhyNot(number int, wrote string, users []string) string {
	switch {
	case slices.Contains([]int{1223, 1602, 1925}, number):
		return Admin
	case slices.Contains([]int{1260, 1625, 1643}, number):
		return Policy
	case number == 1618:
		return Busy
	case number == 112 || noRoom.MatchString(wrote):
		return Full
	case len(users) > 0 || inUse.MatchString(wrote):
		return Held
	case noNet.MatchString(wrote):
		return Offline
	}
	return Failed
}
