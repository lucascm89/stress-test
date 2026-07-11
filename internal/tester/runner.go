package tester

import (
	"net/http"
	"sync"
	"time"
)

type Runner struct {
	client *http.Client
}

func NewRunner() *Runner {
	return &Runner{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (r *Runner) Run(url string, totalRequests int, concurrency int) *Summary {
	startTime := time.Now()

	jobs := make(chan int)
	results := make(chan RequestResult, totalRequests)

	var wg sync.WaitGroup

	for workerID := 0; workerID < concurrency; workerID++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for range jobs {
				results <- r.executeRequest(url)
			}
		}()
	}

	for i := 0; i < totalRequests; i++ {
		jobs <- i
	}

	close(jobs)

	wg.Wait()
	close(results)

	summary := NewSummary(url, totalRequests, concurrency)
	summary.TotalTime = time.Since(startTime)

	for result := range results {
		if result.Error != nil {
			summary.Errors++
			continue
		}

		summary.StatusCodes[result.StatusCode]++

		if result.StatusCode == http.StatusOK {
			summary.SuccessfulRequests++
		}
	}

	return summary
}

func (r *Runner) executeRequest(url string) RequestResult {
	resp, err := r.client.Get(url)
	if err != nil {
		return RequestResult{
			StatusCode: 0,
			Error:      err,
		}
	}
	defer resp.Body.Close()

	return RequestResult{
		StatusCode: resp.StatusCode,
		Error:      nil,
	}
}
