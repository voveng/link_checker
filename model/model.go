package model

import "time"

type Url struct {
	Url string `json:"url"`
}
type URLResult struct {
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	Code      int       `json:"code,omitempty"`
	Error     string    `json:"error,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

type SimpleURLResult struct {
	URL    string `json:"url"`
	Status string `json:"status"`
}

type LinkCheckRequest struct {
	Links []string `json:"links"`
}

type LinkCheckResponse struct {
	Links    []SimpleURLResult `json:"links"`
	LinksNum int               `json:"links_num"`
}

type StatusResponse struct {
	ID      int         `json:"id"`
	Status  string      `json:"status"`
	Results []URLResult `json:"results,omitempty"`
}

