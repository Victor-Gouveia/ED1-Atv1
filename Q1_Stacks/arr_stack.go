package main

//implementa a interface IStack usando um ArrayList
type ArrayStack struct {
	list *ArrayList
}

//cria uma nova pilha baseada em array
func NewArrayStack() *ArrayStack {
	return &ArrayStack{
		list: NewArrayList(10), //inicia com uma capacidade padrão de 10
	}
}

//push adiciona um elemento ao topo da pilha
func (s *ArrayStack) Push(value int) {
	s.list.Add(value)
}

//pop remove e retorna o elemento do topo da pilha
func (s *ArrayStack) Pop() (int, error) {
	if s.IsEmpty() {
		return 0, ErrStackIsEmpty
	}
	//pega o ultimo elemento
	lastIndex := s.list.Size() - 1
	value, _ := s.list.Get(lastIndex)
	//remove o ultimo elemento
	s.list.RemoveOnIndex(lastIndex)

	return value, nil
}

//peek retorna o elemento do topo da pilha sem removê-lo
func (s *ArrayStack) Peek() (int, error) {
	if s.IsEmpty() {
		return 0, ErrStackIsEmpty
	}
	//apenas retorna o ultimo elemento
	lastIndex := s.list.Size() - 1
	return s.list.Get(lastIndex)
}

//IsEmpty verifica se a pilha esta vazia
func (s *ArrayStack) IsEmpty() bool {
	return s.list.Size() == 0
}

//Size retorna o número de elementos na pilha
func (s *ArrayStack) Size() int {
	return s.list.Size()
}