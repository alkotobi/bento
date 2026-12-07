package main

import (
	"context"
	"os"
	"time"

	"bento/internal/app"
	"bento/internal/cli"
	"bento/internal/logx"
)

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func main() {
	a := app.New(systemClock{}, logx.Nop{})
	r := cli.New(a.Transport(), os.Stdout, os.Stderr)
	os.Exit(r.Run(context.Background(), os.Args[1:]))
}
