package notes_slice

import "strings"

var notes []string

// AddNote keeps every note in one slice. Each call loads and stores the
// whole slice again, so it gets dearer as notes pile up.
func AddNote(_ realm, text string) int {
	notes = append(notes, text)
	return len(notes)
}

func Render(_ string) string {
	return strings.Join(notes, "\n\n")
}
