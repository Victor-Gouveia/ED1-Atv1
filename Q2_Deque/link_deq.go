package main

//implementa a interface IDeque usando uma DoublyLinkedList
type LinkedListDeque struct {
	list *DoublyLinkedList
}

//cria um novo deque baseado em lista duplamente encadeada
func NewLinkedListDeque() *LinkedListDeque {
	return &LinkedListDeque{
		list: NewDoublyLinkedList(),
	}
}

//EnqueueFront adiciona um elemento no início do deque
func (d *LinkedListDeque) EnqueueFront(value int) {
	d.list.AddOnIndex(value, 0)
}

//EnqueueRear adiciona um elemento no final do deque
func (d *LinkedListDeque) EnqueueRear(value int) {
	d.list.Add(value)
}

//DequeueFront remove e retorna o elemento do início do deque
func (d *LinkedListDeque) DequeueFront() (int, error) {
	if d.IsEmpty() {
		return 0, ErrDequeIsEmpty
	}
	value, _ := d.list.Get(0)
	d.list.RemoveOnIndex(0)
	return value, nil
}

//DequeueRear remove e retorna o elemento do final do deque
func (d *LinkedListDeque) DequeueRear() (int, error) {
	if d.IsEmpty() {
		return 0, ErrDequeIsEmpty
	}
	lastIndex := d.list.Size() - 1
	value, _ := d.list.Get(lastIndex)
	d.list.RemoveOnIndex(lastIndex)
	return value, nil
}

//Front retorna o elemento do início sem removê-lo
func (d *LinkedListDeque) Front() (int, error) {
	if d.IsEmpty() {
		return 0, ErrDequeIsEmpty
	}
	return d.list.Get(0)
}

//Rear retorna o elemento do final sem removê-lo
func (d *LinkedListDeque) Rear() (int, error) {
	if d.IsEmpty() {
		return 0, ErrDequeIsEmpty
	}
	return d.list.Get(d.list.Size() - 1)
}

//IsEmpty verifica se o deque está vazio
func (d *LinkedListDeque) IsEmpty() bool {
	return d.list.Size() == 0
}

//Size retorna o número de elementos no deque
func (d *LinkedListDeque) Size() int {
	return d.list.Size()
}