package tinyrpc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"time"
)

// JSON Delimited RPC Protocol. Supported methods are ADD, SUB, DIV, MUL.
func SetupTinyRPCClient(config *TinyRPCConfig) {
	conn, err := net.Dial("tcp", fmt.Sprintf(":%d", config.Port))

	if err != nil {
		config.Logger.Error(err.Error())
	}

	config.Logger.Info("Client successfully established connection")

	context := TinyRPCContext{
		conn:   &conn,
		config: config,
	}

	defer conn.Close()

	for true {
		// Connection complete
		// Sending request
		sendRequest(&context)
		time.Sleep(time.Second * 5)
	}
}

func sendRequest(c *TinyRPCContext) {

	var logger slog.Logger = *c.config.Logger

	req := TinyRPCRequest{
		Id:     0,
		Args:   "20,8",
		Method: "DIV",
	}

	jsonReq, err := json.Marshal(req)

	c.config.Logger.Info(string(jsonReq))

	if err != nil {
		logger.Error("Unable to create the json for request")
		logger.Error(err.Error())
		return
	}

	jsonReq = append(jsonReq, byte('\n'))

	(*c.conn).Write(jsonReq)

	reader := bufio.NewReaderSize((*c.conn), int(c.config.MaxRequestSize))
	res, err := reader.ReadSlice('\n')
	var data TinyRPCResponse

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

	err = json.Unmarshal(res, &data)
	logger.Info("Response Received")

	if err != nil {
		logger.Error(err.Error())
	}

	logger.Info("Client: " + data.Result)

}
