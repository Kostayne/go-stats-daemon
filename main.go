package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"

	"github.com/Kostayne/go-stats-daemon/acc"
)

var data = acc.NewAccData()

func main() {
	verbose := slices.Contains(os.Args, "--verbose") || slices.Contains(os.Args, "-v")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	wg := sync.WaitGroup{}

	wg.Add(2)
	go runServer(&wg, func() error {
		return acc.StartTcpServer(data, ctx, verbose)
	})

	go runServer(&wg, func() error {
		return acc.StartHttpServer(data, ctx)
	})

	<-ctx.Done()
	log.Println("Shutting down servers")

	wg.Wait()
}

func runServer(wg *sync.WaitGroup, runFunc func() error) {
	defer wg.Done()

	if err := runFunc(); err != nil {
		if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			log.Printf("Error while running server: %v", err)
			os.Exit(1)
		}
	}
}
