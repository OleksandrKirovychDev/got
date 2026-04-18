package object

import (
	"bytes"
	"fmt"
)

type Commit struct {
	TreeHash   string
	ParentHash string
	Author     string
	Message    string
	Timestamp  int64
}

func (c *Commit) Type() string {
	return "commit"
}

func (c *Commit) Serialize() []byte {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "tree %s\n", c.TreeHash)

	if c.ParentHash != "" {
		fmt.Fprintf(&buf, "parent %s\n", c.ParentHash)
	}

	fmt.Fprintf(&buf, "author %s\n", c.Author)
	fmt.Fprintf(&buf, "timestamp %d\n", c.Timestamp)
	fmt.Fprintf(&buf, "\n%s", c.Message)

	return buf.Bytes()
}
