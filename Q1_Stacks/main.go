package main

import "fmt"

func main() {
	fmt.Println("--- ArrayStack ---")
	var stack1 IStack = NewArrayStack()
	testStack(stack1)

	fmt.Println("\n--- LinkedListStack ---")
	var stack2 IStack = NewLinkedListStack()
	testStack(stack2)
}

func testStack(s IStack) {
	fmt.Printf("A pilha está vazia? %t\n", s.IsEmpty())

	fmt.Println("Empilhando 10, 20, 30...")
	s.Push(10)
	s.Push(20)
	s.Push(30)

	fmt.Printf("Tamanho da pilha: %d\n", s.Size())
	fmt.Printf("A pilha está vazia? %t\n", s.IsEmpty())

	peekVal, err := s.Peek()
	if err == nil {
		fmt.Printf("Valor no topo (Peek): %d\n", peekVal)
	}

	popVal, err := s.Pop()
	if err == nil {
		fmt.Printf("Valor removido (Pop): %d\n", popVal)
	}
	fmt.Printf("Tamanho da pilha após Pop: %d\n", s.Size())

	peekVal, _ = s.Peek()
	fmt.Printf("Novo valor no topo (Peek): %d\n", peekVal)

	s.Pop()
	s.Pop()

	fmt.Printf("Tamanho final da pilha: %d\n", s.Size())
	_, err = s.Pop()
	if err != nil {
		fmt.Printf("Erro ao tentar remover da pilha vazia: %v\n", err)
	}
}