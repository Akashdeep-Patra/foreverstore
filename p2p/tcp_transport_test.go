package p2p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTCPTransport(t *testing.T) {
	listenAddress := ":4000"
	tcpTransportOptions := TCPTransportOptions{
		ListenAddress: listenAddress,
		ShakeHands:    NoOpHandshakeFunc,
		Decoder:       DefaultDecoder{},
	}
	transport := NewTCPTransport(tcpTransportOptions)
	assert.Equal(t, transport.ListenAddress, listenAddress)

	//Server
	assert.Nil(t, transport.ListenAndAccept())

}
