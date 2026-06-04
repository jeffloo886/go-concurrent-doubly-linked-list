package main

import (
	"sync"
	"sync/atomic"
)

// MutexList 使用普通互斥锁的双向链表
// 适用场景：简单场景，低并发
// 优点：实现简单，不会死锁
// 缺点：所有操作完全串行化，性能最差
type MutexList struct {
	head  *Node
	tail  *Node
	size  int64
	mutex sync.Mutex
}

func NewMutexList() *MutexList {
	return &MutexList{}
}

func (l *MutexList) PushBack(value int) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	newNode := &Node{Value: value}
	
	if l.tail == nil {
		l.head = newNode
		l.tail = newNode
	} else {
		l.tail.Next = newNode
		newNode.Prev = l.tail
		l.tail = newNode
	}
	
	atomic.AddInt64(&l.size, 1)
}

func (l *MutexList) PushFront(value int) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	newNode := &Node{Value: value}
	
	if l.head == nil {
		l.head = newNode
		l.tail = newNode
	} else {
		newNode.Next = l.head
		l.head.Prev = newNode
		l.head = newNode
	}
	
	atomic.AddInt64(&l.size, 1)
}

func (l *MutexList) PopFront() (int, bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.head == nil {
		return 0, false
	}

	value := l.head.Value
	l.head = l.head.Next
	if l.head == nil {
		l.tail = nil
	} else {
		l.head.Prev = nil
	}
	
	atomic.AddInt64(&l.size, -1)
	return value, true
}

func (l *MutexList) PopBack() (int, bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.tail == nil {
		return 0, false
	}

	value := l.tail.Value
	l.tail = l.tail.Prev
	if l.tail == nil {
		l.head = nil
	} else {
		l.tail.Next = nil
	}
	
	atomic.AddInt64(&l.size, -1)
	return value, true
}

func (l *MutexList) Find(value int) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	current := l.head
	for current != nil {
		if current.Value == value {
			return true
		}
		current = current.Next
	}
	return false
}

func (l *MutexList) Delete(value int) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	current := l.head
	for current != nil {
		if current.Value == value {
			if current.Prev != nil {
				current.Prev.Next = current.Next
			} else {
				l.head = current.Next
			}
			
			if current.Next != nil {
				current.Next.Prev = current.Prev
			} else {
				l.tail = current.Prev
			}
			
			atomic.AddInt64(&l.size, -1)
			return true
		}
		current = current.Next
	}
	return false
}

func (l *MutexList) Size() int64 {
	return atomic.LoadInt64(&l.size)
}

func (l *MutexList) ToSlice() []int {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	result := make([]int, 0, l.size)
	current := l.head
	for current != nil {
		result = append(result, current.Value)
		current = current.Next
	}
	return result
}

func (l *MutexList) Clear() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	
	l.head = nil
	l.tail = nil
	atomic.StoreInt64(&l.size, 0)
}
