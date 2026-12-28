package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// versionPattern is a release's name: v1, v1.2 or v1.2.3.
var versionPattern = regexp.MustCompile(`^v\d+(\.\d+){0,2}$`)

// fileVersion is version as Windows numbers a file: four parts of 16 bits, so
// 1.2.0.0 for v1.2.
func fileVersion(version string) (string, error) {
	if !versionPattern.MatchString(version) {
		return "", fmt.Errorf("want a version such as v1, v1.2 or v1.2.3, not %q", version)
	}
	parts := strings.Split(version[1:], ".")
	for _, p := range parts {
		if _, err := strconv.ParseUint(p, 10, 16); err != nil {
			return "", fmt.Errorf("version %s: %s is more than 65535", version, p)
		}
	}
	for len(parts) < 4 {
		parts = append(parts, "0")
	}
	return strings.Join(parts, "."), nil
}

// iconFile is the name of the icon's PNG at size.
func iconFile(size int) string { return fmt.Sprintf("icon%d.png", size) }

// resources is go-winres's description of what to put in the .exe: the icon at
// each of sizes, and the version that its Properties show. "0409" is US English,
// and "0000" any language.
func resources(version string, sizes []int) ([]byte, error) {
	number, err := fileVersion(version)
	if err != nil {
		return nil, err
	}
	var icons []string
	for _, size := range sizes {
		icons = append(icons, iconFile(size))
	}
	type object = map[string]any
	return json.MarshalIndent(object{
		"RT_GROUP_ICON": object{"APP": object{"0000": icons}},
		"RT_VERSION": object{"#1": object{"0000": object{
			"fixed": object{"file_version": number, "product_version": number},
			"info": object{"0409": object{
				"FileDescription":  "kablaam, an NES emulator",
				"FileVersion":      version,
				"OriginalFilename": "kablaam.exe",
				"ProductName":      "kablaam",
				"ProductVersion":   version,
			}},
		}}},
	}, "", "\t")
}
