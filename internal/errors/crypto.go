package errors

import "errors"

var (
	ErrInsufficientParticipants = errors.New("at least two participants are required")
	ErrInvalidUsername          = errors.New("username is required")
	ErrInvalidPublicKey         = errors.New("invalid public key")
	ErrAssignmentEncryption     = errors.New("assignment encryption failed")
	ErrKeysGenerationEncryption = errors.New("generate age key pair")
	ErrInvalidSecretKey         = errors.New("invalid secret key")
	ErrInvalidCiphertext        = errors.New("invalid ciphertext")
	ErrAssignmentDecryption     = errors.New("could not decrypt assignment")
)
