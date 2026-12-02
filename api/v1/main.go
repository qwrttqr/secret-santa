package v1

import (
	"net/http"

	"secret-santa/api/v1/routes"
)

func RegisterRoutes(crypto routes.CryptoService) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/assignments", routes.NewCreateAssignmentsHandler(crypto))
	mux.Handle("POST /api/v1/assignments/decrypt", routes.NewDecryptAssignmentHandler(crypto))
	mux.Handle("GET /api/v1/keys", routes.NewKeyGenerationHandlers(crypto))
	return mux
}
