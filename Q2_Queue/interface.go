package main

import "fmt"

type IQueue interface {
	Enqueue(value int)
	Dequeue() (int, error)
	Front() (int, error)
	IsEmpty() bool
	Size() int
}

//Funcao de erro reutilizavel
var (
	ErrQueueIsEmpty = fmt.Errorf("operação inválida: a fila está vazia")
)