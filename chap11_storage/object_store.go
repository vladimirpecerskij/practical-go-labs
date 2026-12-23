package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// LocalFileBucket — локальная реализация объектного хранилища (аналог gocloud.dev/blob/fileblob, гл. 11)
type LocalFileBucket struct {
	rootDir   string
	secretKey []byte
}

func NewLocalFileBucket(rootDir string, secret []byte) (*LocalFileBucket, error) {
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return nil, err
	}
	return &LocalFileBucket{rootDir: rootDir, secretKey: secret}, nil
}

func (b *LocalFileBucket) WriteObject(objectID string, data []byte) error {
	target := filepath.Join(b.rootDir, filepath.Base(objectID))
	return os.WriteFile(target, data, 0o644)
}

func (b *LocalFileBucket) Exists(objectID string) bool {
	target := filepath.Join(b.rootDir, filepath.Base(objectID))
	_, err := os.Stat(target)
	return err == nil
}

func (b *LocalFileBucket) SignedURL(objectID string, expiry time.Duration) (string, error) {
	if !b.Exists(objectID) {
		return "", fmt.Errorf("object %q does not exist", objectID)
	}
	expiresAt := time.Now().Add(expiry).Unix()
	payload := fmt.Sprintf("%s:%d", objectID, expiresAt)
	mac := hmac.New(sha256.New, b.secretKey)
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("https://storage.local", objectID, expiresAt, sig), nil
}
