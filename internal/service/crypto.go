package service

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	cryptoerrors "secret-santa/internal/errors"
	"secret-santa/internal/models"
	"strings"

	"filippo.io/age"
)

type Username string

type PairsGenerator interface {
	GeneratePairs([]int) map[int]int
}
type Crypto struct {
	log            *slog.Logger
	pairsGenerator PairsGenerator
}

func NewCrypto(logger *slog.Logger, pairsGenerator PairsGenerator) *Crypto {
	return &Crypto{log: logger, pairsGenerator: pairsGenerator}
}

func (s *Crypto) GenerateKeys() (models.PublicKey, models.SecretKey, error) {
	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		s.log.Error("generate age key pair", "error", err)
		return "", "", fmt.Errorf("generate age key pair: %w", cryptoerrors.ErrKeysGenerationEncryption)
	}
	return models.PublicKey(identity.Recipient().String()), models.SecretKey(identity.String()), nil
}

func (s *Crypto) Decrypt(ciphertext string, secretKey models.SecretKey) (string, error) {
	identity, err := age.ParseHybridIdentity(strings.TrimSpace(string(secretKey)))
	if err != nil {
		return "", cryptoerrors.ErrInvalidSecretKey
	}

	encrypted, err := base64.StdEncoding.DecodeString(strings.TrimSpace(ciphertext))
	if err != nil {
		return "", cryptoerrors.ErrInvalidCiphertext
	}

	reader, err := age.Decrypt(bytes.NewReader(encrypted), identity)
	if err != nil {
		return "", cryptoerrors.ErrAssignmentDecryption
	}

	plaintext, err := io.ReadAll(reader)
	if err != nil {
		return "", cryptoerrors.ErrAssignmentDecryption
	}
	return string(plaintext), nil
}

func (s *Crypto) GenerateCipherTextForUsers(participants []models.Participant) ([]models.EncryptedAssignment, error) {
	if len(participants) < 2 {
		return nil, cryptoerrors.ErrInsufficientParticipants
	}

	ids := make([]int, len(participants))
	recipients := make([]*age.HybridRecipient, len(participants))

	for i, participant := range participants {
		if strings.TrimSpace(participant.Username) == "" {
			return nil, fmt.Errorf("participant %d: %w", i+1, cryptoerrors.ErrInvalidUsername)
		}
		recipient, err := age.ParseHybridRecipient(strings.TrimSpace(string(participant.PublicKey)))
		if err != nil {
			return nil, fmt.Errorf("participant %d: %w", i+1, cryptoerrors.ErrInvalidPublicKey)
		}
		ids[i] = i
		recipients[i] = recipient
	}

	pairs := s.pairsGenerator.GeneratePairs(ids)

	rows := make([]models.EncryptedAssignment, 0, len(participants))
	for giverID, giver := range participants {
		receiver := participants[pairs[giverID]]
		encrypted, err := age.EncryptReader(strings.NewReader(receiver.Username), recipients[giverID])
		if err != nil {
			return nil, fmt.Errorf("%w for %q: %w", cryptoerrors.ErrAssignmentEncryption, giver.Username, err)
		}

		ciphertext, err := io.ReadAll(encrypted)
		if err != nil {
			return nil, fmt.Errorf("%w reading ciphertext for %q: %w", cryptoerrors.ErrAssignmentEncryption, giver.Username, err)
		}

		rows = append(rows, models.EncryptedAssignment{Giver: giver.Username,
			CipherText: base64.StdEncoding.EncodeToString(ciphertext)})
	}

	return rows, nil
}
