package main

import (
	"fmt"
	"os"
	"slices"
	"sync"
)

// Tipurile de operatii pe document
const (
	Ins  = 0 // ins(p, c, id)
	Del  = 1 // del(p, id)
	Noop = 2 // nu modifica documentul
)

// Tipurile de mesaje
const (
	Local  = 0 // userul face o operatie pe un client
	Read   = 1 // userul cere continutul replicii
	Sync   = 2 // userul cere clientului sa isi trimita bufferul
	Done   = 3 // clientul a terminat comanda
	Update = 4 // operatie trimisa client -> server sau server -> client
	Ack    = 5 // serverul a aplicat operatia si a trimis-o celorlalti clienti
)

type Op struct {
	Kind     int
	Pos      int
	Char     rune
	ClientID int // clientul care a creat operatia
}

type Message struct {
	Type int
	Op   Op
	Text string // continutul replicii pentru Read
}

type Client struct {
	id     int
	doc    []rune // replica locala
	buffer []Op   // operatii locale pe care serverul nu le-a primit inca
	inbox  chan Message
	user   chan Message // raspunsurile catre user
	server *Server
}

type Server struct {
	doc     []rune
	inbox   chan Message
	clients []*Client
}

func Apply(doc []rune, op Op) []rune {
	switch op.Kind {
	case Ins:
		return slices.Insert(doc, op.Pos, op.Char)
	case Del:
		return slices.Delete(doc, op.Pos, op.Pos+1)
	}
	return doc
}

// IT transforma a astfel incat sa poata fi aplicata dupa b
func IT(a, b Op) Op {
	switch {
	case a.Kind == Ins && b.Kind == Ins:
		// pentru pozitii egale clientul cu id mai mic este primul
		if b.Pos < a.Pos || (b.Pos == a.Pos && b.ClientID < a.ClientID) {
			a.Pos += 1
		}
	case a.Kind == Ins && b.Kind == Del:
		if b.Pos < a.Pos {
			a.Pos -= 1
		}
	case a.Kind == Del && b.Kind == Ins:
		if b.Pos <= a.Pos {
			a.Pos += 1
		}
	case a.Kind == Del && b.Kind == Del:
		if b.Pos < a.Pos {
			a.Pos -= 1
		} else if b.Pos == a.Pos {
			a.Kind = Noop // caracterul a fost deja sters
		}
	}
	return a
}

// operatia se aplica imediat local si se pune in buffer
func (c *Client) LocalOp(op Op) {
	c.doc = Apply(c.doc, op)
	c.buffer = append(c.buffer, op)
}

// clientul trimite bufferul catre server, in ordine, apoi il goleste
func (c *Client) SendBuffer() {
	for _, op := range c.buffer {
		c.server.inbox <- Message{Type: Update, Op: op}
		<-c.inbox // asteptam Ack
	}
	c.buffer = nil
}

// clientul primeste de la server operatia s
func (c *Client) ReceiveOp(s Op) {
	for i, l := range c.buffer {
		c.buffer[i] = IT(l, s) // l adaptata la s (pentru server)
		s = IT(s, l) // s adaptata la l (pentru replica locala)
	}
	c.doc = Apply(c.doc, s)
}

// Run proceseaza mesajele primite de client pana cand se inchide inboxul
func (c *Client) Run(wg *sync.WaitGroup) {
	defer wg.Done()

	for msg := range c.inbox {
		switch msg.Type {
		case Local:
			c.LocalOp(msg.Op)
			c.user <- Message{Type: Done}
		case Read:
			c.user <- Message{Type: Done, Text: string(c.doc)}
		case Sync:
			c.SendBuffer()
			c.user <- Message{Type: Done}
		case Update:
			c.ReceiveOp(msg.Op)
		}
	}
}

// Run aplica fiecare operatie primita si o trimite celorlalti clienti
func (s *Server) Run(wg *sync.WaitGroup) {
	defer wg.Done()

	for msg := range s.inbox {
		s.doc = Apply(s.doc, msg.Op)
		for _, c := range s.clients {
			if c.id == msg.Op.ClientID {
				continue
			}
			c.inbox <- msg
		}
		// Ack abia dupa ce operatia a ajuns in inbox-ul tuturor celorlalti
		s.clients[msg.Op.ClientID].inbox <- Message{Type: Ack}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	// INIT

	user := make(chan Message)
	server := &Server{inbox: make(chan Message, n)}
	for i := range n {
		server.clients = append(server.clients, &Client{id: i, inbox: make(chan Message, n), user: user, server: server})
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go server.Run(&wg)
	for _, c := range server.clients {
		wg.Add(1)
		go c.Run(&wg)
	}

	// request trimite o comanda unui client si asteapta sa fie terminata
	request := func(id int, msg Message) Message {
		server.clients[id].inbox <- msg
		return <-user
	}

	// COMENZI

	for range m {
		var cmd, char string
		var id, pos int
		fmt.Scan(&cmd)
		if cmd == "INS" || cmd == "DEL" || cmd == "READ" {
			fmt.Scan(&id)
		}
		if cmd == "INS" || cmd == "DEL" {
			fmt.Scan(&pos)
		}

		switch cmd {
		case "INS":
			fmt.Scan(&char)
			c := []rune(char)
			if len(c) != 1 {
				fmt.Fprintln(os.Stderr, "caracter invalid:", char)
				os.Exit(1)
			}
			request(id, Message{Type: Local, Op: Op{Ins, pos, c[0], id}})
		case "DEL":
			request(id, Message{Type: Local, Op: Op{Del, pos, 0, id}})
		case "READ":
			fmt.Printf("\"%s\"\n", request(id, Message{Type: Read}).Text)
		case "SYNC":
			for i := range n {
				request(i, Message{Type: Sync})
			}
		}
	}

	// STOP

	close(server.inbox)
	for _, c := range server.clients {
		close(c.inbox)
	}
	wg.Wait()
}