package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	fetchCacheDir          = ".roxie-cache/fetch"
	fetchCacheTTL          = 5 * time.Minute
	defaultLocalAPIBaseURL = "http://localhost:8080"
)

type fetchCacheEntry struct {
	URL        string    `json:"url"`
	StatusCode int       `json:"status_code"`
	Status     string    `json:"status"`
	Body       string    `json:"body"`
	FetchedAt  time.Time `json:"fetched_at"`
}

func commandFetch(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: fetch <url-or-endpoint> [--refresh]")
	}

	target := args[0]
	refresh := len(args) > 1 && args[1] == "--refresh"
	if len(args) > 1 && !refresh {
		return fmt.Errorf("usage: fetch <url-or-endpoint> [--refresh]")
	}

	requestURL, err := normalizeFetchURL(target)
	if err != nil {
		return err
	}

	cacheKey := fetchCacheKey(requestURL)
	if !refresh {
		entry, err := readFetchCache(cacheKey)
		if err == nil && time.Since(entry.FetchedAt) < fetchCacheTTL {
			printFetchResult(entry, true)
			return nil
		}
	}

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(requestURL)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	entry := fetchCacheEntry{
		URL:        requestURL,
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Body:       string(bodyBytes),
		FetchedAt:  time.Now().UTC(),
	}

	if err := writeFetchCache(cacheKey, entry); err != nil {
		return fmt.Errorf("failed to write cache: %w", err)
	}

	printFetchResult(entry, false)
	return nil
}

func normalizeFetchURL(target string) (string, error) {
	trimmed := strings.TrimSpace(target)
	if trimmed == "" {
		return "", fmt.Errorf("url cannot be empty")
	}

	switch {
	case strings.HasPrefix(trimmed, "http://"), strings.HasPrefix(trimmed, "https://"):
		if _, err := url.ParseRequestURI(trimmed); err != nil {
			return "", fmt.Errorf("invalid url: %w", err)
		}
		return trimmed, nil
	case strings.HasPrefix(trimmed, "/"):
		base := os.Getenv("ROXIE_LOCAL_API_BASE")
		if base == "" {
			base = defaultLocalAPIBaseURL
		}
		combined := strings.TrimRight(base, "/") + trimmed
		if _, err := url.ParseRequestURI(combined); err != nil {
			return "", fmt.Errorf("invalid local api url: %w", err)
		}
		return combined, nil
	case strings.HasPrefix(trimmed, "localhost"), strings.HasPrefix(trimmed, "127.0.0.1"):
		localURL := "http://" + trimmed
		if _, err := url.ParseRequestURI(localURL); err != nil {
			return "", fmt.Errorf("invalid local url: %w", err)
		}
		return localURL, nil
	default:
		internetURL := "https://" + trimmed
		if _, err := url.ParseRequestURI(internetURL); err != nil {
			return "", fmt.Errorf("invalid url: %w", err)
		}
		return internetURL, nil
	}
}

func fetchCacheKey(requestURL string) string {
	sum := sha256.Sum256([]byte(requestURL))
	return hex.EncodeToString(sum[:])
}

func fetchCachePath(cacheKey string) string {
	return filepath.Join(fetchCacheDir, cacheKey+".json")
}

func readFetchCache(cacheKey string) (fetchCacheEntry, error) {
	path := fetchCachePath(cacheKey)
	data, err := os.ReadFile(path)
	if err != nil {
		return fetchCacheEntry{}, err
	}

	var entry fetchCacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return fetchCacheEntry{}, err
	}

	return entry, nil
}

func writeFetchCache(cacheKey string, entry fetchCacheEntry) error {
	if err := os.MkdirAll(fetchCacheDir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fetchCachePath(cacheKey), data, 0o644)
}

func printFetchResult(entry fetchCacheEntry, fromCache bool) {
	source := "network"
	if fromCache {
		source = "cache"
	}

	fmt.Printf("Source: %s\n", source)
	fmt.Printf("URL: %s\n", entry.URL)
	fmt.Printf("Status: %s\n", entry.Status)
	fmt.Printf("Fetched At: %s\n\n", entry.FetchedAt.Format(time.RFC3339))
	fmt.Println(entry.Body)
}
