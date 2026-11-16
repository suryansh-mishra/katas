package main

import (
	"log/slog"

	"github.com/suryansh-mishra/katas/tinyrpc"
)

const PORT = 5173

func main() {
	// Program 01
	// tcp_basics.SetupBasicTCP()

	// Program 02
	// tcp_basics.SetupMultiTCP

	// Program 03
	// tcp_basics.SetupEchoTCP(PORT)

	// Program 04: Concurrent synchronized KV Store over TCP
	// var zerokvConfig zerokv.ZeroKVConfig = zerokv.ZeroKVConfig{
	// 	Logger:         slog.Default(),
	// 	Port:           PORT,
	// 	MaxRequestSize: 200, // In bytes (200 chars)
	// }

	// zerokv.SetupZeroKV(zerokvConfig)

	// Program 05: RPC over TCP
	for true {
		go tinyrpc.SetupTinyRPC(&tinyrpc.TinyRPCConfig{
			Logger:         slog.Default(),
			Port:           PORT,
			MaxRequestSize: 500, // in characters
		})

		go tinyrpc.SetupTinyRPCClient(&tinyrpc.TinyRPCConfig{
			Logger:         slog.Default(),
			Port:           PORT,
			MaxRequestSize: 500, // in characters

		})

		select {}
	}

}
