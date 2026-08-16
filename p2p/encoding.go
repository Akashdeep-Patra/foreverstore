package p2p

import (
	"encoding/gob"
	"io"
)

type Decoder interface {
	Decode(io.Reader, *Message) error
}

type GobDecoder struct{}

func (decoder GobDecoder) Decode(reader io.Reader, message *Message) error {
	return gob.NewDecoder(reader).Decode(message)
}

type DefaultDecoder struct{}

func (decoder DefaultDecoder) Decode(reader io.Reader, message *Message) error {
	buffer := make([]byte, 1028)
	n, err := reader.Read(buffer)
	if err != nil {
		return err
	}
	message.Payload = buffer[:n]
	return nil
}
