package routes

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	cryptoerrors "secret-santa/internal/errors"
	"secret-santa/internal/models"
)

type createAssignmentsRequest struct {
	Participants []participantRequest `json:"participants"`
}

type participantRequest struct {
	Username  string `json:"username"`
	PublicKey string `json:"public_key"`
}

type assignmentResponse struct {
	Giver      string `json:"giver"`
	Ciphertext string `json:"ciphertext"`
}

type CryptoService interface {
	GenerateCipherTextForUsers(participants []models.Participant) ([]models.EncryptedAssignment, error)
	GenerateKeys() (models.PublicKey, models.SecretKey, error)
	Decrypt(ciphertext string, secretKey models.SecretKey) (string, error)
}

func NewCreateAssignmentsHandler(generator CryptoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var createAssignReq createAssignmentsRequest

		if err := json.NewDecoder(r.Body).Decode(&createAssignReq); err != nil {
			http.Error(w, "invalid create assign request", http.StatusBadRequest)
			return
		}
		participants := make([]models.Participant, 0, len(createAssignReq.Participants))

		for _, p := range createAssignReq.Participants {
			participants = append(participants, models.Participant{Username: p.Username, PublicKey: models.PublicKey(p.PublicKey)})
		}

		res, err := generator.GenerateCipherTextForUsers(participants)

		if err != nil {
			switch {
			case errors.Is(err, cryptoerrors.ErrInsufficientParticipants),
				errors.Is(err, cryptoerrors.ErrInvalidUsername),
				errors.Is(err, cryptoerrors.ErrInvalidPublicKey):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, cryptoerrors.ErrAssignmentEncryption):
				slog.ErrorContext(r.Context(), "encrypt assignments", "error", err)
				http.Error(w, "could not encrypt assignments", http.StatusInternalServerError)
			default:
				slog.ErrorContext(r.Context(), "generate assignments", "error", err)
				http.Error(w, "unexpected error", http.StatusInternalServerError)
			}
			return
		}

		response := make([]assignmentResponse, 0, len(res))
		for _, row := range res {
			response = append(response, assignmentResponse{Giver: row.Giver, Ciphertext: row.CipherText})
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			slog.ErrorContext(r.Context(), "write assignments response", "error", err)
		}
	}
}
