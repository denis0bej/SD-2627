package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"sync"
)

// Message reprezinta un mesaj transmis intre noduri in Runda 1 sau 2
type Message struct {
	SenderID int
	Round    int // 1 pentru starea curenta , 2 pentru valoarea Tie
	Value    int // 0 sau 1
}

type Node struct {
	id          int
	x           int // starea curenta x_i(t)
	s           int
	n           int  // numarul de noduri din sistem
	isByzantine bool // comportamentul la iteratia curenta
	inbox       chan Message
	targets     []*Node
	majority    int // Majority(t)
	mult        int // frecventa lui Majority(t)
}

func Send(msg Message, target *Node) {
	target.inbox <- msg
}

func (n *Node) Recv() Message {
	return <-n.inbox
}

func (n *Node) Broadcast(msg Message) {
	for _, t := range n.targets {
		Send(msg, t)
	}
}

// Runda 1 nodul malitios trimite opusul starii sale
func (n *Node) MaliciousBcastState() {
	n.Broadcast(Message{n.id, 1, 1 - n.x})
}

// Runda 2 liderul malitios trimite valori aleatorii, diferite de la un nod la altul
func (n *Node) MaliciousBcastTie() {
	for _, t := range n.targets {
		Send(Message{n.id, 2, rand.IntN(2)}, t)
	}
}

// Runda 1 a
func (n *Node) SendState() {
	if n.isByzantine {
		n.MaliciousBcastState()
	} else {
		n.Broadcast(Message{n.id, 1, n.x})
	}
}

// Runda 1 b c
func (n *Node) RecvStates() {
	count := [2]int{}
	count[n.x] += 1 // votul propriu
	for range n.targets {
		msg := n.Recv()
		count[msg.Value] += 1
	}

	n.majority = 0
	if count[1] >= n.n/2+1 {
		n.majority = 1
	}
	n.mult = count[n.majority]
}

// Runda 2 a, doar pentru lider
func (n *Node) SendTie() {
	if n.isByzantine {
		n.MaliciousBcastTie()
	} else {
		n.Broadcast(Message{n.id, 2, n.majority})
	}
}

// Runda 2 a b
func (n *Node) UpdateState(t int) {
	tie := n.majority // liderul isi stie deja valoarea
	if n.id != t {
		tie = n.Recv().Value
	}

	if n.mult > n.n/2+n.s {
		n.x = n.majority
	} else {
		n.x = tie
	}
}

// RunAll executa f in paralel pe toate nodurile si asteapta sa termine toate
func RunAll(nodes []Node, f func(n *Node)) {
	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f(&nodes[i])
		}()
	}
	wg.Wait()
}

func main() {
	var n, s int
	fmt.Scan(&n, &s)

	// n >= s + 2 ca sa existe cate un lider pentru fiecare faza
	if s < 0 || n <= 4*s || n < s+2 {
		fmt.Fprintln(os.Stderr, "input invalid: trebuie s >= 0, n > 4s si n >= s + 2")
		os.Exit(1)
	}

	// INIT

	nodes := make([]Node, n)
	byzantines := make([]bool, n)

	{
		nr_byz := 0
		for nr_byz < s {
			victim := rand.IntN(n)

			if byzantines[victim] {
				continue
			}
			byzantines[victim] = true
			nr_byz += 1
		}
	}

	for i := range nodes {
		// buffer de n pt ca un nod primeste cel mult n-1 mesaje pe runda
		nodes[i].id, nodes[i].s, nodes[i].n, nodes[i].isByzantine, nodes[i].inbox = i, s, n, byzantines[i], make(chan Message, n)
		nodes[i].targets = make([]*Node, 0)
		for j := range nodes {
			if j == i {
				continue
			}
			nodes[i].targets = append(nodes[i].targets, &nodes[j])
		}
		fmt.Scan(&nodes[i].x)
	}

	// ALGORITM

	for t := range s + 2 {

		// RUNDA 1

		RunAll(nodes, func(n *Node) { n.SendState() })
		RunAll(nodes, func(n *Node) { n.RecvStates() })

		// RUNDA 2

		nodes[t].SendTie()
		RunAll(nodes, func(n *Node) { n.UpdateState(t) })
	}

	// OUTPUT valoarea primului nod non-bizantin (toate nodurile non-bizantine au aceasi valoare)

	for i := range nodes {
		if !nodes[i].isByzantine {
			fmt.Println(nodes[i].x)
			break
		}
	}
}