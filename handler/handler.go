package handler

import (
	"checker/model"
	"checker/service"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Handler struct {
	service *service.CheckerService
}

func NewHandler(service *service.CheckerService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CheckLinksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	var req model.LinkCheckRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "Error parsing JSON", http.StatusBadRequest)
		return
	}

	if len(req.Links) == 0 {
		http.Error(w, "No links provided", http.StatusBadRequest)
		return
	}

	fullResults, linksNum := h.service.CheckURLs(req.Links)

	simpleResults := make([]model.SimpleURLResult, len(fullResults))
	for i, result := range fullResults {
		simpleResults[i] = model.SimpleURLResult{
			URL:    result.URL,
			Status: result.Status,
		}
	}

	response := model.LinkCheckResponse{
		Links:    simpleResults,
		LinksNum: linksNum,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) GetStatusHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	linksNumStr, ok := vars["id"]
	if !ok {
		http.Error(w, "Invalid URL: missing 'id'", http.StatusBadRequest)
		return
	}

	linksNum, err := strconv.Atoi(linksNumStr)
	if err != nil {
		http.Error(w, "Invalid links_num", http.StatusBadRequest)
		return
	}

	results, exists := h.service.GetResults(linksNum)
	if !exists {
		http.Error(w, "Links num not found", http.StatusNotFound)
		return
	}

	response := model.StatusResponse{
		ID:      linksNum,
		Status:  "completed",
		Results: results,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
