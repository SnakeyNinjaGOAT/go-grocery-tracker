package fetcher

import "context"

type FetchResult struct {
	HTMLContent     string
	InterceptedJSON string // left blank if sites don't require
}

type Fetcher interface {
	FetchPage(ctx context.Context, targetUrl string) (*FetchResult, error)
}
