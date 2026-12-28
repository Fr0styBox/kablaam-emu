package main

import (
	"bytes"
	"errors"
)

// developersPart starts the part of README.md that isn't for players, which runs to
// its end.
const developersPart = "\n## Building it\n"

// licencesNote ends the players' README.
const licencesNote = `
## Licences

The licences of kablaam, its art and fonts, and the libraries in it are in the
licenses folder.
`

// playersReadme is the part of the repo's README that ships with the .exe. It opens
// in Notepad, away from the repo, so a link in it is an error.
func playersReadme(readme []byte) ([]byte, error) {
	players, _, ok := bytes.Cut(readme, []byte(developersPart))
	if !ok {
		return nil, errors.New("README.md has no Building it heading, to end the players' part")
	}
	if bytes.Contains(players, []byte("](")) {
		return nil, errors.New("README.md has a link before Building it, which would lead nowhere from the zip")
	}
	return append(bytes.Clone(players), licencesNote...), nil
}
