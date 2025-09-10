package main

//implementa a interface IQueue usando uma DoublyLinkedList
type LinkedListQueue struct {
	list *DoublyLinkedList
}

//cria uma nova fila baseada em lista duplamente encadeada
func NewLinkedListQueue() *LinkedListQueue {
	return &LinkedListQueue{
		list: NewDoublyLinkedList(),
	}
}

// Enqueue adiciona um elemento ao final da fila.
func (q *LinkedListQueue) Enqueue(value int) {
	q.list.Add(value)
}

//Dequeue remove e retorna o elemento do início da fila.
func (q *LinkedListQueue) Dequeue() (int, error) {
	if q.IsEmpty() {
		return 0, ErrQueueIsEmpty
	}
	//pega o primeiro elemento
	value, _ := q.list.Get(0)
	//remove o primeiro elemento
	q.list.RemoveOnIndex(0)

	return value, nil
}

//Front retorna o elemento do início da fila sem removê-lo
func (q *LinkedListQueue) Front() (int, error) {
	if q.IsEmpty() {
		return 0, ErrQueueIsEmpty
	}
	return q.list.Get(0)
}

//IsEmpty verifica se a fila está vazia
func (q *LinkedListQueue) IsEmpty() bool {
	return q.list.Size() == 0
}

//Size retorna o número de elementos na fila
func (q *LinkedListQueue) Size() int {
	return q.list.Size()
}