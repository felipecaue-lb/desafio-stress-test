package main

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type Config struct {
	URL         string
	Requests    int
	Concurrency int
}

type Result struct {
	StatusCode int
	Duration   time.Duration
	Err        error
}

func RunLoadTest(cfg Config) ([]Result, time.Duration) {
	transport := &http.Transport{
		MaxIdleConnsPerHost: cfg.Concurrency,
	}
	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
	}

	jobs := make(chan struct{}, cfg.Concurrency)
	results := make(chan Result, cfg.Requests)

	var wg sync.WaitGroup
	var done atomic.Int64

	start := time.Now()

	for i := 0; i < cfg.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				reqStart := time.Now()
				resp, err := client.Get(cfg.URL)
				duration := time.Since(reqStart)
				if err != nil {
					results <- Result{Err: err, Duration: duration}
				} else {
					resp.Body.Close()
					results <- Result{StatusCode: resp.StatusCode, Duration: duration}
				}
				done.Add(1)
			}
		}()
	}

	go func() {
		for {
			n := done.Load()
			fmt.Printf("\rProgresso: %d/%d requisições", n, cfg.Requests)
			if n >= int64(cfg.Requests) {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		fmt.Println()
	}()

	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	wg.Wait()
	close(results)

	totalDuration := time.Since(start)

	var allResults []Result
	for r := range results {
		allResults = append(allResults, r)
	}

	return allResults, totalDuration
}
