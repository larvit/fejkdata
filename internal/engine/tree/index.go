package tree

import (
	"github.com/larvit/fejkdata/internal/datafiles"
)

// Indexed is a category an index names and no call has reached yet, and the source holding it.
type Indexed struct {
	entry datafiles.IndexEntry
	src   datafiles.Source
	held  bool
}

func NewIndexed(entry datafiles.IndexEntry, src datafiles.Source) *Indexed {
	return &Indexed{entry: entry, src: src}
}

// NewHeld is a category of src that a load held back, though no index names it, and the parent
// table it names, "" for none.
func NewHeld(parent string, src datafiles.Source) *Indexed {
	return &Indexed{entry: datafiles.IndexEntry{Parent: parent}, src: src, held: true}
}

// Held reports whether a load held i back. Only a path naming a held category loads it, as a
// reference to it or a step into it from a linked table: its parent table loads without it, since
// it may read what the data doesn't hold yet.
func (i Indexed) Held() bool { return i.held }

func (i Indexed) Entry() datafiles.IndexEntry { return i.entry }

func (i Indexed) Src() datafiles.Source { return i.src }
