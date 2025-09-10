package main

import "fmt"

func main() {
	fmt.Println("--- ArrayQueue ---")
	var queue1 IQueue = NewArrayQueue()
	testQueue(queue1)

	fmt.Println("\n--- LinkedListQueue ---")
	var queue2 IQueue = NewLinkedListQueue()
	testQueue(queue2)
}

func testQueue(q IQueue) {
	fmt.Printf("A fila está vazia? %t\n", q.IsEmpty())

	fmt.Println("Enfileirando 10, 20, 30...")
	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)

	fmt.Printf("Tamanho da fila: %d\n", q.Size())
	fmt.Printf("A fila está vazia? %t\n", q.IsEmpty())

	frontVal, err := q.Front()
	if err == nil {
		fmt.Printf("Valor na frente (Front): %d\n", frontVal)
	}

	deqVal, err := q.Dequeue()
	if err == nil {
		fmt.Printf("Valor removido (Dequeue): %d\n", deqVal)
	}
	fmt.Printf("Tamanho da fila após Dequeue: %d\n", q.Size())

	frontVal, _ = q.Front()
	fmt.Printf("Novo valor na frente (Front): %d\n", frontVal)

	q.Dequeue()
	q.Dequeue()

	fmt.Printf("Tamanho final da fila: %d\n", q.Size())
	_, err = q.Dequeue()
	if err != nil {
		fmt.Printf("Erro ao tentar remover da fila vazia: %v\n", err)
	}
}