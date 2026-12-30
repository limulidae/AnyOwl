package boot

// How AnyOwl came to this computer. A newer one comes the same way.
const (
	ByAPT   = "apt"   // The system's own updates bring it, by APT or by another program (Manager).
	ByBrew  = "brew"  // Homebrew installs it.
	ByFile  = "file"  // One file in a folder of the person's own: the newer one takes its place.
	ByMSI   = "msi"   // Windows installs a file. WinGet and the one line for PowerShell use the same one, and Windows cannot tell them apart.
	ByStore = "store" // Windows brings it by itself.
)
