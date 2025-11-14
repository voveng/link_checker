package service

import (
	"checker/model"
	"checker/storage"
	"fmt"
	"net/http"
	"time"
)

type CheckerService struct {
	storage storage.Storage
	results map[int]model.URLResult
	urls    []model.Url
	nextId  int
}

func NewCheckerService(storage storage.Storage) *CheckerService {
	service := &CheckerService{
		storage: storage,
		results: make(map[int]model.URLResult),
		urls:    make([]model.Url, 0),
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

func (s *CheckerService) AddURL(url model.Url) {
	s.urls = append(s.urls, url)
}

func (s *CheckerService) Start() {
	ticker := time.NewTicker(10 * time.Second)
	go func() {
		for range ticker.C {
			s.checkURLs()
		}
	}()
}

func (s *CheckerService) checkURLs() {
	fmt.Println("Checking URLs...")
	for i, url := range s.urls {
		go s.checkURL(s.nextId+i, url)
	}
	s.nextId += len(s.urls)
}

func (s *CheckerService) checkURL(id int, url model.Url) {
	var result model.URLResult
	result.URL = url.Url
	result.Timestamp = time.Now()

	resp, err := http.Get(url.Url)
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
	} else {
		defer resp.Body.Close()
		result.Status = "ok"
		result.Code = resp.StatusCode
	}

	s.results[id] = result
	s.storage.SaveState(s.results)
}
