package internal

import "encoding/binary"

type Camera struct {
	Road  uint16
	Mile  uint16
	Limit uint16
}

func (c *Camera) Unmarshal(msg []byte) {
	c.Road = binary.BigEndian.Uint16(msg[1:3])
	c.Mile = binary.BigEndian.Uint16(msg[3:5])
	c.Limit = binary.BigEndian.Uint16(msg[5:7])
}
