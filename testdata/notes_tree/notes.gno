package notes_tree

import (
	"strconv"

	"gno.land/p/nt/avl/v0"
)

var notes avl.Tree // id -> note

// AddNote keeps each note as its own tree node, so a call only touches
// a few nodes however many notes exist.
func AddNote(_ realm, text string) int {
	id := notes.Size() + 1
	notes.Set(strconv.Itoa(id), text)
	return id
}

func Render(_ string) string {
	out := ""
	notes.Iterate("", "", func(_ string, v any) bool {
		out += v.(string) + "\n\n"
		return false
	})
	return out
}
