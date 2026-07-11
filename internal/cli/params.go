package cli

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
)

type Params struct {
	URL         string
	Requests    int
	Concurrency int
}

func ParseArgs(args []string) (*Params, error) {
	flagSet := flag.NewFlagSet("stress-test", flag.ContinueOnError)

	urlFlag := flagSet.String("url", "", "URL do serviço a ser testado")
	requestsFlag := flagSet.Int("requests", 0, "Número total de requisições")
	concurrencyFlag := flagSet.Int("concurrency", 0, "Número de chamadas simultâneas")

	if err := flagSet.Parse(args); err != nil {
		return nil, err
	}

	params := &Params{
		URL:         *urlFlag,
		Requests:    *requestsFlag,
		Concurrency: *concurrencyFlag,
	}

	if err := params.Validate(); err != nil {
		return nil, err
	}

	return params, nil
}

func (p *Params) Validate() error {
	if p.URL == "" {
		return errors.New("parameter --url is required")
	}

	parsedURL, err := url.ParseRequestURI(p.URL)
	if err != nil {
		return fmt.Errorf("parameter --url is invalid: %w", err)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("parameter --url must start with http:// or https://")
	}

	if p.Requests <= 0 {
		return errors.New("parameter --requests must be greater than zero")
	}

	if p.Concurrency <= 0 {
		return errors.New("parameter --concurrency must be greater than zero")
	}

	if p.Concurrency > p.Requests {
		p.Concurrency = p.Requests
	}

	return nil
}
