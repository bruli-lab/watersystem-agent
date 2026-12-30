package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/bruli-lab/watersystem-agent/internal/demo"
)

func main() {
	token, err := seed(context.Background(), time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(token)
}

func seed(ctx context.Context, now time.Time) (string, error) {
	if err := demo.SeedPostgres(ctx, now); err != nil {
		return "", err
	}
	return demo.SeedInflux(ctx, now)
}
