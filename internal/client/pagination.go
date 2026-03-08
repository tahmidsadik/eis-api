package client

import "context"

// PaginatedResponse is the standard EIS pagination envelope
type PaginatedResponse[T any] struct {
	Items         []T    `json:"items"`
	NextPageToken string `json:"nextPageToken"`
	TotalSize     int    `json:"totalSize"`
}

// FetchPage is a function that fetches a single page of results
type FetchPage[T any] func(ctx context.Context, pageToken string, pageSize int) (*PaginatedResponse[T], error)

// FetchAll iterates through all pages and returns combined results.
// Set maxPages to 0 for unlimited.
func FetchAll[T any](ctx context.Context, fetch FetchPage[T], pageSize int, maxPages int) ([]T, error) {
	var all []T
	pageToken := ""
	pages := 0

	for {
		resp, err := fetch(ctx, pageToken, pageSize)
		if err != nil {
			return nil, err
		}

		all = append(all, resp.Items...)
		pages++

		if resp.NextPageToken == "" || (maxPages > 0 && pages >= maxPages) {
			break
		}
		pageToken = resp.NextPageToken
	}

	return all, nil
}
