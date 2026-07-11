package main

import (
	"log"
	"os"

	"stress-test/internal/cli"
	"stress-test/internal/report"
	"stress-test/internal/tester"
)

func main() {
	params, err := cli.ParseArgs(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	runner := tester.NewRunner()

	summary := runner.Run(
		params.URL,
		params.Requests,
		params.Concurrency,
	)

	report.Print(summary)
}
