package rombrowser

import "golang.org/x/sys/windows"

// systemDrives is the roots of the drives with a letter, such as C:\. It asks
// Windows which there are and not each drive, since a network drive that is
// away can take many seconds to answer.
func systemDrives() []string {
	letters, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	var roots []string
	for i := range 26 { // bit 0 is A:
		if letters&(1<<i) != 0 {
			roots = append(roots, string(rune('A'+i))+`:\`)
		}
	}
	return roots
}
