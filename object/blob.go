package object

type Blob struct {
	Data []byte
}

func (b *Blob) Type() string {
	return "blob"
}

func (b *Blob) Serialize() []byte {
	return b.Data
}
