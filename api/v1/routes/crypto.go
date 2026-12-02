package routes

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	cryptoerrors "secret-santa/internal/errors"
	"secret-santa/internal/models"
	"strings"
)

type decryptAssignmentRequest struct {
	Ciphertext string           `json:"ciphertext"`
	SecretKey  models.SecretKey `json:"secret_key"`
}

type decryptAssignmentResponse struct {
	Recipient string `json:"recipient"`
}

func NewDecryptAssignmentHandler(crypto CryptoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		var request decryptAssignmentRequest
		if err := decoder.Decode(&request); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
			http.Error(w, "invalid decryption request", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(request.Ciphertext) == "" || strings.TrimSpace(string(request.SecretKey)) == "" {
			http.Error(w, "ciphertext and secret_key are required", http.StatusBadRequest)
			return
		}

		recipient, err := crypto.Decrypt(request.Ciphertext, request.SecretKey)
		if err != nil {
			switch {
			case errors.Is(err, cryptoerrors.ErrInvalidSecretKey):
				http.Error(w, "invalid secret key", http.StatusBadRequest)
			case errors.Is(err, cryptoerrors.ErrInvalidCiphertext):
				http.Error(w, "invalid ciphertext", http.StatusBadRequest)
			case errors.Is(err, cryptoerrors.ErrAssignmentDecryption):
				http.Error(w, "could not decrypt assignment", http.StatusBadRequest)
			default:
				slog.ErrorContext(r.Context(), "unexpected assignment decryption failure")
				http.Error(w, "unexpected error", http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(decryptAssignmentResponse{Recipient: recipient}); err != nil {
			slog.ErrorContext(r.Context(), "write decryption response", "error", err)
		}
	}
}

type createKeysResponse struct {
	PublicKey string `json:"public_key"`
	SecretKey string `json:"secret_key"`
}

func NewKeyGenerationHandlers(cryptoService CryptoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		pub, secret, err := cryptoService.GenerateKeys()
		if err != nil {
			http.Error(w, "could not generate keys", http.StatusInternalServerError)
			return
		}
		response := createKeysResponse{PublicKey: string(pub), SecretKey: string(secret)}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			slog.ErrorContext(r.Context(), "write key generation response", "error", err)
		}
	}
}
