package configfile

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Path returns the location of a Devbox configuration file.
func Path(name string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "devbox", name), nil
}

// Read reads a named Devbox configuration file. When the file does not exist,
// found is false and err is nil.
func Read(name string) (data []byte, found bool, err error) {
	path, err := Path(name)
	if err != nil {
		return nil, false, err
	}
	data, err = os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

// Write encodes value as JSON into a named Devbox configuration file.
func Write(name string, value any) error {
	path, err := Path(name)
	if err != nil {
		return err
	}
	return WriteJSON(path, value)
}

// WriteJSON writes a complete value before replacing the destination file.
func WriteJSON(path string, value any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(value)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
