package receiver

import (
	app "email_signer/internal/application/receiver"
	"email_signer/internal/interfaces/http/httpjson"
	"net/http"
)

type Handler struct {
	uc *app.UseCase
}

func NewHandler(uc *app.UseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/receive", h.receive)
	mux.HandleFunc("/health", h.health)
}

func (h *Handler) receive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)

		return
	}

	var req app.ReceiveRequest

	if err := httpjson.Decode(r, &req); err != nil {
		httpjson.Write(w, http.StatusBadRequest, map[string]any{"error": err.Error()})

		return
	}

	res, err := h.uc.Execute(req)
	if err != nil {
		httpjson.Write(w, http.StatusBadRequest, map[string]any{"error": err.Error()})

		return
	}

	httpjson.Write(w, http.StatusOK, res)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	httpjson.Write(w, http.StatusOK, map[string]string{"status": "ok"})
}
