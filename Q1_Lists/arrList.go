package main

import (
	"fmt"
)

//definicao do array para uso
type ArrayList struct {
	elements []int
	size     int
}

//NewArrayList cria e retorna uma nova instancia de ArrayList
func NewArrayList(initialCapacity int) *ArrayList {
	if initialCapacity <= 0 {
		initialCapacity = 5 //capacidade padrao para evitar array <= 0
	}
	return &ArrayList{
		elements: make([]int, initialCapacity),
		size:     0,
	}
}

//retorna tamanho da lista
func (l *ArrayList) Size() int {
	return l.size
}

//retorna elemento no indice index
func (l *ArrayList) Get(index int) (int, error) {
	if index >= 0 && index < l.size {
		return l.elements[index], nil
	}
	return 0, ErrIndexOutOfBounds(index, l.size)
}

//dobra a capacidade do vetor, para caso seja necessario
func (l *ArrayList) doubleV() {
	newCapacity := len(l.elements) * 2
	newElements := make([]int, newCapacity)
	for i := 0; i < l.size; i++ {
		newElements[i] = l.elements[i]
	}
	l.elements = newElements
}

//adiciona ao final da lista
func (l *ArrayList) Add(value int) {
	if l.size == len(l.elements) {
		l.doubleV()
	}
	l.elements[l.size] = value
	l.size++
}

//adiciona em um index e desloca o resto
func (l *ArrayList) AddOnIndex(value int, index int) error {
	if index < 0 || index > l.size {
		return ErrInvalidIndex(index, l.size)
	}

	if l.size == len(l.elements) { //testa se precisa aumentar array
		l.doubleV()
	}

	//desloca elementos
	for i := l.size; i > index; i-- {
		l.elements[i] = l.elements[i-1]
	}

	l.elements[index] = value
	l.size++
	return nil
}

//remove no index dado e desloca o resto para a esquerda
func (l *ArrayList) RemoveOnIndex(index int) error {
	if index < 0 || index >= l.size {
		return ErrIndexOutOfBounds(index, l.size)
	}

	//desloca elementos
	for i := index; i < l.size-1; i++ {
		l.elements[i] = l.elements[i+1]
	}

	l.size--
	l.elements[l.size] = 0 //limpa a ultima posicao
	return nil
}

//atualiza valor no index
func (l *ArrayList) Set(value int, index int) error {
	if index >= 0 && index < l.size {
		l.elements[index] = value
		return nil
	}
	return ErrIndexOutOfBounds(index, l.size)
}

//exibe no console
func (l *ArrayList) Print() {
	fmt.Printf("ArrayList (Size: %d, Capacity: %d): [", l.size, len(l.elements))
	for i := 0; i < l.size; i++ {
		fmt.Print(l.elements[i])
		if i < l.size-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}