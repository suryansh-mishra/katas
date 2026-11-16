package tinyrpc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
)

// JSON Delimited RPC Protocol. Supported methods are ADD, SUB, DIV, MUL.
func SetupTinyRPC(config *TinyRPCConfig) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", config.Port))

	if err != nil {
		config.Logger.Error("Error starting the server")
		config.Logger.Error(err.Error())
		panic(err)
	}

	config.Logger.Info("Server started listening")

	for true {
		conn, err := listener.Accept()

		if err != nil {
			config.Logger.Error(err.Error())
			continue
		}

		go handleRequests(&TinyRPCContext{
			config: config,
			conn:   &conn,
		})
	}
}

func handleRequests(c *TinyRPCContext) {
	// For every connection, process incoming reqs
	defer (*c.conn).Close() // Close connection once the go routine returns

	// Implement the handling code
	var logger slog.Logger = *c.config.Logger

	reader := bufio.NewReaderSize((*c.conn), int(c.config.MaxRequestSize))

	for true {
		req, err := reader.ReadSlice('\n')

		if errors.Is(err, io.EOF) {
			logger.Error("Connection closed")
			return // terminal case
		} else if errors.Is(err, bufio.ErrBufferFull) {
			(*c.conn).Write([]byte(fmt.Sprintln(REQUEST_SIZE_EXCEEDED)))
			logger.Error("Closing connection")
			return // terminal case
		} else if err != nil {
			logger.Error("Could not read the request")
			logger.Error(err.Error())
			return
		}

		logger.Info("New Request Received")

		var data TinyRPCRequest
		err = json.Unmarshal(req, &data)

		if err != nil {
			logger.Error(err.Error())

		}

		args := strings.Split(data.Args, ",")

		nums, err := getSliceFromArgs(args)

		if len(args) <= 1 {
			// Send issue and Close connection
			(*c.conn).Write([]byte(fmt.Sprintln(BAD_REQUEST)))
			return
		} else if err != nil {
			(*c.conn).Write([]byte(err.Error()))
			logger.Error(err.Error())
			return
		}

		res := 0

		switch data.Method {
		case METHOD_ADD:
			for _, num := range nums {
				res += num
			}

		case METHOD_SUB:
			for idx, num := range nums {
				if idx == 0 {
					res += num
				} else {
					res -= num
				}
			}

		case METHOD_MUL:
			for idx, num := range nums {
				if idx == 0 {
					res = num
				} else {
					res *= num
				}
			}

		case METHOD_DIV:
			for idx, num := range nums {
				if idx == 0 {
					res = num
				} else if num == 0 {
					err = errors.New("Divide by 0 error")
					(*c.conn).Write([]byte(err.Error()))
					logger.Error(err.Error())
					return
				} else {
					res /= num
				}
			}
		default:
			(*c.conn).Write([]byte(fmt.Sprintln(BAD_REQUEST)))
			return
		}

		response := TinyRPCResponse{
			Id:     data.Id,
			Result: strconv.FormatInt(int64(res), 10),
			Error:  "",
		}

		logger.Info(string(response.Result))

		jsonResponse, err := json.Marshal(response)
		jsonResponse = append(jsonResponse, byte('\n'))

		(*c.conn).Write(jsonResponse)

		logger.Info(data.Method)
		logger.Info(data.Args)
	}
}

func getSliceFromArgs(args []string) ([]int, error) {
	var nums = make([]int, len(args))

	for i := 0; i < len(args); i++ {
		num, err := strconv.Atoi(args[i])
		if err != nil {
			return []int{}, err
		}
		nums[i] = num
	}

	return nums, nil
}
