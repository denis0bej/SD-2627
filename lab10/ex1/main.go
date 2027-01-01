package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
)

// Starile unui nod
const (
	S = 0 // susceptibil
	I = 1 // infectat
)

// Tipuri de mesaje
const (
	Start = 0 // nodurile infectate dau Push
	Push  = 1 // mesaj de infectare
	End   = 2
)

type Message struct {
	SenderID int
	Type     int
}

type Node struct {
	id        int
	state     int
	received  bool // a primit Push in runda curenta
	inbox     chan Message
	neighbors []*Node
	replies   chan int // raspunsurile catre main
}

func Send(msg Message, target *Node) {
	target.inbox <- msg
}

// Alege aleator un vecin si intoarce numarul de mesaje trimise (0 sau 1)
func (n *Node) SendPush() int {
	if n.state != I {
		return 0
	}
	target := n.neighbors[rand.IntN(len(n.neighbors))]
	Send(Message{n.id, Push}, target)
	return 1
}

// Infecteaza nodul daca a primit Push in runda curenta
func (n *Node) UpdateState() {
	if n.received {
		n.state = I
	}
	n.received = false
}

func (n *Node) Run(wg *sync.WaitGroup) {
	defer wg.Done()

	for msg := range n.inbox {
		switch msg.Type {
		case Start:
			n.replies <- n.SendPush()
		case Push:
			n.received = true // starea se schimba doar la finalul rundei
		case End:
			n.UpdateState()
			n.replies <- n.state
		}
	}
}

// Trimite un mesaj tuturor nodurilor, asteapta raspunsurile si intoarce suma lor
func RequestAll(nodes []*Node, msgType int, replies chan int) int {
	for _, n := range nodes {
		Send(Message{-1, msgType}, n)
	}
	sum := 0
	for range nodes {
		sum += <-replies
	}
	return sum
}

func main() {
	var n, m, s int
	fmt.Scan(&n, &m, &s)

	// INIT

	replies := make(chan int)
	nodes := make([]*Node, n)
	for i := range nodes {
		// buffer de n+1 pt ca un nod primeste cel mult n-1 Push-uri, un Start si un End pe runda
		nodes[i] = &Node{id: i, state: S, inbox: make(chan Message, n+1), replies: replies}
	}
	nodes[s].state = I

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

	rounds, messages := 0, 0
	infected := 1
	for infected < n {
		messages += RequestAll(nodes, Start, replies)
		infected = RequestAll(nodes, End, replies) // suma starilor = numarul de noduri infectate
		rounds += 1
	}

	// OUTPUT

	fmt.Println(rounds)
	fmt.Println(messages)

	// STOP

	for i := range nodes {
		close(nodes[i].inbox)
	}
	wg.Wait()
}