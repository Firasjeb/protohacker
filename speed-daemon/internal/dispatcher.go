package internal

import (
	"encoding/binary"
	"math"
	"net"
)

type Dispatcher struct {
	roads []uint16
	conn  net.Conn
}

type Ticket struct {
	plate      string
	road       uint16
	mile1      uint16
	timestamp1 uint32
	mile2      uint16
	timestamp2 uint32
	speed      uint16
}

func (dispatcher *Dispatcher) Unmarshal(data []byte, conn net.Conn) {
	offset := 1
	roadLen := 2
	numRoads := data[offset]
	for i := 0; i < int(numRoads); i++ {
		pos := (i + offset) * roadLen
		road := binary.BigEndian.Uint16(data[pos : pos+roadLen])
		dispatcher.roads = append(dispatcher.roads, road)
	}
	dispatcher.conn = conn
}
func newTicket(plate string, mile1 uint16, timestamp1 uint32, mile2 uint16, timestamp2 uint32, road uint16, speed float64) Ticket {
	return Ticket{
		plate:      plate,
		road:       road,
		mile1:      uint16(math.Min(float64(mile1), float64(mile2))),
		mile2:      uint16(math.Max(float64(mile1), float64(mile2))),
		timestamp1: uint32(math.Min(float64(timestamp1), float64(timestamp2))),
		timestamp2: uint32(math.Max(float64(timestamp1), float64(timestamp2))),
		speed:      uint16(math.Round(speed * 100)),
	}

}

func (t Ticket) Marshal() []byte {
	plateBytes := []byte(t.plate)
	buf := make([]byte, 1+1+len(plateBytes)+2+2+4+2+4+2)
	i := 0
	buf[i] = 0x21 // type
	i++
	buf[i] = uint8(len(plateBytes)) // str length
	i++
	copy(buf[i:], plateBytes) // plate
	i += len(plateBytes)
	binary.BigEndian.PutUint16(buf[i:], t.road) // road
	i += 2
	binary.BigEndian.PutUint16(buf[i:], t.mile1) // mile1
	i += 2
	binary.BigEndian.PutUint32(buf[i:], t.timestamp1) // timestamp1
	i += 4
	binary.BigEndian.PutUint16(buf[i:], t.mile2) // mile2
	i += 2
	binary.BigEndian.PutUint32(buf[i:], t.timestamp2) // timestamp2
	i += 4
	binary.BigEndian.PutUint16(buf[i:], t.speed) // speed

	return buf
}
