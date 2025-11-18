package service

import (
	"checker/model"
	"checker/storage"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"
)

type CheckerService struct {
	storage    storage.Storage
	results    map[int][]model.URLResult
	nextId     int
	resultsMux sync.RWMutex
	wg         sync.WaitGroup
	nextIDMux  sync.Mutex
}

func NewCheckerService(storage storage.Storage) *CheckerService {
	log.Println("Initializing CheckerService")
	service := &CheckerService{
		storage: storage,
		results: make(map[int][]model.URLResult),
		nextId:  1,
	}

	if loadedResults, err := storage.LoadState(); err == nil {
		service.results = loadedResults
		maxID := 0
		for id := range service.results {
			if id > maxID {
				maxID = id
			}
		}
		service.nextId = maxID + 1
		log.Printf("Loaded %d existing results from storage, next ID will be: %d", len(service.results), service.nextId)
	} else {
		log.Println("No existing state found, starting with fresh service")
	}

	return service
}

func (s *CheckerService) CheckURLs(urls []string) ([]model.URLResult, int) {
	id := s.generateNextID()
	log.Printf("Starting check for %d URLs with ID: %d", len(urls), id)

	batchResults := make([]model.URLResult, len(urls))

	s.wg.Add(len(urls))
	for i, u := range urls {
		go func(index int, urlStr string) {
			defer s.wg.Done()
			log.Printf("Checking URL: %s", urlStr)
			result := s.checkSingleURL(urlStr)
			log.Printf("Finished checking URL: %s, status: %s", urlStr, result.Status)
			batchResults[index] = result
		}(i, u)
	}

	s.wg.Wait()
	log.Printf("All URLs checked for ID: %d, total results: %d", id, len(batchResults))

	s.resultsMux.Lock()
	defer s.resultsMux.Unlock()
	s.results[id] = batchResults
	if err := s.storage.SaveState(s.results); err != nil {
		log.Printf("Error saving state: %v", err)
	} else {
		log.Printf("State saved successfully for ID: %d", id)
	}

	return batchResults, id
}

func (s *CheckerService) GetResults(id int) ([]model.URLResult, bool) {
	s.resultsMux.RLock()
	defer s.resultsMux.RUnlock()
	results, exists := s.results[id]
	return results, exists
}

func (s *CheckerService) checkSingleURL(rawURL string) model.URLResult {
	parsedURL, err := url.Parse(rawURL)
	if err != nil || parsedURL.Scheme == "" {
		log.Printf("Adding https scheme to URL: %s", rawURL)
		rawURL = "https://" + rawURL
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Head(rawURL)
	if err != nil || (resp != nil && resp.StatusCode == http.StatusMethodNotAllowed) {
		log.Printf("HEAD request failed for URL: %s, trying GET", rawURL)
		resp, err = client.Get(rawURL)
	}

	result := model.URLResult{
		URL:       rawURL,
		Timestamp: time.Now(),
	}

	if err != nil {
		log.Printf("Error checking URL %s: %v", rawURL, err)
		result.Status = "unavailable"
		result.Error = err.Error()
		result.Code = 0
		return result
	}
	defer resp.Body.Close()

	result.Code = resp.StatusCode
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		log.Printf("URL %s is available, status code: %d", rawURL, resp.StatusCode)
		result.Status = "available"
	} else {
		log.Printf("URL %s is unavailable, status code: %d", rawURL, resp.StatusCode)
		result.Status = "unavailable"
		result.Error = resp.Status
	}

	return result
}

func (s *CheckerService) generateNextID() int {
	s.nextIDMux.Lock()
	defer s.nextIDMux.Unlock()

	id := s.nextId
	s.nextId++
	return id
}

func (s *CheckerService) GetResultsForPDF(ids []int) map[int][]model.URLResult {
	allResults := make(map[int][]model.URLResult)

	for _, id := range ids {
		if results, exists := s.GetResults(id); exists {
			allResults[id] = results
		}
	}

	return allResults
}

func (s *CheckerService) Wait() {
	s.wg.Wait()
}
func (s *CheckerService) SaveState() error {
	s.resultsMux.RLock()
	defer s.resultsMux.RUnlock()

	resultsCopy := make(map[int][]model.URLResult)
	for k, v := range s.results {
		resultsCopy[k] = v
	}

	return s.storage.SaveState(resultsCopy)
}
