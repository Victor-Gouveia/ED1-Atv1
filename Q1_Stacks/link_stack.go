package main

//implementa a interface IStack usando uma LinkedList
type LinkedListStack struct {
	list *LinkedList
}

//cria uma nova pilha baseada em lista encadeada
func NewLinkedListStack() *LinkedListStack {
	return &LinkedListStack{
		list: NewLinkedList(),
	}
}

//Push adiciona um elemento ao topo da pilha
func (s *LinkedListStack) Push(value int) {
	s.list.AddOnIndex(value, 0)
}

//Pop remove e retorna o elemento do topo da pilha
func (s *LinkedListStack) Pop() (int, error) {
	if s.IsEmpty() {
		return 0, ErrStackIsEmpty
	}
	//pega o primeiro elemento
	value, _ := s.list.Get(0)
	//remove o primeiro elemento
	s.list.RemoveOnIndex(0)

	return value, nil
}

//Peek retorna o elemento do topo da pilha sem removê-lo
func (s *LinkedListStack) Peek() (int, error) {
	if s.IsEmpty() {
		return 0, ErrStackIsEmpty
	}
	//apenas retorna o primeiro elemento
	return s.list.Get(0)
}

//IsEmpty verifica se a pilha está vazia
func (s *LinkedListStack) IsEmpty() bool {
	return s.list.Size() == 0
}

//Size retorna o número de elementos na pilha
func (s *LinkedListStack) Size() int {
	return s.list.Size()
}