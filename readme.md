# Go stats daemon

A basic stats daemon implementation.

## Commands

```
go run .
go run . -v # verbose
```

## Code

### Concurrent Server Architecture

The daemon runs both TCP and HTTP servers concurrently using goroutines:

```go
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
```

### Connection Management with Semaphores

Limits concurrent connections using a semaphore pattern:

```go
func StartTcpServer(data *AccData, ctx context.Context, verbose bool) error {
  slots := make(chan common.Semaphore, 10)
  for i := 0; i < 10; i++ {
    slots <- common.Semaphore{}
  }

  for {
    conn, err := listener.Accept()
    if err != nil {
      continue
    }
    go HandleClient(conn, data, slots, verbose)
  }
}

func HandleClient(conn net.Conn, data *AccData, slotsChan chan common.Semaphore, verbose bool) {
  defer conn.Close()
  semaphore := <-slotsChan
  defer func() { slotsChan <- semaphore }()
  
  // Process client connection
}
```

### Graceful Shutdown

The daemon handles shutdown signals gracefully, ensuring all connections are properly closed:

```go
func StartHttpServer(data *AccData, ctx context.Context) error {
  server := &http.Server{
    Addr:    "localhost:3005",
    Handler: mux,
  }

  go func() {
    log.Println("Starting http server on port 3005")
    if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
      log.Printf("Error while starting http server: %v \n", err)
    }
  }()

  // waiting for shutdown signal
  <-ctx.Done()

  shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
  defer cancel()

  server.Shutdown(shutdownCtx)
  return ctx.Err()
}
```

### Thread-Safe Metrics Storage

Uses `sync.Map` for concurrent access to metrics data:

```go
type AccData struct {
  Counters sync.Map
  Gauges   sync.Map
  Timers   sync.Map
}

func (a *AccData) AddCounter(name string, value int) {
  current, _ := a.GetCounter(name)
  a.Counters.Store(name, current+value)
}

func (a *AccData) AddTimer(name string, value int) {
  timer, ok := a.GetTimer(name)

  if !ok {
    timer = TimerData{
      Min:   value,
      Max:   value,
      Sum:   value,
      Avg:   float64(value),
      Count: 1,
    }
    a.Timers.Store(name, timer)
    return
  }

  if value < timer.Min {
    timer.Min = value
  }
  if value > timer.Max {
    timer.Max = value
  }

  timer.Sum += value
  timer.Count++
  timer.Avg = float64(timer.Sum) / float64(timer.Count)

  a.Timers.Store(name, timer)
}
```