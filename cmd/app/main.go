package main

import (
	"context"
	"gg/internal/infrastructure"
	"gg/internal/transport"
	"gg/internal/usecase"
	"gg/internal/worker"
	"log"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer func() {
		log.Println("Finished")
		cancel()
	}()

	client := &infrastructure.HTTPClient{}
	analizer := &infrastructure.Analyzer{}
	pool := worker.NewPool(3)

	crawler := usecase.NewCrawler(client, analizer, pool)

	urls := []string{
		"https://www.golang.org",
		"https://www.github.com",
		"https://www.stackoverflow.com",
		"http://228.ru/",
		"http://ya.ru/",
	}

	transport.Run(ctx, crawler, urls)
}
