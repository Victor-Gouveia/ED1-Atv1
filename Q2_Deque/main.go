package main

import "fmt"

func main() {
	fmt.Println("--- ArrayDeque ---")
	var deque1 IDeque = NewArrayDeque()
	testDeque(deque1)

	fmt.Println("\n--- LinkedListDeque ---")
	var deque2 IDeque = NewLinkedListDeque()
	testDeque(deque2)
}

func testDeque(d IDeque) {
	fmt.Printf("O deque está vazio? %t\n", d.IsEmpty())

	fmt.Println("Enfileirando 10 na frente...")
	d.EnqueueFront(10)
	fmt.Println("Enfileirando 20 no final...")
	d.EnqueueRear(20)
	fmt.Println("Enfileirando 5 na frente...")
	d.EnqueueFront(5)
	fmt.Println("Enfileirando 30 no final...")
	d.EnqueueRear(30)

	fmt.Printf("Tamanho do deque: %d\n", d.Size())

	frontVal, _ := d.Front()
	rearVal, _ := d.Rear()
	fmt.Printf("Valor na frente: %d | Valor no final: %d\n", frontVal, rearVal)

	fmt.Println("Removendo da frente...")
	val, _ := d.DequeueFront()
	fmt.Printf("Valor removido: %d\n", val) // 5

	fmt.Println("Removendo do final...")
	val, _ = d.DequeueRear()
	fmt.Printf("Valor removido: %d\n", val) // 30

	frontVal, _ = d.Front()
	rearVal, _ = d.Rear()
	fmt.Printf("Novo valor na frente: %d | Novo valor no final: %d\n", frontVal, rearVal)

	fmt.Printf("Tamanho final do deque: %d\n", d.Size())
}
