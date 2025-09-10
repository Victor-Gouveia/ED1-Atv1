package main

import "fmt"

type IList interface {
	Add(value int)
	AddOnIndex(value int, index int) error
	RemoveOnIndex(index int) error
	Get(index int) (int, error)
	Set(value int, index int) error
	Size() int
	Print() // adicionado apra debug
}

// Funcoes de erro reutilizaveis
var (
	ErrInvalidIndex = func(index, size int) error {
		return fmt.Errorf("indice invalido: %d. O indice deve estar entre 0 e %d", index, size)
	}
	ErrIndexOutOfBounds = func(index, size int) error {
		return fmt.Errorf("indice fora dos limites: %d. O indice deve estar entre 0 e %d", index, size-1)
	}
)
