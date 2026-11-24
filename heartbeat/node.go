package heartbeat

import (
	"errors"
	"fmt"
	"net"
	"time"
)

// Nodes ability to discover each other
// This can happen through gossip discovery protocols

// Static configuration for nodes is also another possible solution

// Bootstrap node for gossip: Take 3 seed servers

type Node struct {
	Id           int64
	Name         string
	Address      string
	PeerList     []Peer
	commonConfig CommonConfig
	listener     net.Listener
}

type LiveNode interface {
	Start()
	listenRequests()
}

func (n *Node) Start() {
	logger := n.commonConfig.Logger

	logger.Info(fmt.Sprintf("Starting node %s w/ id %d assigned an address %s", n.Name, n.Id, n.Address))

	listener, err := net.Listen("tcp", n.Address)

	if err != nil {
		logger.Error(fmt.Sprintf("Error starting node %s", n.Name))
		logger.Error(err.Error())
		return
	}

	n.listener = listener

	go n.listenRequests()

	time.Sleep(1 * time.Second)

	// Contact and save connection with all the nodes in starting peer list
	// for _ = range len(n.PeerList) {
	time.Sleep(5 * time.Second)
	for idx, node := range n.PeerList {
		// Pick the list of peers and try to ping them
		conn, err := net.Dial("tcp", node.Node.Address)

		logger.Info(fmt.Sprintf("node %s tried reaching for node %s", n.Name, node.Node.Name))

		if err != nil {
			logger.Error(fmt.Sprintf("Failed initialization node %s", n.Name))
			logger.Error(err.Error())
			return
		}

		(n.PeerList)[idx].Conn = &conn
		logger.Info(fmt.Sprintf("%s made contact w/ %s", n.Name, node.Node.Name))
		// }
	}
}

func (n *Node) listenRequests() error {
	// If n.listener not available throw

	n.commonConfig.Logger.Info(fmt.Sprintf("Setting up request listener for node %s", n.Name))

	if n.listener == nil {
		// Cannot listen
		n.commonConfig.Logger.Error(fmt.Sprintf("Cannot start listening for requests for node %s", n.Name))
		return errors.New("Can not listen until TCP is setup")
	}

	for true {
		// Inner loop
		conn, err := n.listener.Accept()

		if err != nil {
			n.commonConfig.Logger.Error(fmt.Sprintf("%s node failed to accept a request", n.Name))
			n.commonConfig.Logger.Error(err.Error())
			continue
		}

		n.commonConfig.Logger.Info(fmt.Sprintf("%s made contact", conn.LocalAddr()))

		go n.handleRequest(&conn)
	}

	return nil
}

func (n *Node) handleRequest(c *net.Conn) {
	defer (*c).Close()
	for true {
		var b []byte = make([]byte, 500)
		(*c).Read(b)
		time.Sleep(5 * time.Second)
		(*c).Write([]byte("Ping"))
	}
}
