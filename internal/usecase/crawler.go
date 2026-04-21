package usecase

import (
	"context"
	"gg/internal/domain"
	"gg/internal/infrastructure"
	"gg/internal/worker"
	"log"
	"time"
)

type Crawler struct {
	client   *infrastructure.HTTPClient
	analizer *infrastructure.Analyzer
	pool     *worker.Pool
}

func NewCrawler(
	client *infrastructure.HTTPClient,
	analizer *infrastructure.Analyzer,
	pool *worker.Pool,
) *Crawler {
	return &Crawler{
		client:   client,
		analizer: analizer,
		pool:     pool,
	}
}

func (c *Crawler) Run(ctx context.Context, urls []string) []domain.Result {
	results := make(chan domain.Result)

	c.pool.Start(ctx)

	go func() {
		for _, url := range urls {
			u := url

			c.pool.Submit(func() {
				log.Printf("Start job: %s\n", u)
				defer log.Printf("Finish job: %s\n", u)

				body, err := c.client.Fetch(ctx, u)
				if err != nil {
					results <- domain.Result{URL: u, Err: err}
					return
				}

				results <- domain.Result{
					URL:       u,
					WordCount: c.analizer.CountWords(body),
					LinkCount: c.analizer.CountLinks(body),
				}
			})
		}
	}()

	time.Sleep(time.Second)
	go func() {
		c.pool.Wait()
		close(results)
	}()

	var out []domain.Result
	for r := range results {
		out = append(out, r)
	}

	return out
}
