package object

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

type Object interface {
	Type() string
	Serialize() []byte
}

func Envelope(obj Object) []byte {
	data := obj.Serialize()
	header := fmt.Sprintf("%s %d\x00", obj.Type(), len(data))
	return append([]byte(header), data...)
}

func Hash(obj Object) string {
	sum := sha256.Sum256(Envelope(obj))
	return hex.EncodeToString(sum[:])
}

func ParseEnvelope(data []byte) (objType string, content []byte, err error) {
	before, after, ok := bytes.Cut(data, []byte{0})

	if !ok {
		return "", nil, fmt.Errorf("invalid object: no header found")
	}

	header := string(before)
	content = after

	parts := strings.SplitN(header, " ", 2)

	if len(parts) != 2 {
		return "", nil, fmt.Errorf("invalid object header %s", header)
	}

	return parts[0], content, nil
}
