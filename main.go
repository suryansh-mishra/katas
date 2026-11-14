package main

import (
	"log/slog"

	"github.com/suryansh-mishra/katas/zerokv"
)

const PORT = 5173

func main() {
	// Program 01
	// tcp_basics.SetupBasicTCP()

	// Program 02
	// tcp_basics.SetupMultiTCP

	// Program 03
	// tcp_basics.SetupEchoTCP(PORT)

	// Program 04
	var zerokvConfig zerokv.ZeroKVConfig = zerokv.ZeroKVConfig{
		Logger:         slog.Default(),
		Port:           PORT,
		MaxRequestSize: 200, // In bytes (200 chars)
	}

	zerokv.SetupZeroKV(zerokvConfig)
}
