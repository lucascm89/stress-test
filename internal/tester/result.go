package tester

import "time"

type RequestResult struct {
	StatusCode int
	Error      error
}

type Summary struct {
	URL                string
	TotalRequests      int
	Concurrency        int
	TotalTime          time.Duration
	SuccessfulRequests int
	StatusCodes        map[int]int
	Errors             int
}

func NewSummary(url string, totalRequests int, concurrency int) *Summary {
	return &Summary{
		URL:           url,
		TotalRequests: totalRequests,
		Concurrency:   concurrency,
		StatusCodes:   make(map[int]int),
	}
}
