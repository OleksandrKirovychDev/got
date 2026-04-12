package object

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Object interface {
	Type() string
	Serialize() []byte
}

func Hash(obj Object) string {
	data := obj.Serialize()
	header := fmt.Sprintf("%s %d\x00", obj.Type(), len(data))
	raw := append([]byte(header), data...)
	sum := sha256.Sum256(raw)

	return hex.EncodeToString(sum[:])
}