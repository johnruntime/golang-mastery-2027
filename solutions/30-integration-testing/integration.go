package integration

import "os"

// SaveLoad writes text to path and reads it back.
func SaveLoad(path, text string) (string, error) {
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	return string(data), err
}
