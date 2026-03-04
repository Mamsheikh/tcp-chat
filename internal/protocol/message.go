package protocol

import (
	"encoding/binary"
	"fmt"
)

type MessageType uint8

const (
	TypeJoin  MessageType = 0x01
	TypeMsg   MessageType = 0x02
	TypeLeave MessageType = 0x03
)

const headerSize = 4

type Message struct {
	Type    MessageType
	Room    string
	Payload string
}

func (m *Message) Encode() []byte {
	pkt := make([]byte, headerSize)

	roomBytes := []byte(m.Room)
	payloadBytes := []byte(m.Payload)

	pkt[0] = byte(m.Type)
	pkt[1] = uint8(len(roomBytes))
	binary.BigEndian.PutUint16(pkt[2:4], uint16(len(payloadBytes)))

	pkt = append(pkt, roomBytes...)
	pkt = append(pkt, payloadBytes...)

	return pkt
}

func Decode(data []byte) (*Message, error) {
	if len(data) < headerSize {
		return nil, fmt.Errorf("packet too short")
	}

	msgType := data[0]
	roomLen := int(data[1])
	payloadLen := int(binary.BigEndian.Uint16(data[2:4]))

	expectedLen := headerSize + roomLen + payloadLen
	if len(data) < expectedLen {
		return nil, fmt.Errorf("incomplete packet")
	}

	msg := &Message{
		Type:    MessageType(msgType),
		Room:    string(data[headerSize : headerSize+roomLen]),
		Payload: string(data[headerSize+roomLen : expectedLen]),
	}

	return msg, nil
}
