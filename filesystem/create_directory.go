package filesystem

import (
	"os"
	"path/filepath"
)

const (
	fileMode = 0755
)

// CreateDirectory creates the directory (if it does not exist yet) with a placeholder index.html
func CreateDirectory(dirname string) error {
	err := os.Mkdir(dirname, fileMode)
	if err != nil && !os.IsExist(err) {
		return err
	}

	return os.WriteFile(filepath.Join(dirname, "index.html"), []byte("Hello, Gophers!"), 0660)
}
