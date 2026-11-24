package heartbeat

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"strconv"
	"time"
)

// Bootstrap nodes to come up first

const NODE_ALIVE = "ALIVE"
const NODE_UNKNOWN = "UNKNOWN"

const NUM_BOOTSTRAP_NODES = 3
const baseAddress = "localhost"

var totalNodes = 3 // Represents globally how many nodes were tried by the process to be added, not actual count of current nodes in network

var basePorts = []int{3000, 3002, 3004}

type Peer struct {
	State string
	Node  Node
	Conn  *net.Conn
}

type CommonConfig struct {
	Logger         *slog.Logger
	MaxRequestSize int64
}

func SetupGossip(commonConfig CommonConfig) {
	SetupBootstrapNodes(commonConfig)
	// Keep launching and removing nodes from the list time to time
	// Launch other nodes
}

func SetupBootstrapNodes(commonConfig CommonConfig) {
	// First setup bootstrap nodes
	var bootstrapNodes []Node

	for idx := range NUM_BOOTSTRAP_NODES {
		nodeId := time.Now().UnixMicro()
		name := "demini-" + strconv.Itoa(idx)
		address := fmt.Sprintf("%s:%d", baseAddress, basePorts[idx])

		node := Node{
			Id:           nodeId,
			Name:         name,
			Address:      address,
			commonConfig: commonConfig,
		}

		bootstrapNodes = append(bootstrapNodes, node)
	}

	for idx := range len(bootstrapNodes) {
		node := &bootstrapNodes[idx]
		// For each prepare node, assign the peer list
		var peerList []Peer

		for _, otherNode := range bootstrapNodes {
			if otherNode.Id != node.Id {
				peerList = append(peerList, Peer{
					Node:  otherNode,
					State: NODE_UNKNOWN,
				})
			}
		}

		// Shuffle to enable random ordering of pings
		rand.Shuffle(len(peerList), func(i, j int) {
			peerList[i], peerList[j] = peerList[j], peerList[i]
		})

		node.PeerList = append(node.PeerList, peerList...)
	}

	// Start each node from bootstrap node system
	for idx := range len(bootstrapNodes) {
		node := bootstrapNodes[idx]
		go node.Start()
	}

}

func AddNodes() {
	// Adds a new node to network every now and then
	totalNodes += 1
}
