package model

import (
	"os"
	"path/filepath"
)

// AttachmentSource is a file to send.
type AttachmentSource struct {
	// Name is the file name. Its ending says what kind of file it is.
	Name string
	Data []byte
	// Width and Height are only for pictures. If they are 0, they are read from the data.
	Width, Height int
}

// ReadAttachment reads a file to send from the disk.
func ReadAttachment(path string) (AttachmentSource, error) {
	data, err := os.ReadFile(path)
	return AttachmentSource{Name: filepath.Base(path), Data: data}, err
}
