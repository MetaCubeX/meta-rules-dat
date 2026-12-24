package source

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"resty.dev/v3"
)

const (
	defaultConcurrency = 8
	defaultUserAgent   = "meta-rules-dat-builder/1.0"
)

// Fetcher downloads remote rule lists with retry and in-memory caching, and
// reads local files.
type Fetcher struct {
	client *resty.Client

	mu    sync.RWMutex
	cache map[string][]byte
}

// NewFetcher creates a Fetcher backed by a Resty v3 client. If client is nil,
// a default client with timeout, retry, and User-Agent is created.
func NewFetcher(client *resty.Client) *Fetcher {
	if client == nil {
		client = resty.New().
			SetTimeout(30 * time.Second).
			SetRetryCount(2).
			SetRetryWaitTime(time.Second).
			SetHeader("User-Agent", defaultUserAgent).
			AddRetryConditions(func(r *resty.Response, err error) bool {
				return r != nil && (r.StatusCode() == http.StatusTooManyRequests || r.StatusCode() >= http.StatusInternalServerError)
			})
	}
	return &Fetcher{
		client: client,
		cache:  make(map[string][]byte),
	}
}

// Close releases resources held by the underlying HTTP client.
func (f *Fetcher) Close() error {
	return f.client.Close()
}

// Prefetch downloads all unique URLs concurrently into the in-memory cache.
func (f *Fetcher) Prefetch(ctx context.Context, urls []string) error {
	if len(urls) == 0 {
		return nil
	}

	sem := make(chan struct{}, defaultConcurrency)
	errCh := make(chan error, len(urls))
	var wg sync.WaitGroup

	for _, u := range urls {
		wg.Add(1)
		go func(rawURL string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				errCh <- ctx.Err()
				return
			}
			if _, err := f.FetchURL(ctx, rawURL); err != nil {
				errCh <- err
			}
		}(u)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

// FetchURL returns the response body for rawURL, serving from cache if already fetched.
func (f *Fetcher) FetchURL(ctx context.Context, rawURL string) ([]byte, error) {
	f.mu.RLock()
	if data, ok := f.cache[rawURL]; ok {
		f.mu.RUnlock()
		return data, nil
	}
	f.mu.RUnlock()

	resp, err := f.client.R().SetContext(ctx).Get(rawURL)
	if err != nil {
		return nil, fmt.Errorf("fetch %q: %w", rawURL, err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("fetch %q: unexpected HTTP status %d", rawURL, resp.StatusCode())
	}

	data := resp.Bytes()
	f.mu.Lock()
	f.cache[rawURL] = data
	f.mu.Unlock()
	return data, nil
}

// ReadFile reads a local file from disk.
func (f *Fetcher) ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file %q: %w", path, err)
	}
	return data, nil
}
