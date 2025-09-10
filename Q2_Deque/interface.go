package main

import "fmt"

type IDeque interface {
	EnqueueFront(value int)
	EnqueueRear(value int)
	DequeueFront() (int, error)
	DequeueRear() (int, error)
	Front() (int, error)
	Rear() (int, error)
	IsEmpty() bool
	Size() int
}

//Funcao de erro reutilizavel
var (
	ErrDequeIsEmpty = fmt.Errorf("operação inválida: o deque está vazio")
)