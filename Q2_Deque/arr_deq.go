package main

//implementa a interface IDeque usando um ArrayList
type ArrayDeque struct {
	list *ArrayList
}

//cria um novo deque baseado em array
func NewArrayDeque() *ArrayDeque {
	return &ArrayDeque{
		list: NewArrayList(10),
	}
}

//EnqueueFront adiciona um elemento no início do deque.
func (d *ArrayDeque) EnqueueFront(value int) {
	d.list.AddOnIndex(value, 0)
}

//EnqueueRear adiciona um elemento no final do deque.
func (d *ArrayDeque) EnqueueRear(value int) {
	d.list.Add(value)
}

//DequeueFront remove e retorna o elemento do início do deque
func (d *ArrayDeque) DequeueFront() (int, error) {
	if d.IsEmpty() {
		return 0, ErrDequeIsEmpty
	}
	value, _ := d.list.Get(0)
	d.list.RemoveOnIndex(0)
	return value, nil
}

//DequeueRear remove e retorna o elemento do final do deque
func (d *ArrayDeque) DequeueRear() (int, error) {
	if d.IsEmpty() {
		return 0, ErrDequeIsEmpty
	}
	lastIndex := d.list.Size() - 1
	value, _ := d.list.Get(lastIndex)
	d.list.RemoveOnIndex(lastIndex)
	return value, nil
}

//Front retorna o elemento do início sem removê-lo
func (d *ArrayDeque) Front() (int, error) {
	if d.IsEmpty() {
		return 0, ErrDequeIsEmpty
	}
	return d.list.Get(0)
}

//Rear retorna o elemento do final sem removê-lo
func (d *ArrayDeque) Rear() (int, error) {
	if d.IsEmpty() {
		return 0, ErrDequeIsEmpty
	}
	return d.list.Get(d.list.Size() - 1)
}

//IsEmpty verifica se o deque está vazio
func (d *ArrayDeque) IsEmpty() bool {
	return d.list.Size() == 0
}

//Size retorna o número de elementos no deque
func (d *ArrayDeque) Size() int {
	return d.list.Size()
}