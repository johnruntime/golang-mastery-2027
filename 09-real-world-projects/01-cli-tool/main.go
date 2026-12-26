// Command linkcheck reports the HTTP status of each URL given as an argument.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"
)

type result struct {
	URL    string
	Status int
	Err    error
}

// check fetches the URLs with at most `workers` requests in flight.
// Results are in the same order as urls.
func check(ctx context.Context, client *http.Client, workers int, urls []string) []result {
	results := make([]result, len(urls))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range jobs {
				results[i] = fetch(ctx, client, urls[i])
			}
		})
	}
	for i := range urls {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

func fetch(ctx context.Context, client *http.Client, url string) result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return result{URL: url, Err: err}
	}
	res, err := client.Do(req)
	if err != nil {
		return result{URL: url, Err: err}
	}
	defer res.Body.Close()
	return result{URL: url, Status: res.StatusCode}
}

// report prints one line per result and returns the number of failures.
func report(w io.Writer, results []result) (failed int) {
	for _, r := range results {
		switch {
		case r.Err != nil:
			failed++
			fmt.Fprintf(w, "ERR %s: %v\n", r.URL, r.Err)
		case r.Status >= 400:
			failed++
			fmt.Fprintf(w, "%d %s\n", r.Status, r.URL)
		default:
			fmt.Fprintf(w, "%d %s\n", r.Status, r.URL)
		}
	}
	return failed
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: linkcheck URL...")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := &http.Client{Timeout: 10 * time.Second}
	if report(os.Stdout, check(ctx, client, 4, os.Args[1:])) > 0 {
		os.Exit(1)
	}
}
