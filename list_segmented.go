package main

import (
	"sync"
	"sync/atomic"
)

// SegmentedList 使用分段锁的双向链表
// 适用场景：高并发，数据可以分区
// 优点：不同段可以并发操作，大幅减少锁竞争
// 缺点：实现复杂，需要合理的分段策略
type SegmentedList struct {
	segments   []*Segment
	numSegs    int
	totalSize  int64
}

type Segment struct {
	head  *Node
	tail  *Node
	mutex sync.RWMutex
	size  int64
}

func NewSegmentedList(numSegments int) *SegmentedList {
	if numSegments <= 0 {
		numSegments = 8 // 默认8个段
	}
	
	segments := make([]*Segment, numSegments)
	for i := 0; i < numSegments; i++ {
		segments[i] = &Segment{}
	}
	
	return &SegmentedList{
		segments: segments,
		numSegs:  numSegments,
	}
}

// 根据值计算应该放在哪个段（哈希分区）
func (sl *SegmentedList) getSegment(value int) *Segment {
	index := value % sl.numSegs
	if index < 0 {
		index = -index
	}
	return sl.segments[index]
}

func (sl *SegmentedList) PushBack(value int) {
	seg := sl.getSegment(value)
	seg.mutex.Lock()
	defer seg.mutex.Unlock()

	newNode := &Node{Value: value}
	
	if seg.tail == nil {
		seg.head = newNode
		seg.tail = newNode
	} else {
		seg.tail.Next = newNode
		newNode.Prev = seg.tail
		seg.tail = newNode
	}
	
	atomic.AddInt64(&seg.size, 1)
	atomic.AddInt64(&sl.totalSize, 1)
}

func (sl *SegmentedList) PushFront(value int) {
	seg := sl.getSegment(value)
	seg.mutex.Lock()
	defer seg.mutex.Unlock()

	newNode := &Node{Value: value}
	
	if seg.head == nil {
		seg.head = newNode
		seg.tail = newNode
	} else {
		newNode.Next = seg.head
		seg.head.Prev = newNode
		seg.head = newNode
	}
	
	atomic.AddInt64(&seg.size, 1)
	atomic.AddInt64(&sl.totalSize, 1)
}

func (sl *SegmentedList) Find(value int) bool {
	seg := sl.getSegment(value)
	seg.mutex.RLock()
	defer seg.mutex.RUnlock()

	current := seg.head
	for current != nil {
		if current.Value == value {
			return true
		}
		current = current.Next
	}
	return false
}

func (sl *SegmentedList) Delete(value int) bool {
	seg := sl.getSegment(value)
	seg.mutex.Lock()
	defer seg.mutex.Unlock()

	current := seg.head
	for current != nil {
		if current.Value == value {
			if current.Prev != nil {
				current.Prev.Next = current.Next
			} else {
				seg.head = current.Next
			}
			
			if current.Next != nil {
				current.Next.Prev = current.Prev
			} else {
				seg.tail = current.Prev
			}
			
			atomic.AddInt64(&seg.size, -1)
			atomic.AddInt64(&sl.totalSize, -1)
			return true
		}
		current = current.Next
	}
	return false
}

func (sl *SegmentedList) Size() int64 {
	return atomic.LoadInt64(&sl.totalSize)
}

// GetSegmentSizes 获取每个段的大小（用于分析负载均衡）
func (sl *SegmentedList) GetSegmentSizes() []int64 {
	sizes := make([]int64, sl.numSegs)
	for i, seg := range sl.segments {
		sizes[i] = atomic.LoadInt64(&seg.size)
	}
	return sizes
}

// ToSlice 转换为切片（遍历所有段）
func (sl *SegmentedList) ToSlice() []int {
	result := make([]int, 0)
	
	for _, seg := range sl.segments {
		seg.mutex.RLock()
		current := seg.head
		for current != nil {
			result = append(result, current.Value)
			current = current.Next
		}
		seg.mutex.RUnlock()
	}
	
	return result
}

func (sl *SegmentedList) Clear() {
	for _, seg := range sl.segments {
		seg.mutex.Lock()
		seg.head = nil
		seg.tail = nil
		atomic.StoreInt64(&seg.size, 0)
		seg.mutex.Unlock()
	}
	atomic.StoreInt64(&sl.totalSize, 0)
}
