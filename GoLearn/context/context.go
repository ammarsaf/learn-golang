package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Create a context that will "expire" after 2 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Wait for the context to expire
	<-ctx.Done()

	// Print why it expired
	fmt.Println("Context says:", ctx.Err())
}
