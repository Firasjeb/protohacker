package internal

import "fmt"

type MsgType byte

const (
	Error         MsgType = 0x10
	Plate         MsgType = 0x20
	WantHeartbeat MsgType = 0x40
	Heartbeat     MsgType = 0x41
	IAmCamera     MsgType = 0x80
	IAmDispatcher MsgType = 0x81
)

func ParseType(raw byte) (MsgType, error) {
	switch raw {
	case byte(Error):
		return Error, nil
	case byte(Plate):
		return Plate, nil
	case byte(WantHeartbeat):
		return WantHeartbeat, nil
	case byte(IAmCamera):
		return IAmCamera, nil
	case byte(IAmDispatcher):
		return IAmDispatcher, nil
	default:
		return Error, fmt.Errorf("invalid message type: %x", raw)
	}
}

func (t MsgType) Len(buf []byte) int {
	headerLen := 1
	switch t {
	case Plate:
		plateLen := uint8(buf[headerLen]) + 1
		timestampLen := 4
		return headerLen + int(plateLen) + timestampLen
	case WantHeartbeat:
		return headerLen + 4
	case IAmCamera:
		return headerLen + 3*2
	case IAmDispatcher:
		numroads := uint8(buf[headerLen])
		return headerLen + 1 + int(numroads)*2
	}
	return 0
}
