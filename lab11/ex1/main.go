package main

import (
	"fmt"
	"math"
	"sync"
)

type Message struct {
	Degree int       // gradul nodului, trimis o singura data, la inceput
	X      []float64 // estimarea x_i(t)
}

type Node struct {
	a   []float64 // linia a_i din matricea A
	b   float64   // termenul liber b_i
	x   []float64 // estimarea curenta x_i(t)
	w   []float64 // ponderile w_ij in ordinea vecinilor
	wii float64
	in  []chan Message // cate un canal de la fiecare vecin
	out []chan Message // cate un canal la fiecare vecin
}

func (n *Node) Broadcast(msg Message) {
	for _, ch := range n.out {
		ch <- msg
	}
}

// Afla gradele vecinilor si calculeaza ponderile
func (n *Node) ComputeWeights() {
	degree := len(n.out)
	n.Broadcast(Message{Degree: degree})

	n.wii = 1
	for _, ch := range n.in {
		msg := <-ch
		w := 1 / float64(1+max(degree, msg.Degree))
		n.w = append(n.w, w)
		n.wii -= w
	}
}

// Schimb de estimari cu vecinii si intoarce media ponderata z_i(t)
func (n *Node) Consensus() []float64 {
	n.Broadcast(Message{X: n.x})

	z := make([]float64, len(n.x)) // vector nou, pt ca vecinii inca il pot citi pe cel trimis
	for k := range z {
		z[k] = n.wii * n.x[k]
	}
	for j, ch := range n.in {
		msg := <-ch // asteptam estimarea vecinului j din iteratia curenta
		for k := range z {
			z[k] += n.w[j] * msg.X[k]
		}
	}
	return z
}

// Proiecteaza z pe hiperplanul nodului
func (n *Node) Project(z []float64) []float64 {
	norm := dot(n.a, n.a)
	if norm == 0 {
		return z // ecuatia 0 = 0, orice punct este solutie
	}
	c := (dot(n.a, z) - n.b) / norm
	for k := range z {
		z[k] -= c * n.a[k]
	}
	return z
}

// Executa cele T iteratii ale algoritmului
func (n *Node) Run(T int, wg *sync.WaitGroup) {
	defer wg.Done()

	n.ComputeWeights()
	for range T {
		z := n.Consensus()
		n.x = n.Project(z)
	}
}

// calculeaza produsul scalar
func dot(u, v []float64) float64 {
	sum := 0.0
	for k := range u {
		sum += u[k] * v[k]
	}
	return sum
}

func main() {
	var m, n, e, T int
	fmt.Scan(&m, &n, &e, &T)

	// INIT

	nodes := make([]*Node, m)
	for i := range nodes {
		nodes[i] = &Node{a: make([]float64, n), x: make([]float64, n)}
		for k := range n {
			fmt.Scan(&nodes[i].a[k])
		}
		fmt.Scan(&nodes[i].b)
	}

	for range e {
		var u, v int
		fmt.Scan(&u, &v)

		// cate un canal pentru fiecare sens, cu buffer de 1 ca nodurile sa poata trimite inainte sa citeasca
		uv, vu := make(chan Message, 1), make(chan Message, 1)
		nodes[u].out = append(nodes[u].out, uv)
		nodes[v].in = append(nodes[v].in, uv)
		nodes[v].out = append(nodes[v].out, vu)
		nodes[u].in = append(nodes[u].in, vu)
	}

	// ALGORITM

	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go nodes[i].Run(T, &wg)
	}
	wg.Wait()

	// OUTPUT

	for i := range nodes {
		for k, x := range nodes[i].x {
			if math.Abs(x) < 0.00005 {
				x = 0 // evitam afisarea "-0.0000"
			}
			if k > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", x)
		}
		fmt.Println()
	}
}