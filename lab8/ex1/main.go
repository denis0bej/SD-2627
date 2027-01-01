package main

import (
	"fmt"
	"os"
	"sync"
)

const (
	R1 = 0 // clientul cere o citire
	R2 = 1 // nodul raspunde clientului cu valoarea locala
	W1 = 2 // clientul cere o scriere
	W2 = 3 // nodul trimite scrierea catre primar
	W3 = 4 // primarul cere replicilor sa isi actualizeze copia
	W4 = 5 // replica confirma actualizarea (ACK)
	W5 = 6 // scrierea s-a terminat
)

const (
	primaryID = 0
	clientID  = -1
)

type Message struct {
	SenderID int
	Type     int
	Value    int
}

type Node struct {
	id     int
	x      int // replica locala
	inbox  chan Message
	client chan Message // raspunsurile catre client
	nodes  []*Node      // toate nodurile din sistem
}

func Send(msg Message, target *Node) {
	target.inbox <- msg
}

func (n *Node) Broadcast(msg Message) {
	for _, t := range n.nodes {
		if t.id == n.id {
			continue
		}
		Send(msg, t)
	}
}

func (n *Node) Write(value int) {
	n.x = value
	n.Broadcast(Message{n.id, W3, value})

	// asteptam ACK de la fiecare replica
	for range len(n.nodes) - 1 {
		<-n.inbox
	}
}

// Run proceseaza mesajele primite de nod pana cand se inchide inbox-ul
func (n *Node) Run(wg *sync.WaitGroup) {
	defer wg.Done()

	for msg := range n.inbox {
		switch msg.Type {
		case R1:
			n.client <- Message{n.id, R2, n.x}
		case W1:
			if n.id == primaryID {
				n.Write(msg.Value)
				n.client <- Message{n.id, W5, msg.Value}
			} else {
				Send(Message{n.id, W2, msg.Value}, n.nodes[primaryID])
			}
		case W2: // doar pe primar
			n.Write(msg.Value)
			Send(Message{n.id, W5, msg.Value}, n.nodes[msg.SenderID])
		case W3: // doar pe replici
			n.x = msg.Value
			Send(Message{n.id, W4, msg.Value}, n.nodes[primaryID])
		case W5: // doar pe nodul care a initiat scrierea
			n.client <- Message{n.id, W5, msg.Value}
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	if n < 1 || m < 0 {
		fmt.Fprintln(os.Stderr, "input invalid: trebuie n >= 1 si m >= 0")
		os.Exit(1)
	}

	// INIT

	client := make(chan Message)
	nodes := make([]*Node, n)
	for i := range nodes {
		// buffer de n pt ca primarul primeste cel mult n-1 ACK-uri deodata
		nodes[i] = &Node{id: i, inbox: make(chan Message, n), client: client, nodes: nodes}
	}

	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go nodes[i].Run(&wg)
	}

	// OPERATII

	for range m {
		var op string
		var id, val int
		fmt.Scan(&op, &id)
		if op == "W" {
			fmt.Scan(&val)
		}

		// clientul asteapta raspunsul (R2 sau W5) inainte de urmatoarea operatie
		if op == "R" {
			Send(Message{clientID, R1, 0}, nodes[id])
			fmt.Println((<-client).Value)
		} else {
			Send(Message{clientID, W1, val}, nodes[id])
			<-client
		}
	}

	// STOP

	for i := range nodes {
		close(nodes[i].inbox)
	}
	wg.Wait()
}