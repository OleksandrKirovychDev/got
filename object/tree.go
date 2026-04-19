package object

import "sort"

type TreeEntry struct {
	Mode string
	Name string
	Hash string
}

type Tree struct {
	Entries []TreeEntry
}

func (t *Tree) Type() string {
	return "tree"
}

func (t *Tree) Serialize() []byte {
	var buf []byte
	sortedEntries := make([]TreeEntry, len(t.Entries))
	copy(sortedEntries, t.Entries)

	sort.Slice(sortedEntries, func(i, j int) bool {
		return sortedEntries[i].Name < sortedEntries[j].Name
	})

	for _, entry := range sortedEntries {
		buf = append(buf, []byte(entry.Mode+"\x00"+entry.Hash+"\x00"+entry.Name+"\n")...)
	}

	return buf
}
