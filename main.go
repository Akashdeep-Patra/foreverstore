package main

import (
	"log"

	"github.com/Akashdeep-Patra/foreverstore/p2p"
)

func main() {
	tcpTransportOptions := p2p.TCPTransportOptions{
		ListenAddress: ":3000",
		ShakeHands:    p2p.NoOpHandshakeFunc,
		Decoder:       p2p.DefaultDecoder{},
	}
	transport := p2p.NewTCPTransport(tcpTransportOptions)
	if err := transport.ListenAndAccept(); err != nil {
		log.Fatal(err)
	}
	select {}
}
