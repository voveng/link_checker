package handler

import (
	"checker/model"
	"checker/pdf"
	"checker/service"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

type Handler struct {
	service *service.CheckerService
	pdfGen  *pdf.Generator
}

func NewHandler(service *service.CheckerService) *Handler {
	return &Handler{
		service: service,
		pdfGen:  pdf.NewGenerator(),
	}
}

func (h *Handler) CheckLinksHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Received request to check links")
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
		log.Printf("Error parsing JSON: %v", err)
		http.Error(w, "Error parsing JSON", http.StatusBadRequest)
		return
	}

	if len(req.Links) == 0 {
		http.Error(w, "No links provided", http.StatusBadRequest)
		return
	}

	log.Printf("Checking %d links", len(req.Links))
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

	log.Printf("Returning response for links_num: %d", linksNum)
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

	log.Printf("Requesting status for ID: %d", linksNum)
	results, exists := h.service.GetResults(linksNum)
	if !exists {
		log.Printf("No results found for ID: %d", linksNum)
		http.Error(w, "Links num not found", http.StatusNotFound)
		return
	}

	log.Printf("Found %d results for ID: %d", len(results), linksNum)
	response := model.StatusResponse{
		ID:      linksNum,
		Status:  "completed",
		Results: results,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) GetReportHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Received request for PDF report")
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idsParam := r.URL.Query().Get("ids")
	if idsParam == "" {
		http.Error(w, "Missing 'ids' parameter", http.StatusBadRequest)
		return
	}

	idStrings := strings.Split(idsParam, ",")
	var ids []int
	for _, idStr := range idStrings {
		id, err := strconv.Atoi(strings.TrimSpace(idStr))
		if err != nil {
			http.Error(w, "Invalid ID in 'ids' parameter", http.StatusBadRequest)
			return
		}
		ids = append(ids, id)
	}

	log.Printf("Generating report for IDs: %v", ids)
	allResults := h.service.GetResultsForPDF(ids)

	pdfBytes, err := h.pdfGen.GenerateReport(allResults)
	if err != nil {
		log.Printf("Error generating PDF: %v", err)
		http.Error(w, "Error generating PDF", http.StatusInternalServerError)
		return
	}

	log.Printf("PDF generated successfully, size: %d bytes", len(pdfBytes))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	w.Write(pdfBytes)
}
