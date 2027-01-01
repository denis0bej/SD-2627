package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
)

const epsilon = 0.0001

// Tipurile de mesaje
const (
	Start = 0 // main cere nodului sa inceapa un schimb
	Push  = 1 // nodul i isi trimite valoarea catre j
	Pull  = 2 // nodul j raspunde cu valoarea lui
	Read  = 3 // main cere valoarea nodului
)

type Message struct {
	SenderID int
	Type     int
	Value    float64
}

type Node struct {
	id        int
	x         float64 // starea curenta x_i(t)
	inbox     chan Message
	neighbors []*Node
	nodes     []*Node      // toate nodurile din sistem
	replies   chan float64 // raspunsurile catre main
}

func Send(msg Message, target *Node) {
	target.inbox <- msg
}

// Proceseaza mesajele primite de nod pana cand se inchide inbox-ul
func (n *Node) Run(wg *sync.WaitGroup) {
	defer wg.Done()

	for msg := range n.inbox {
		switch msg.Type {
		case Start:
			if len(n.neighbors) == 0 {
				n.replies <- n.x // nu are cu cine sa faca schimb
				continue
			}
			target := n.neighbors[rand.IntN(len(n.neighbors))]
			Send(Message{n.id, Push, n.x}, target)
		case Push:
			Send(Message{n.id, Pull, n.x}, n.nodes[msg.SenderID])
			n.x = (n.x + msg.Value) / 2
		case Pull:
			n.x = (n.x + msg.Value) / 2
			n.replies <- n.x // schimbul s-a terminat
		case Read:
			n.replies <- n.x
		}
	}
}

func main() {
	var n, m, k int
	fmt.Scan(&n, &m, &k)

	// INIT

	replies := make(chan float64)
	nodes := make([]*Node, n)
	for i := range nodes {
		nodes[i] = &Node{id: i, inbox: make(chan Message, n), nodes: nodes, replies: replies}
		fmt.Scan(&nodes[i].x)
	}

	for range m {
		var u, v int
		fmt.Scan(&u, &v)
		nodes[u].neighbors = append(nodes[u].neighbors, nodes[v])
		nodes[v].neighbors = append(nodes[v].neighbors, nodes[u])
	}

	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go nodes[i].Run(&wg)
	}

	// ALGORITM

	for range k {
		// alegem aleator nodul i apoi el isi alege aleator vecinul j
		i := rand.IntN(n)
		Send(Message{-1, Start, 0}, nodes[i])
		<-replies // asteptam sa se termine schimbul
	}

	// OUTPUT

	values := make([]float64, n)
	sum := 0.0
	for i := range nodes {
		Send(Message{-1, Read, 0}, nodes[i])
		values[i] = <-replies
		sum += values[i]
	}

	if slices.Max(values)-slices.Min(values) <= epsilon {
		fmt.Printf("Consens: %.4f\n", values[0])
	} else {
		for i, x := range values {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", x)
		}
		fmt.Println()
	}

	// STOP

	for i := range nodes {
		close(nodes[i].inbox)
	}
	wg.Wait()
}