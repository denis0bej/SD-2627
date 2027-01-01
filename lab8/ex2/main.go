package main

import (
	"fmt"
	"os"
	"sync"
)

const (
	R1         = 0  // clientul cere o citire
	R2         = 1  // nodul raspunde clientului cu valoarea locala
	W1         = 2  // clientul cere o scriere
	MoveReq    = 3  // nodul cere primarului curent sa ii cedeze rolul
	W2         = 4  // vechiul primar transfera obiectul x si rolul de primar
	NewPrimary = 5  // noul primar isi anunta identitatea
	W3         = 6  // scrierea locala s-a terminat
	Sync       = 7  // clientul cere sincronizarea
	W4         = 8  // primarul cere replicilor sa isi actualizeze copia
	W5         = 9  // replica confirma actualizarea (ACK)
	SyncDone   = 10 // sincronizarea s-a terminat
)

const clientID = -1

type Message struct {
	SenderID int
	Type     int
	Value    int
}

type Node struct {
	id      int
	x       int // replica locala
	primary int // id-ul primary-ului curent, din perspectiva nodul (initial 0)
	inbox   chan Message
	client  chan Message // raspunsurile catre client
	nodes   []*Node      // toate nodurile din sistem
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

// BecomePrimary preia obiectul x si rolul de la primarul curent, apoi anunta celelalte noduri
func (n *Node) BecomePrimary() {
	Send(Message{n.id, MoveReq, 0}, n.nodes[n.primary])

	// operatiile sunt secventiale, deci urmatorul mesaj este sigur W2
	n.x = (<-n.inbox).Value
	n.primary = n.id

	// se trimite doar identitatea primary-ului, nu si valoarea lui x
	n.Broadcast(Message{n.id, NewPrimary, 0})
}

// Propagate trimite valoarea curenta replicilor si asteapta ACK de la fiecare
func (n *Node) Propagate() {
	n.Broadcast(Message{n.id, W4, n.x})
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
			if n.id != n.primary {
				n.BecomePrimary()
			}
			// scriere locala, replicile raman neactualizate pana la SYNC
			n.x = msg.Value
			n.client <- Message{n.id, W3, n.x}
		case MoveReq: // doar pe vechiul primar
			n.primary = msg.SenderID
			Send(Message{n.id, W2, n.x}, n.nodes[msg.SenderID])
		case NewPrimary:
			n.primary = msg.SenderID
		case Sync:
			if n.id != n.primary {
				Send(msg, n.nodes[n.primary]) // redirectionam cererea catre primary
			} else {
				n.Propagate()
				n.client <- Message{n.id, SyncDone, n.x}
			}
		case W4: // doar pe replici
			n.x = msg.Value
			Send(Message{n.id, W5, n.x}, n.nodes[msg.SenderID])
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
		// buffer de n pt ca primary-ul primeste cel mult n-1 ACK-uri deodata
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
		fmt.Scan(&op)
		if op == "R" || op == "W" {
			fmt.Scan(&id)
		}
		if op == "W" {
			fmt.Scan(&val)
		}

		if (op != "R" && op != "W" && op != "SYNC") || id < 0 || id >= n {
			fmt.Fprintln(os.Stderr, "operatie invalida:", op, id)
			os.Exit(1)
		}

		// clientul asteapta raspunsul (R2, W3 sau SyncDone) inainte de urmatoarea operatie
		switch op {
		case "R":
			Send(Message{clientID, R1, 0}, nodes[id])
			fmt.Println((<-client).Value)
		case "W":
			Send(Message{clientID, W1, val}, nodes[id])
			<-client
		case "SYNC":
			// clientul nu stie cine e primary, nodul 0 redirectioneaza cererea
			Send(Message{clientID, Sync, 0}, nodes[0])
			<-client
		}
	}

	// STOP

	for i := range nodes {
		close(nodes[i].inbox)
	}
	wg.Wait()
}