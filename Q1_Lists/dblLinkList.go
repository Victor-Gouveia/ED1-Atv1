package main

import (
	"fmt"
)

//dNode = noh ligado duplamente
type dNode struct {
	value int
	prev  *dNode
	next  *dNode
}

//implementa a lista duplamente encadeada
type DoublyLinkedList struct {
	head *dNode
	tail *dNode
	size int
}

//cria nova instancia de DoublyLinkedList
func NewDoublyLinkedList() *DoublyLinkedList {
	return &DoublyLinkedList{
		head: nil,
		tail: nil,
		size: 0,
	}
}

//retorna tamanho da lista
func (l *DoublyLinkedList) Size() int {
	return l.size
}

//adiciona ao final da lista
func (l *DoublyLinkedList) Add(value int) {
	newNode := &dNode{value: value}
	if l.head == nil {
		l.head = newNode
		l.tail = newNode
	} else {
		l.tail.next = newNode
		newNode.prev = l.tail
		l.tail = newNode
	}
	l.size++
}

//funcao que otimiza busca por um noh
func (l *DoublyLinkedList) getNodeAt(index int) *dNode {
	if index < l.size/2 {
		//busca a partir do inicio
		current := l.head
		for i := 0; i < index; i++ {
			current = current.next
		}
		return current
	}
	//busca a partir do fim
	current := l.tail
	for i := l.size - 1; i > index; i-- {
		current = current.prev
	}
	return current
}

//adiciona ao index dado
func (l *DoublyLinkedList) AddOnIndex(value int, index int) error {
	if index < 0 || index > l.size {
		return ErrInvalidIndex(index, l.size)
	}

	if index == l.size { //indere no final
		l.Add(value)
		return nil
	}

	newNode := &dNode{value: value}
	if index == 0 { //insere no comeco
		newNode.next = l.head
		l.head.prev = newNode
		l.head = newNode
	} else { //demais casos
		current := l.getNodeAt(index)
		prevNode := current.prev

		prevNode.next = newNode
		newNode.prev = prevNode

		newNode.next = current
		current.prev = newNode
	}
	l.size++
	return nil
}

//remove elemento no index
func (l *DoublyLinkedList) RemoveOnIndex(index int) error {
	if index < 0 || index >= l.size {
		return ErrIndexOutOfBounds(index, l.size)
	}

	if l.size == 1 { //lita com um elemento, remove apenas ele
		l.head = nil
		l.tail = nil
	} else if index == 0 { //remove no comeco
		l.head = l.head.next
		l.head.prev = nil
	} else if index == l.size-1 { //remove no final
		l.tail = l.tail.prev
		l.tail.next = nil
	} else { //demais casos
		nodeToRemove := l.getNodeAt(index)
		nodeToRemove.prev.next = nodeToRemove.next
		nodeToRemove.next.prev = nodeToRemove.prev
	}

	l.size--
	return nil
}

//retorna valor no indice
func (l *DoublyLinkedList) Get(index int) (int, error) {
	if index < 0 || index >= l.size {
		return 0, ErrIndexOutOfBounds(index, l.size)
	}
	node := l.getNodeAt(index)
	return node.value, nil
}

//atualiza valor no index
func (l *DoublyLinkedList) Set(value int, index int) error {
	if index < 0 || index >= l.size {
		return ErrIndexOutOfBounds(index, l.size)
	}
	node := l.getNodeAt(index)
	node.value = value
	return nil
}

//exibe no console
func (l *DoublyLinkedList) Print() {
	if l.head == nil {
		fmt.Println("DoublyLinkedList (Size: 0): []")
		return
	}
	fmt.Printf("DoublyLinkedList (Size: %d): [", l.size)
	aux := l.head
	for aux != nil {
		fmt.Print(aux.value)
		if aux.next != nil {
			fmt.Print(", ")
		}
		aux = aux.next
	}
	fmt.Println("]")
}