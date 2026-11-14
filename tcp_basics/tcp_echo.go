package tcp_basics

import (
	"fmt"
	"log"
	"net"
)

func SetupEchoTCP(port int) {
	var connectionsHandled uint64 = 0
	server, err := net.Listen("tcp", fmt.Sprintf(":%d", port))

	if err != nil {
		log.Println("Failed to setup server")
		panic(err)
	}

	log.Printf("Server is listening at %d\n", port)
	// Accepts N connection
	for true {
		conn, err := server.Accept()
		if err != nil {
			log.Println("Connection unsuccessful")
			log.Println(err.Error())
		}
		defer conn.Close()
		connectionsHandled += 1

		// Adding 'go' makes it concurrent
		go handleEchoConnection(conn, connectionsHandled)
	}
}

func handleEchoConnection(conn net.Conn, connectionCount uint64) {
	log.Printf("Handling Request %d", connectionCount)

	var readSize int = 1024 * 64 // Read 64KB requests max
	var b []byte = make([]byte, readSize)

	_, err := conn.Read(b)
	if err != nil {
		log.Println("Error reading the TCP byte packets")
		log.Println(err.Error())
	}

	log.Println("Request Body: \n" + string(b))

	_, err = conn.Write(b)

	if err != nil {
		log.Println("Error writing the TCP byte packets")
		log.Println(err.Error())
	}
}
