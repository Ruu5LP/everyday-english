package updates

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxResponseBytes = 4 << 20

// Follow redirects only within the original feed's origin, never to a different service.
func contentClient() *http.Client {
	return &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			origin := via[0].URL
			if req.URL.Scheme != origin.Scheme || req.URL.Host != origin.Host || req.URL.User != nil {
				return fmt.Errorf("redirect to a different origin is not allowed")
			}
			return nil
		},
	}
}

func fetch[T any](client *http.Client, ctx context.Context, address string, parse func(io.Reader) ([]T, error)) ([]T, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "EverydayEnglishLocal/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", address, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%s: read response: %w", address, err)
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("%s: response too large", address)
	}
	items, err := parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("%s: no matching items", address)
	}
	return items, nil
}
