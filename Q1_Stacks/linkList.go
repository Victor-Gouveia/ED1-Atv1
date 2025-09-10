package main

import (
	"fmt"
)

//sNode = noh simples
type sNode struct {
	value int
	next  *sNode
}

//definicao da lista encadeada
type LinkedList struct {
	head *sNode
	size int
}

//cria nova instancia de LinkedList
func NewLinkedList() *LinkedList {
	return &LinkedList{
		head: nil,
		size: 0,
	}
}

//retorna tamalho da lista
func (l *LinkedList) Size() int {
	return l.size
}

//adiciona elemento no final da lista
func (l *LinkedList) Add(value int) {
	newNode := &sNode{value: value, next: nil}
	if l.head == nil {
		l.head = newNode
	} else {
		current := l.head
		for current.next != nil {
			current = current.next
		}
		current.next = newNode
	}
	l.size++
}

//adiciona elemento no index
func (l *LinkedList) AddOnIndex(value int, index int) error {
	if index < 0 || index > l.size {
		return ErrInvalidIndex(index, l.size)
	}

	newNode := &sNode{value: value}
	if index == 0 {
		newNode.next = l.head
		l.head = newNode
	} else {
		prev := l.head
		for i := 0; i < index-1; i++ {
			prev = prev.next
		}
		newNode.next = prev.next
		prev.next = newNode
	}
	l.size++
	return nil
}

//remove elemento em index
func (l *LinkedList) RemoveOnIndex(index int) error {
	if index < 0 || index >= l.size {
		return ErrIndexOutOfBounds(index, l.size)
	}

	if index == 0 {
		l.head = l.head.next
	} else {
		prev := l.head
		for i := 0; i < index-1; i++ {
			prev = prev.next
		}
		prev.next = prev.next.next
	}
	l.size--
	return nil
}

//retorna valor no index
func (l *LinkedList) Get(index int) (int, error) {
	if index < 0 || index >= l.size {
		return 0, ErrIndexOutOfBounds(index, l.size)
	}

	current := l.head
	for i := 0; i < index; i++ {
		current = current.next
	}
	return current.value, nil
}

//atualiza o valor no index
func (l *LinkedList) Set(value int, index int) error {
	if index < 0 || index >= l.size {
		return ErrIndexOutOfBounds(index, l.size)
	}

	current := l.head
	for i := 0; i < index; i++ {
		current = current.next
	}
	current.value = value
	return nil
}

//exibe no console
func (l *LinkedList) Print() {
	if l.head == nil {
		fmt.Println("LinkedList (Size: 0): []")
		return
	}
	fmt.Printf("LinkedList (Size: %d): [", l.size)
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