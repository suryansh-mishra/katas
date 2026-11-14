package tinyrpc

import (
	"fmt"
	"log/slog"
	"net"
)

type TinyRPCConfig struct {
	Port   int
	Logger *slog.Logger
}

type TinyRPCContext struct {
	config *TinyRPCConfig
	conn   *net.Conn
}

// JSON Delimited RPC Protocol. Supported methods are ADD, SUB, DIV, MUL.
func SetupTinyRPC(config *TinyRPCConfig) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", config.Port))

	if err != nil {
		config.Logger.Error("Error starting the server")
		config.Logger.Error(err.Error())
		panic(err)
	}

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

	
}
