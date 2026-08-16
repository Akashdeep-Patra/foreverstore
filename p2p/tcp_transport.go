package p2p

import (
	"fmt"
	"net"
	"sync"
)

// TCPPeer represents the remote node over a tcp established connection
type TCPPeer struct {
	//connection is the underlying tcp connection of the peer
	connection net.Conn

	// if we dial and retrive a connection then outbound is true
	// if we accept and retrive a connection then outbound is false
	outbound bool
}

func NewTCPPeer(connection net.Conn, outbound bool) *TCPPeer {
	return &TCPPeer{
		connection: connection,
		outbound:   outbound,
	}
}

type TCPTransportOptions struct {
	ListenAddress string
	listener      net.Listener
	ShakeHands    HandshakeFunc
	Decoder       Decoder
}

type TCPTransport struct {
	TCPTransportOptions

	peers map[net.Addr]Peer
	mutex sync.RWMutex
}

func NewTCPTransport(options TCPTransportOptions) *TCPTransport {
	return &TCPTransport{
		TCPTransportOptions: options,
	}
}

func (transport *TCPTransport) ListenAndAccept() error {
	listener, err := net.Listen("tcp", transport.ListenAddress)
	if err != nil {
		return err
	}
	transport.listener = listener
	go transport.startAcceptLoop()
	return nil
}

func (transport *TCPTransport) startAcceptLoop() error {
	for {
		connection, err := transport.listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection", err)
			return err
		}
		go transport.handleConnection(connection)
	}
}

func (transport *TCPTransport) handleConnection(connection net.Conn) error {
	peer := NewTCPPeer(connection, true)
	if err := transport.ShakeHands(peer); err != nil {
		fmt.Println("Error shaking hands", err)
		connection.Close()
		return err
	}
	fmt.Println("New incoming connection from", peer)
	message := &Message{}
	for {
		if err := transport.Decoder.Decode(connection, message); err != nil {
			fmt.Println("Error decoding message", err)
			continue
		}
		fmt.Println("Received message", message)
	}
}
