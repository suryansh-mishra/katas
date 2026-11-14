package tcp_basics

import (
	"fmt"
	"log"
	"net"
)

func SetupBasicTCP(port int) {
	server, err := net.Listen("tcp", fmt.Sprintf(":%d", port))

	if err != nil {
		log.Println("Failed to setup server")
		panic(err)
	}

	log.Printf("Server is listening at %d\n", port)

	// Accepts 1 connection only

	conn, err := server.Accept()
	if err != nil {
		log.Println("Connection unsuccessful")
		log.Println(err.Error())
	}
	defer conn.Close()

	b := make([]byte, 1024)
	_, err = conn.Read(b)
	if err != nil {
		log.Println("Issue while reading error packets/bytes")
	}
	log.Printf("Read: \n%s\n", string(b))
}
