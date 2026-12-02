package keys

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"
)

func DecryptAssignment(ciphertext, secretKey string) (string, error) {
	identity, err := age.ParseHybridIdentity(strings.TrimSpace(secretKey))
	if err != nil {
		return "", fmt.Errorf("incorrect secret key")
	}

	encrypted, err := base64.StdEncoding.DecodeString(strings.TrimSpace(ciphertext))
	if err != nil {
		return "", fmt.Errorf("incorrect base64 ciphertext: %w", err)
	}

	reader, err := age.Decrypt(bytes.NewReader(encrypted), identity)
	if err != nil {
		return "", fmt.Errorf("unable to decrypt: %w", err)
	}

	plaintext, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("unable to read: %w", err)
	}
	return string(plaintext), nil
}
