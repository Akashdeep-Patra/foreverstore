package p2p

import "fmt"



type HandshakeFunc func(Peer) error

func NoOpHandshakeFunc(Peer) error {
	fmt.Println("Handshaking")
	return nil
}
