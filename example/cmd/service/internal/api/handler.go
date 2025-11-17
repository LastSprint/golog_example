package api

import "net/http"

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) HandleRequest(w http.ResponseWriter, r *http.Request) {

}
