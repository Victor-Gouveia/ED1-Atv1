package main

//implementa a interface IQueue usando um ArrayList
type ArrayQueue struct {
	list *ArrayList
}

//cria uma nova fila baseada em array
func NewArrayQueue() *ArrayQueue {
	return &ArrayQueue{
		list: NewArrayList(10), //Capacidade inicial
	}
}

//Enqueue adiciona um elemento ao final da fila
func (q *ArrayQueue) Enqueue(value int) {
	q.list.Add(value)
}

//Dequeue remove e retorna o elemento do início da fila
func (q *ArrayQueue) Dequeue() (int, error) {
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
func (q *ArrayQueue) Front() (int, error) {
	if q.IsEmpty() {
		return 0, ErrQueueIsEmpty
	}
	return q.list.Get(0)
}

//IsEmpty verifica se a fila está vazia
func (q *ArrayQueue) IsEmpty() bool {
	return q.list.Size() == 0
}

//Size retorna o número de elementos na fila
func (q *ArrayQueue) Size() int {
	return q.list.Size()
}