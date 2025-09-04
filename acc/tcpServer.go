package acc

import (
	"bufio"
	"context"
	"errors"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Kostayne/go-stats-daemon/common"
)

func StartTcpServer(data *AccData, ctx context.Context, verbose bool) error {
	doneChan := make(chan struct{})

	// Get TCP port from environment variable, default to 3000
	tcpPort := os.Getenv("TCP_PORT")
	if tcpPort == "" {
		tcpPort = "3000"
	}

	log.Printf("Starting receiver on port %s", tcpPort)
	listener, err := net.Listen("tcp", "0.0.0.0:"+tcpPort)
	if err != nil {
		log.Println(err)
	}
	defer listener.Close()

	slots := make(chan common.Semaphore, 10)

	for i := 0; i < 10; i++ {
		slots <- common.Semaphore{}
	}

	go func() {
		defer close(doneChan)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				conn, err := listener.Accept()
				if err != nil {
					if !errors.Is(err, net.ErrClosed) {
						log.Println("Error accepting connection:", err)
					}
					continue
				}

				if verbose {
					log.Printf("Accepted connection from %s", conn.RemoteAddr())
				}

				go HandleClient(conn, data, slots, verbose)
			}
		}
	}()

	// waiting for shutdown signal
	<-ctx.Done()
	listener.Close()

	// waiting for all connections to be closed
	<-doneChan

	return ctx.Err()
}

func HandleClient(conn net.Conn, data *AccData, slotsChan chan common.Semaphore, verbose bool) {
	defer conn.Close()
	semaphore := <-slotsChan
	defer func() { slotsChan <- semaphore }()

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		conn.SetReadDeadline(time.Now().Add(time.Minute * 3))
		line := scanner.Text()

		if verbose {
			log.Printf("Received line: %s", line)
		}

		HandleLine(line, data)
	}
}

func HandleLine(line string, data *AccData) {
	trimmed := strings.Trim(line, " \t")

	if len(trimmed) == 0 {
		return
	}

	parts := strings.Split(trimmed, ":")

	if len(parts) < 2 {
		return
	}

	bucket := parts[0]
	command := strings.Split(parts[1], "|")

	if len(command) < 2 {
		return
	}

	valueStr := command[0]
	commandType := command[1]

	switch commandType {
	case "c":
		{
			val, err := strconv.ParseFloat(valueStr, 64)
			if err != nil {
				return
			}

			data.AddCounter(bucket, int(val))
		}
	case "g":
		{
			val, err := strconv.ParseFloat(valueStr, 64)
			if err != nil {
				return
			}

			data.SetGauge(bucket, val)
		}
	case "ms":
		{
			val, err := strconv.Atoi(valueStr)
			if err != nil {
				log.Printf("Error parsing timer value: %v", err)
				return
			}

			data.AddTimer(bucket, val)
		}
	}
}
