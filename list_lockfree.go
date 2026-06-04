package main

import (
	"sync/atomic"
	"unsafe"
)

// LockFreeList 无锁双向链表（仅支持头尾操作）
// 适用场景：极高并发，只需要队列操作
// 优点：性能最好，无锁竞争
// 缺点：实现极其复杂，只能支持有限操作
// 注意：这是一个简化版本，完整的无锁双向链表非常复杂
type LockFreeList struct {
	head unsafe.Pointer // *Node
	tail unsafe.Pointer // *Node
	size int64
}

func NewLockFreeList() *LockFreeList {
	return &LockFreeList{}
}

// PushBack 无锁尾部插入
func (l *LockFreeList) PushBack(value int) {
	newNode := &Node{Value: value}
	newNodePtr := unsafe.Pointer(newNode)
	
	for {
		tail := atomic.LoadPointer(&l.tail)
		
		if tail == nil {
			// 空链表，尝试同时设置 head 和 tail
			if atomic.CompareAndSwapPointer(&l.head, nil, newNodePtr) {
				atomic.StorePointer(&l.tail, newNodePtr)
				atomic.AddInt64(&l.size, 1)
				return
			}
			continue
		}
		
		tailNode := (*Node)(tail)
		
		// 尝试将新节点链接到当前尾节点
		if atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&tailNode.Next)), nil, newNodePtr) {
			newNode.Prev = tailNode
			// 更新 tail 指针
			atomic.CompareAndSwapPointer(&l.tail, tail, newNodePtr)
			atomic.AddInt64(&l.size, 1)
			return
		}
		
		// 如果失败，说明有其他线程修改了尾节点，帮助更新 tail
		next := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&tailNode.Next)))
		if next != nil {
			atomic.CompareAndSwapPointer(&l.tail, tail, next)
		}
	}
}

// PopFront 无锁头部删除
func (l *LockFreeList) PopFront() (int, bool) {
	for {
		head := atomic.LoadPointer(&l.head)
		if head == nil {
			return 0, false
		}
		
		headNode := (*Node)(head)
		next := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&headNode.Next)))
		
		// 检查 head 是否被其他线程修改
		if head != atomic.LoadPointer(&l.head) {
			continue
		}
		
		// 尝试将 head 移动到下一个节点
		if atomic.CompareAndSwapPointer(&l.head, head, next) {
			value := headNode.Value
			
			// 如果链表变空，更新 tail
			if next == nil {
				atomic.CompareAndSwapPointer(&l.tail, unsafe.Pointer(headNode), nil)
			} else {
				(*Node)(next).Prev = nil
			}
			
			atomic.AddInt64(&l.size, -1)
			return value, true
		}
	}
}

// Find 查找（需要遍历，无法完全无锁）
func (l *LockFreeList) Find(value int) bool {
	head := atomic.LoadPointer(&l.head)
	current := (*Node)(head)
	
	for current != nil {
		if current.Value == value {
			return true
		}
		next := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&current.Next)))
		current = (*Node)(next)
	}
	return false
}

func (l *LockFreeList) Size() int64 {
	return atomic.LoadInt64(&l.size)
}

// ToSlice 转换为切片
func (l *LockFreeList) ToSlice() []int {
	result := make([]int, 0)
	head := atomic.LoadPointer(&l.head)
	current := (*Node)(head)
	
	for current != nil {
		result = append(result, current.Value)
		next := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&current.Next)))
		current = (*Node)(next)
	}
	
	return result
}

func (l *LockFreeList) Clear() {
	atomic.StorePointer(&l.head, nil)
	atomic.StorePointer(&l.tail, nil)
	atomic.StoreInt64(&l.size, 0)
}
