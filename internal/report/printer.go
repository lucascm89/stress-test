package report

import (
	"fmt"
	"sort"

	"stress-test/internal/tester"
)

func Print(summary *tester.Summary) {
	fmt.Println()
	fmt.Println("Stress Test Report")
	fmt.Println("------------------")
	fmt.Printf("URL: %s\n", summary.URL)
	fmt.Printf("Concurrency: %d\n", summary.Concurrency)
	fmt.Printf("Total time: %s\n", summary.TotalTime)
	fmt.Printf("Total requests: %d\n", summary.TotalRequests)
	fmt.Printf("Requests with HTTP 200: %d\n", summary.SuccessfulRequests)

	fmt.Println()
	fmt.Println("Status code distribution:")

	if len(summary.StatusCodes) == 0 {
		fmt.Println("No HTTP status codes received")
	} else {
		statusCodes := make([]int, 0, len(summary.StatusCodes))

		for statusCode := range summary.StatusCodes {
			statusCodes = append(statusCodes, statusCode)
		}

		sort.Ints(statusCodes)

		for _, statusCode := range statusCodes {
			fmt.Printf("%d: %d\n", statusCode, summary.StatusCodes[statusCode])
		}
	}

	if summary.Errors > 0 {
		fmt.Println()
		fmt.Printf("Errors: %d\n", summary.Errors)
	}
}
