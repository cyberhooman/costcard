package guestbook

import (
	"strconv"

	"gno.land/p/nt/avl/v0"
)

// Each message is its own tree node, so signing should not reload the whole book.
var entries avl.Tree // number -> message

// Sign adds one message to the guestbook and returns its number.
func Sign(_ realm, msg string) int {
	id := entries.Size() + 1
	entries.Set(strconv.Itoa(id), msg)
	return id
}

func Render(_ string) string {
	out := "# Guestbook\n\n"
	entries.Iterate("", "", func(_ string, v any) bool {
		out += v.(string) + "\n\n"
		return false
	})
	return out
}
