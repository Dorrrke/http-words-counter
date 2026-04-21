package domain

type Result struct {
	URL       string
	WordCount int
	LinkCount int
	Err       error
}
