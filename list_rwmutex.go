package main

import (
	"sync"
	"sync/atomic"
)

// Node 双向链表节点
type Node struct {
	Value int
	Prev  *Node
	Next  *Node
}

// RWMutexList 使用读写锁的双向链表
// 适用场景：读多写少
// 优点：读操作可以并发执行
// 缺点：写操作会阻塞所有读写操作
type RWMutexList struct {
	head  *Node
	tail  *Node
	size  int64
	mutex sync.RWMutex
}

func NewRWMutexList() *RWMutexList {
	return &RWMutexList{}
}

// PushBack 在尾部添加节点 O(1)
func (l *RWMutexList) PushBack(value int) {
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

// PushFront 在头部添加节点 O(1)
func (l *RWMutexList) PushFront(value int) {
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

// PopFront 从头部删除节点 O(1)
func (l *RWMutexList) PopFront() (int, bool) {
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

// PopBack 从尾部删除节点 O(1)
func (l *RWMutexList) PopBack() (int, bool) {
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

// Find 查找节点 O(n) - 使用读锁
func (l *RWMutexList) Find(value int) bool {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	current := l.head
	for current != nil {
		if current.Value == value {
			return true
		}
		current = current.Next
	}
	return false
}

// Delete 删除指定值的节点 O(n)
func (l *RWMutexList) Delete(value int) bool {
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

// Size 获取链表大小
func (l *RWMutexList) Size() int64 {
	return atomic.LoadInt64(&l.size)
}

// ToSlice 转换为切片（用于测试）
func (l *RWMutexList) ToSlice() []int {
	l.mutex.RLock()
	defer l.mutex.RUnlock()

	result := make([]int, 0, l.size)
	current := l.head
	for current != nil {
		result = append(result, current.Value)
		current = current.Next
	}
	return result
}

// Clear 清空链表
func (l *RWMutexList) Clear() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	
	l.head = nil
	l.tail = nil
	atomic.StoreInt64(&l.size, 0)
}
