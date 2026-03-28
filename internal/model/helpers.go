package model

// Mode represents the current mode of the application
type Mode int

var modeStrings = [...]string{
	"INSERT",
	"NORMAL",
	"DETAIL",
}

func (m Mode) String() string {
	// Safety check
	if int(m) >= 0 && int(m) < len(modeStrings) {
		return modeStrings[m]
	}

	// Not found, return unknown
	return "UNKNOWN"
}

// Package represents the current package we are at in the application
type Package int

var packageStrings = [...]string{
	"NIXPKGS",
	"HOMEMANAGER",
}

func (p Package) String() string {
	// Safety check
	if int(p) >= 0 && int(p) <= len(packageStrings) {
		return packageStrings[p]
	}

	// Not found, return unknown
	return "UNKNOWN"
}
