package internal

import (
	"encoding/json"
	"fmt"
	"os"
)

const FileModeRead os.FileMode = 0o644

func ReadJson[T any](path string, obj *T) error {
	file, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("os.ReadFile: %w", err)
	}
	err = json.Unmarshal(file, obj)
	if err != nil {
		return fmt.Errorf("json.Unmarshal: %w", err)
	}

	return nil
}

func WriteToFile[T any](path string, obj *T) error {
	result, err := json.MarshalIndent(obj, "", "    ")
	if err != nil {
		return fmt.Errorf("json.MarshalIndent: %w", err)
	}
	result = append(result, '\n')

	err = os.WriteFile(path, result, FileModeRead)
	if err != nil {
		return fmt.Errorf("os.WriteFile: %w", err)
	}

	return nil
}
