package guestbook

import "strings"

var entries []string

// Sign adds one message to the guestbook and returns its number.
func Sign(_ realm, msg string) int {
	entries = append(entries, msg)
	return len(entries)
}

func Render(_ string) string {
	return "# Guestbook\n\n" + strings.Join(entries, "\n\n")
}
