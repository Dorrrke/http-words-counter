package transport

import (
	"context"
	"fmt"
	"gg/internal/usecase"
)

func Run(ctx context.Context, crawler *usecase.Crawler, urls []string) {
	results := crawler.Run(ctx, urls)

	totalWords := 0
	totalLinls := 0

	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("Error fetching %s: %v\n", r.URL, r.Err)
			continue
		}

		totalWords += r.WordCount
		totalLinls += r.LinkCount
	}

	fmt.Println("Pages:", len(results))
	fmt.Println("Total words:", totalWords)
	fmt.Println("Total links:", totalLinls)
}
