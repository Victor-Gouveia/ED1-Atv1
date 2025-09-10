package main

import "fmt"

func main() {
	fmt.Println("--- ArrayList ---")
	var list1 IList = NewArrayList(5)
	testList(list1)

	fmt.Println("\n--- LinkedList ---")
	var list2 IList = NewLinkedList()
	testList(list2)

	fmt.Println("\n--- DoublyLinkedList ---")
	var list3 IList = NewDoublyLinkedList()
	testList(list3)
}

func testList(l IList) {
	l.Print()
	l.Add(10)
	l.Add(20)
	l.Add(30)
	l.Print()

	l.AddOnIndex(5, 0)
	l.Print()
	l.AddOnIndex(25, 3)
	l.Print()

	val, err := l.Get(2)
	if err == nil {
		fmt.Printf("Valor no indice 2: %d\n", val)
	}

	l.Set(99, 2)
	l.Print()

	l.RemoveOnIndex(1)
	l.Print()

	fmt.Printf("Tamanho final da lista: %d\n", l.Size())
}