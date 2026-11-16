package tinyrpc

import (
	"log/slog"
	"net"
)

const BAD_REQUEST = "BAD_REQUEST"
const KEY_NOT_FOUND = "NOT_FOUND"
const SUCCESS = "SUCCESS"
const UNSUPPORTED_COMMAND = "BAD_COMMAND"
const REQUEST_SIZE_EXCEEDED = "REQUEST_SIZE_EXCEEDED"

const METHOD_ADD = "ADD"
const METHOD_SUB = "SUB"
const METHOD_MUL = "MUL"
const METHOD_DIV = "DIV"

// REQUEST:
// ID=101
// METHOD=ADD
// ARGS=10,20

// RESPONSE:
// ID=101
// RESULT=30
// ERROR=

type TinyRPCConfig struct {
	Port           int
	Logger         *slog.Logger
	MaxRequestSize int64
}

type TinyRPCContext struct {
	config *TinyRPCConfig
	conn   *net.Conn
}

type TinyRPCRequest struct {
	Id     int64
	Method string
	Args   string
}

type TinyRPCResponse struct {
	Id     int64
	Result string
	Error  string
}
