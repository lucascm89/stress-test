package cli

import "testing"

func TestParseArgsWithValidParams(t *testing.T) {
	params, err := ParseArgs([]string{
		"--url=http://example.com",
		"--requests=100",
		"--concurrency=10",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if params.URL != "http://example.com" {
		t.Fatalf("expected url http://example.com, got %s", params.URL)
	}

	if params.Requests != 100 {
		t.Fatalf("expected requests 100, got %d", params.Requests)
	}

	if params.Concurrency != 10 {
		t.Fatalf("expected concurrency 10, got %d", params.Concurrency)
	}
}

func TestParseArgsReturnsErrorWhenURLIsMissing(t *testing.T) {
	_, err := ParseArgs([]string{
		"--requests=100",
		"--concurrency=10",
	})

	if err == nil {
		t.Fatal("expected error when url is missing")
	}
}

func TestParseArgsReturnsErrorWhenURLIsInvalid(t *testing.T) {
	_, err := ParseArgs([]string{
		"--url=example.com",
		"--requests=100",
		"--concurrency=10",
	})

	if err == nil {
		t.Fatal("expected error when url is invalid")
	}
}

func TestParseArgsReturnsErrorWhenRequestsIsInvalid(t *testing.T) {
	_, err := ParseArgs([]string{
		"--url=http://example.com",
		"--requests=0",
		"--concurrency=10",
	})

	if err == nil {
		t.Fatal("expected error when requests is invalid")
	}
}

func TestParseArgsReturnsErrorWhenConcurrencyIsInvalid(t *testing.T) {
	_, err := ParseArgs([]string{
		"--url=http://example.com",
		"--requests=100",
		"--concurrency=0",
	})

	if err == nil {
		t.Fatal("expected error when concurrency is invalid")
	}
}

func TestParseArgsAdjustsConcurrencyWhenGreaterThanRequests(t *testing.T) {
	params, err := ParseArgs([]string{
		"--url=http://example.com",
		"--requests=5",
		"--concurrency=10",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if params.Concurrency != 5 {
		t.Fatalf("expected concurrency to be adjusted to 5, got %d", params.Concurrency)
	}
}
