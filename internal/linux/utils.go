package linux

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"xray-builder/internal/models"
	"xray-builder/internal/servercfg"
)

func NewEmptyConfig(templateConfigPath string) (*servercfg.ServerConfig, error) {
	configDir := resolveConfigPath()
	config := servercfg.ServerConfig{}
	err := ReadJson(configDir+"/"+templateConfigPath, &config)
	if err != nil {
		return nil, fmt.Errorf("ReadJson: %w", err)
	}

	return &config, nil
}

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

func FromStdOut(value string) (*models.KeyPair, error) {
	values := strings.Split(strings.TrimSuffix(value, "\n"), "\n")
	if len(values) < 2 { //nolint:mnd
		return nil, &KeyPairServiceError{Type: InvalidResponse}
	}
	private, public := values[0], values[1]
	if private == "" || public == "" {
		return nil, &KeyPairServiceError{Type: InvalidResponse}
	}
	private = removePrefix(private)
	public = removePrefix(public)

	return models.NewKeyPair(public, private), nil
}

func removePrefix(target string) string {
	// PrivateKey: abcd
	parts := strings.Split(target, ":")

	return strings.TrimSpace(parts[1])
}

func resolveConfigPath() string {
	executablePath, _ := os.Executable()
	// Uses ./configs in the root when ran using `go run .`
	if strings.HasPrefix(executablePath, "/tmp/go-build") {
		return "./configs"
	}

	// A cached go run executable can run directly from the Go build cache.
	cacheDir := os.Getenv("GOCACHE")
	if cacheDir == "" {
		userCacheDir, err := os.UserCacheDir()
		if err == nil {
			cacheDir = filepath.Join(userCacheDir, "go-build")
		}
	}

	// Uses ./configs when running from a cached go run executable
	cachePrefix := filepath.Clean(cacheDir) + string(os.PathSeparator)
	if filepath.IsAbs(cacheDir) && strings.HasPrefix(executablePath, cachePrefix) {
		return "./configs"
	}

	return "/usr/local/etc/xray-builder"
}
