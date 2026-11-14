package zerokv

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"slices"
	"strings"
	"sync"
)

const BAD_REQUEST = "BAD_REQUEST"
const KEY_NOT_FOUND = "NOT_FOUND"
const SUCCESS = "SUCCESS"
const UNSUPPORTED_COMMAND = "BAD_COMMAND"
const REQUEST_SIZE_EXCEEDED = "REQUEST_SIZE_EXCEEDED"

const GET = "GET"
const SET = "SET"
const DELETE = "DELETE"

type ZeroKVStore struct {
	store map[string]string
	lock  sync.RWMutex
}

var kvStore = ZeroKVStore{
	store: make(map[string]string),
	lock:  sync.RWMutex{},
}

// Accepts PORT, Logger and MaxRequestSize where MaxRequestSize is in Bytes
type ZeroKVConfig struct {
	Port           int
	Logger         *slog.Logger
	MaxRequestSize int64
}

func SetupZeroKV(config ZeroKVConfig) {
	var logger slog.Logger = *config.Logger

	kvStore.lock.Lock()
	kvStore.store["ZeroKV"] = "Hi There, This is ZeroKV"
	kvStore.lock.Unlock()

	// store["ZeroKV"] = "Hi There, This is ZeroKV"

	server, err := net.Listen("tcp", fmt.Sprintf(":%d", config.Port))

	if err != nil {
		logger.Error("Error during setup of listener")
	}

	logger.Info(fmt.Sprintf("Successfully started listening at port: %d", config.Port))

	for true {
		conn, err := server.Accept()
		if err != nil {
			logger.Error("Error during connection")
			continue
		}

		logger.Info("New Connection made")

		go handleRequests(config, conn)
	}
}

func handleRequests(config ZeroKVConfig, conn net.Conn) {
	defer conn.Close() // Close connection once the go routine returns

	// Implement the handling code
	var logger slog.Logger = *config.Logger

	reader := bufio.NewReaderSize(conn, int(config.MaxRequestSize))

	for true {
		req, err := reader.ReadSlice('\n')

		if err == io.EOF {
			logger.Info("Connection closed")
			return // Terminal case
		} else if err == bufio.ErrBufferFull {
			conn.Write([]byte(REQUEST_SIZE_EXCEEDED + "\n"))
			logger.Info("Closing connection") // Terminal case
			return
		} else if err != nil {
			logger.Error("Could not read the request")
			logger.Error(err.Error())
			continue // Move to waiting for next request
		}

		logger.Info("New Request received")
		request := string(req)

		request = strings.TrimSpace(request)
		parts := strings.Split(request, " ")

		var method string = parts[0]

		if len(method) == 0 {
			conn.Write([]byte(BAD_REQUEST + "\n"))
			continue // Move to waiting for next request
		}

		supportedMethod := []string{GET, SET, DELETE}

		if !slices.Contains(supportedMethod, method) {
			conn.Write([]byte(UNSUPPORTED_COMMAND + "\n"))
			continue // Move to waiting for next request
		}

		var key string = ""
		var value string = ""

		if len(parts) < 2 {
			conn.Write([]byte(BAD_REQUEST + "\n"))
			continue
		}

		if len(parts) >= 2 {
			key = parts[1]
		}
		if len(parts) == 3 {
			value = parts[2]
		}

		switch method {
		case GET:
			if len(parts) > 2 {
				conn.Write([]byte(BAD_REQUEST + "\n"))
				break
			}

			val, err := getFromStore(key)

			if err != nil {
				conn.Write([]byte(err.Error() + "\n"))
				break // To avoid further execution
			}

			conn.Write([]byte(val + "\n"))
		case SET:
			if len(parts) > 3 || len(parts) <= 2 {
				conn.Write([]byte(BAD_REQUEST + "\n"))
				break
			}
			setOnStore(key, value)
			conn.Write([]byte(SUCCESS + "\n"))
		case DELETE:
			if len(parts) > 2 {
				conn.Write([]byte(BAD_REQUEST + "\n"))
				break
			}
			deleteFromStore(key)
			conn.Write([]byte(SUCCESS + "\n"))
		default:
			conn.Write([]byte(UNSUPPORTED_COMMAND + "\n"))
		}
	}
}

func getFromStore(key string) (string, error) {
	kvStore.lock.RLock()
	defer kvStore.lock.RUnlock()

	val, exists := kvStore.store[key]
	if exists {
		return val, nil
	}
	return "", errors.New(KEY_NOT_FOUND)
}

func setOnStore(key string, value string) {
	kvStore.lock.Lock()
	defer kvStore.lock.Unlock()

	kvStore.store[key] = value
}

func deleteFromStore(key string) {
	kvStore.lock.Lock()
	defer kvStore.lock.Unlock()

	delete(kvStore.store, key)
}
