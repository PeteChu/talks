package main

import (
	"context"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
)

type MyEvent struct {
	Number     int   `json:"number"`
	Iterations int   `json:"iterations"`
	Numbers    []int `json:"numbers"`
}

type Report struct {
	Results      []int  `json:"results"`
	Sum          int    `json:"sum"`
	Max          int    `json:"max"`
	Min          int    `json:"min"`
	ExecTime     string `json:"exec_time"`
	ExecTimeMS   int64  `json:"exec_time_ms"`
	Iterations   int    `json:"iterations"`
	NumbersInput []int  `json:"numbers_input"`
}

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

func handler(ctx context.Context, event MyEvent) (*Report, error) {
	start := time.Now()

	var results []int
	iterations := event.Iterations
	if iterations == 0 {
		iterations = 1
	}

	numbers := event.Numbers
	if len(numbers) == 0 {
		numbers = []int{event.Number}
	}

	for i := 0; i < iterations; i++ {
		for _, num := range numbers {
			if num >= 0 && num <= 40 { // Prevent stack overflow and very long execution
				result := fibonacci(num)
				results = append(results, result)
			}
		}
	}

	duration := time.Since(start)

	// Calculate statistics
	sum := 0
	max := 0
	min := 0

	if len(results) > 0 {
		min = results[0]
		for _, res := range results {
			sum += res
			if res > max {
				max = res
			}
			if res < min {
				min = res
			}
		}
	}

	return &Report{
		Results:      results,
		Sum:          sum,
		Max:          max,
		Min:          min,
		ExecTime:     duration.String(),
		ExecTimeMS:   duration.Milliseconds(),
		Iterations:   iterations,
		NumbersInput: numbers,
	}, nil
}

func main() {
	lambda.Start(handler)
}
