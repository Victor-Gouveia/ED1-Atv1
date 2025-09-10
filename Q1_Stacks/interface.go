package main

import "fmt"

type IStack interface {
	Push(value int)
	Pop() (int, error)
	Peek() (int, error)
	IsEmpty() bool
	Size() int
}

// Funcao de erro reutilizavel
var (
	ErrStackIsEmpty = fmt.Errorf("operação inválida: a pilha está vazia")
)