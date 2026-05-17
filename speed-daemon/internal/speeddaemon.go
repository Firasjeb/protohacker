package internal

import (
	"bufio"
	"encoding/binary"
	"io"
	"log"
	"math"
	"net"
	"sync"
	"time"
)

type ClientType int

const (
	Unknown ClientType = iota
	CameraType
	DispatcherType
)

type Observation struct {
	mile      uint16
	timestamp uint32
	limit     uint16
}

type Server struct {
	mu           sync.Mutex
	listener     net.Listener
	dispatchers  map[uint16]map[*Dispatcher]bool
	observations map[string]map[uint16][]Observation
	pending      map[uint16][]Ticket
	issued       map[string]map[uint16]bool
}

func NewServer() *Server {
	return &Server{
		dispatchers:  make(map[uint16]map[*Dispatcher]bool),
		observations: make(map[string]map[uint16][]Observation),
		pending:      make(map[uint16][]Ticket),
		issued:       make(map[string]map[uint16]bool),
	}

}

func (s *Server) Start() error {

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		return err
	}
	defer ln.Close()
	s.listener = ln
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	reader := bufio.NewReader(conn)
	defer conn.Close()
	var clientType ClientType
	camera := &Camera{}
	dispatcher := &Dispatcher{}
	heartbeatActive := false

	defer func() {
		if dispatcher != nil {
			s.removeDispatcher(dispatcher)
		}
	}()

	for {
		var msgType MsgType
		msgHeader, err := reader.Peek(1)
		if err != nil {
			return
		}
		msgType, err = ParseType(msgHeader[0])
		if err != nil {
			log.Printf("Invalid message %v", err)
			sendError(conn, "Invalid message")
			return
		}
		lenHeader, err := reader.Peek(2)
		if err != nil {
			return
		}
		lenMsg := msgType.Len(lenHeader)
		msg := make([]byte, lenMsg)
		n, err := io.ReadFull(reader, msg)
		if err != nil {
			log.Printf("%d bytes read instead of %d", n, lenMsg)
			return
		}
		switch msgType {
		case Plate:
			if clientType != CameraType {
				if err := sendError(conn, "Already dentified as camera"); err != nil {
					log.Println("Error during write")
				}
				return
			}
			if err := s.handlePlate(msg, camera); err != nil {
				log.Println(err)
				return
			}
		case IAmDispatcher:
			if clientType != Unknown {
				if err := sendError(conn, "Already identified"); err != nil {
					log.Println("Error during write")
				}
				return
			}
			clientType = DispatcherType
			s.handleDispatcher(msg, conn, dispatcher)

		case IAmCamera:
			if clientType != Unknown {
				sendError(conn, "Already identified")
				return
			}
			clientType = CameraType
			camera.Unmarshal(msg)

		case WantHeartbeat:
			if heartbeatActive {
				sendError(conn, "Hearbeat already active")
				return
			}
			heartbeatActive = true
			if err := s.sendHeartbeat(conn, msg); err != nil {
				return

			}

		}
	}

}

func (s *Server) sendHeartbeat(conn net.Conn, data []byte) error {
	interval := binary.BigEndian.Uint32(data[1:]) / 10
	if interval == 0 {
		return nil
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()
	for {
		<-ticker.C
		_, err := conn.Write([]byte{0x41})
		if err != nil {
			ticker.Stop()
			return err
		}
	}
}

func sendError(conn net.Conn, msg string) error {
	_, err := conn.Write([]byte(msg))
	if err != nil {
		log.Println(err)
	}
	return err
}

func (s *Server) handlePlate(msg []byte, cam *Camera) error {

	plateLen := uint8(msg[1])
	plate := string(msg[2 : 2+plateLen])
	offsetTs := 2 + plateLen
	timestamp := binary.BigEndian.Uint32(msg[offsetTs:])
	road := cam.Road
	mile := cam.Mile

	s.mu.Lock()
	if _, ok := s.observations[plate]; !ok {
		s.observations[plate] = make(map[uint16][]Observation)
	}

	observation := Observation{
		mile:      mile,
		timestamp: timestamp,
		limit:     cam.Limit,
	}
	if s.issued[plate] == nil {
		s.issued[plate] = make(map[uint16]bool)
	}

	day := uint16(math.Floor(float64(timestamp) / 86400))
	if !s.issued[plate][day] {
		s.checkSpeedTicket(observation, plate, road, day)
	}

	s.observations[plate][road] = append(s.observations[plate][road], observation)
	s.mu.Unlock()
	return nil
}

func (s *Server) checkSpeedTicket(obs Observation, plate string, road uint16, day uint16) {
	for _, oldObs := range s.observations[plate][road] {
		speed := calcSpeed(oldObs.mile, obs.mile, oldObs.timestamp, obs.timestamp)
		if speed >= float64(obs.limit)+0.5 {
			dispatchers, ok := s.dispatchers[road]
			ticket := newTicket(plate, obs.mile, obs.timestamp, oldObs.mile, oldObs.timestamp, road, speed)
			if !ok {
				s.pending[road] = append(s.pending[road], ticket)
				return
			}
			for dispatcher := range dispatchers {
				_, err := dispatcher.conn.Write(ticket.Marshal())
				if err != nil {
					continue
				}
				s.issued[plate][day] = true
				break
			}
		}

	}

}

func (s *Server) removeDispatcher(d *Dispatcher) {
	s.mu.Lock()
	for _, road := range d.roads {
		delete(s.dispatchers[road], d)
	}

	s.mu.Unlock()

}

func calcSpeed(mile1, mile2 uint16, ts1, ts2 uint32) float64 {
	dist := math.Abs(float64(mile2) - float64(mile1))
	elapsed := math.Abs(float64(ts2) - float64(ts1))
	if elapsed == 0 {
		return 0
	}
	return (dist / elapsed) * 3600.0
}

func (s *Server) handleDispatcher(msg []byte, conn net.Conn, dispatcher *Dispatcher) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dispatcher.Unmarshal(msg, conn)

	for _, road := range dispatcher.roads {
		if s.dispatchers[road] == nil {
			s.dispatchers[road] = make(map[*Dispatcher]bool)
		}
		s.dispatchers[road][dispatcher] = true

		for _, ticket := range s.pending[road] {
			_, err := conn.Write(ticket.Marshal())
			if err != nil {
				return err
			}
		}

	}
	return nil

}
