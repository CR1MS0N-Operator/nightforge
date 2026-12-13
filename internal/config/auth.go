package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	minAuthTokenLength = 32
	maxAuthTokenLength = 256
)

// AuthTokenPath is the owner-only file harnessd uses for its dashboard
// credential. It lives beside the rest of the TETHER configuration.
func AuthTokenPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("cannot locate home directory: %w", err)
	}
	return filepath.Join(home, ".config", "tether", "dashboard-token"), nil
}

// LoadOrCreateAuthToken reads the dashboard token, generating it on first
// use. The file is always owner-read/write only; a token with loose
// permissions is corrected before it is accepted.
func LoadOrCreateAuthToken() (token, path string, err error) {
	path, err = AuthTokenPath()
	if err != nil {
		return "", "", err
	}
	token, err = loadOrCreateAuthToken(path)
	if err != nil {
		return "", "", err
	}
	return token, path, nil
}

func loadOrCreateAuthToken(path string) (string, error) {
	token, err := readAuthToken(path)
	if err == nil {
		return token, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create auth token directory: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return "", fmt.Errorf("secure auth token directory: %w", err)
	}

	token, err = generateAuthToken()
	if err != nil {
		return "", err
	}
	if err := writeNewAuthToken(path, token); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return readAuthToken(path)
		}
		return "", err
	}
	return token, nil
}

func readAuthToken(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("auth token path %s is not a regular file", path)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return rotateAuthToken(path)
	}
	if info.Mode().Perm() != 0o600 {
		if err := os.Chmod(path, 0o600); err != nil {
			return "", fmt.Errorf("secure auth token file: %w", err)
		}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(raw))
	if err := validateAuthToken(token); err != nil {
		return "", fmt.Errorf("auth token %s: %w", path, err)
	}
	return token, nil
}

func validateAuthToken(token string) error {
	if len(token) < minAuthTokenLength {
		return fmt.Errorf("must be at least %d characters", minAuthTokenLength)
	}
	if len(token) > maxAuthTokenLength {
		return fmt.Errorf("must be at most %d characters", maxAuthTokenLength)
	}
	for _, r := range token {
		if r < 33 || r > 126 || r == ':' {
			return errors.New("must contain printable ASCII except whitespace and colon")
		}
	}
	return nil
}

func generateAuthToken() (string, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", fmt.Errorf("generate auth token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(secret[:]), nil
}

func rotateAuthToken(path string) (string, error) {
	token, err := generateAuthToken()
	if err != nil {
		return "", err
	}
	if err := replaceAuthToken(path, token); err != nil {
		return "", fmt.Errorf("rotate exposed auth token: %w", err)
	}
	return token, nil
}

func replaceAuthToken(path, token string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".dashboard-token-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(token + "\n"); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	removeTemp = false
	return nil
}

func writeNewAuthToken(path, token string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.WriteString(token + "\n")
	closeErr := f.Close()
	if writeErr != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write auth token: %w", writeErr)
	}
	if closeErr != nil {
		_ = os.Remove(path)
		return fmt.Errorf("close auth token: %w", closeErr)
	}
	return nil
}
