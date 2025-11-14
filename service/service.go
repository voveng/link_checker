package service

import (
	"checker/model"
	"checker/storage"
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
	}

	return service
}

func (s *CheckerService) CheckURLs(urls []string) ([]model.URLResult, int) {
	id := s.generateNextID()

	batchResults := make([]model.URLResult, len(urls))

	s.wg.Add(len(urls))
	for i, u := range urls {
		go func(index int, urlStr string) {
			defer s.wg.Done()
			result := s.checkSingleURL(urlStr)
			batchResults[index] = result
		}(i, u)
	}

	s.wg.Wait()

	s.resultsMux.Lock()
	defer s.resultsMux.Unlock()
	s.results[id] = batchResults
	s.storage.SaveState(s.results)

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
		rawURL = "https://" + rawURL
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Head(rawURL)
	if err != nil || (resp != nil && resp.StatusCode == http.StatusMethodNotAllowed) {
		resp, err = client.Get(rawURL)
	}

	result := model.URLResult{
		URL:       rawURL,
		Timestamp: time.Now(),
	}

	if err != nil {
		result.Status = "unavailable"
		result.Error = err.Error()
		result.Code = 0
		return result
	}
	defer resp.Body.Close()

	result.Code = resp.StatusCode
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		result.Status = "available"
	} else {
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
