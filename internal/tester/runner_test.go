package tester

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunnerExecutesExactTotalRequests(t *testing.T) {
	var totalRequestsReceived int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&totalRequestsReceived, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	runner := NewRunner()

	totalRequests := 20
	concurrency := 5

	summary := runner.Run(server.URL, totalRequests, concurrency)

	if summary.TotalRequests != totalRequests {
		t.Fatalf("expected summary total requests %d, got %d", totalRequests, summary.TotalRequests)
	}

	if totalRequestsReceived != int64(totalRequests) {
		t.Fatalf("expected server to receive %d requests, got %d", totalRequests, totalRequestsReceived)
	}
}

func TestRunnerCountsHTTP200Requests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	runner := NewRunner()

	summary := runner.Run(server.URL, 10, 2)

	if summary.SuccessfulRequests != 10 {
		t.Fatalf("expected 10 successful requests, got %d", summary.SuccessfulRequests)
	}

	if summary.StatusCodes[http.StatusOK] != 10 {
		t.Fatalf("expected status 200 count to be 10, got %d", summary.StatusCodes[http.StatusOK])
	}

	if summary.Errors != 0 {
		t.Fatalf("expected 0 errors, got %d", summary.Errors)
	}
}

func TestRunnerCountsDifferentStatusCodes(t *testing.T) {
	var counter int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := atomic.AddInt64(&counter, 1)

		if current <= 3 {
			w.WriteHeader(http.StatusOK)
			return
		}

		if current <= 5 {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	runner := NewRunner()

	summary := runner.Run(server.URL, 6, 3)

	if summary.StatusCodes[http.StatusOK] != 3 {
		t.Fatalf("expected 3 status 200, got %d", summary.StatusCodes[http.StatusOK])
	}

	if summary.StatusCodes[http.StatusNotFound] != 2 {
		t.Fatalf("expected 2 status 404, got %d", summary.StatusCodes[http.StatusNotFound])
	}

	if summary.StatusCodes[http.StatusInternalServerError] != 1 {
		t.Fatalf("expected 1 status 500, got %d", summary.StatusCodes[http.StatusInternalServerError])
	}

	if summary.SuccessfulRequests != 3 {
		t.Fatalf("expected 3 successful requests, got %d", summary.SuccessfulRequests)
	}
}

func TestRunnerCountsErrors(t *testing.T) {
	runner := NewRunner()

	summary := runner.Run("http://127.0.0.1:1", 5, 2)

	if summary.TotalRequests != 5 {
		t.Fatalf("expected total requests 5, got %d", summary.TotalRequests)
	}

	if summary.Errors == 0 {
		t.Fatal("expected errors to be greater than zero")
	}
}

func TestRunnerRespectsConcurrencyLimit(t *testing.T) {
	var currentConcurrent int64
	var maxConcurrent int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := atomic.AddInt64(&currentConcurrent, 1)

		for {
			max := atomic.LoadInt64(&maxConcurrent)
			if current <= max || atomic.CompareAndSwapInt64(&maxConcurrent, max, current) {
				break
			}
		}

		time.Sleep(50 * time.Millisecond)

		atomic.AddInt64(&currentConcurrent, -1)

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	runner := NewRunner()

	totalRequests := 20
	concurrency := 4

	summary := runner.Run(server.URL, totalRequests, concurrency)

	if summary.TotalRequests != totalRequests {
		t.Fatalf("expected total requests %d, got %d", totalRequests, summary.TotalRequests)
	}

	if maxConcurrent > int64(concurrency) {
		t.Fatalf("expected max concurrency to be at most %d, got %d", concurrency, maxConcurrent)
	}
}

func TestRunnerFinishesExecutionWithSummaryTime(t *testing.T) {
	var mu sync.Mutex
	requests := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	runner := NewRunner()

	summary := runner.Run(server.URL, 5, 1)

	if summary.TotalTime <= 0 {
		t.Fatal("expected total time to be greater than zero")
	}

	mu.Lock()
	defer mu.Unlock()

	if requests != 5 {
		t.Fatalf("expected 5 requests, got %d", requests)
	}
}
