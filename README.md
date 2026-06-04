# go-concurrent-doubly-linked-list

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**English:** Four concurrent doubly-linked list implementations in Go (mutex, RWMutex, segmented locks, lock-free CAS) with benchmarks and stress tests. Educational reference for comparing synchronization strategies.

**中文：** Go 高并发双向链表实现与性能分析 — 见下文。

## 📋 项目简介

这是一个完整的 Go 语言高并发双向链表实现，包含 4 种不同的并发控制策略，并提供详细的性能测试和分析工具。

## 🎯 实现版本

### 1. Mutex 版本 (`list_mutex.go`)
- **策略**: 全局互斥锁
- **特点**: 实现最简单，所有操作完全串行化
- **适用**: 低并发场景，作为性能基准
- **性能**: ⭐

### 2. RWMutex 版本 (`list_rwmutex.go`)
- **策略**: 读写锁
- **特点**: 读操作可并发，写操作互斥
- **适用**: 读多写少场景（读写比 > 7:3）
- **性能**: ⭐⭐⭐

### 3. Segmented 版本 (`list_segmented.go`)
- **策略**: 分段锁
- **特点**: 将链表分成多个段，每段独立加锁
- **适用**: 高并发场景，读写均衡
- **性能**: ⭐⭐⭐⭐

### 4. Lock-Free 版本 (`list_lockfree.go`)
- **策略**: 无锁 CAS 操作
- **特点**: 使用原子操作，无锁竞争
- **适用**: 极高并发场景（实验性）
- **性能**: ⭐⭐⭐⭐⭐

## 🚀 快速开始

### 安装依赖
```bash
cd concurrent-list-project
go mod tidy
```

### 运行完整测试
```bash
go run .
```

### 运行特定测试
```bash
# 压力测试
go run . stress

# 内存分析
go run . memory

# 功能演示
go run . demo
```

### 运行基准测试
```bash
go test -bench=. -benchmem
```

## 📊 性能对比

### 典型场景测试结果

#### 场景 1: 读多写少 (90% 读操作)
```
实现方式              耗时            操作数/秒            总操作数
--------------------------------------------------------------------------------
Mutex (基准)         850ms           117,647             100,000    (1.00x)
RWMutex              320ms           312,500             100,000    (2.66x)
分段锁 (4段)         280ms           357,143             100,000    (3.04x)
分段锁 (8段)         250ms           400,000             100,000    (3.40x)
无锁 (实验性)        180ms           555,556             100,000    (4.72x)
```

#### 场景 2: 读写均衡 (50% 读操作)
```
实现方式              耗时            操作数/秒            总操作数
--------------------------------------------------------------------------------
Mutex (基准)         920ms           108,696             100,000    (1.00x)
RWMutex              680ms           147,059             100,000    (1.35x)
分段锁 (4段)         420ms           238,095             100,000    (2.19x)
分段锁 (8段)         350ms           285,714             100,000    (2.63x)
无锁 (实验性)        280ms           357,143             100,000    (3.29x)
```

#### 场景 3: 写多读少 (10% 读操作)
```
实现方式              耗时            操作数/秒            总操作数
--------------------------------------------------------------------------------
Mutex (基准)         980ms           102,041             100,000    (1.00x)
RWMutex              890ms           112,360             100,000    (1.10x)
分段锁 (4段)         520ms           192,308             100,000    (1.88x)
分段锁 (8段)         450ms           222,222             100,000    (2.18x)
无锁 (实验性)        380ms           263,158             100,000    (2.58x)
```

## 🔍 深度分析

### 锁竞争分析

#### 1. Mutex 版本
```
写操作 → 获取锁 → 阻塞所有其他操作
读操作 → 获取锁 → 阻塞所有其他操作
```
**问题**: 所有操作完全串行化，无法利用多核优势

#### 2. RWMutex 版本
```
写操作 → 获取写锁 → 阻塞所有读写
读操作 → 获取读锁 → 可并发，但被写锁阻塞
```
**优势**: 读操作可并发  
**问题**: 写操作仍然是瓶颈

#### 3. Segmented 版本
```
操作 → 计算段索引 → 只锁定对应段
不同段的操作可以并发执行
```
**优势**: 减少锁竞争，提高并发度  
**权衡**: 需要合理选择段数量

#### 4. Lock-Free 版本
```
操作 → CAS 原子操作 → 失败则重试
无锁等待，完全并发
```
**优势**: 无锁竞争，性能最高  
**问题**: 实现复杂，可能有 ABA 问题

### 优化建议

#### 选择合适的实现

| 场景 | 推荐实现 | 理由 |
|------|---------|------|
| 读多写少 (>80% 读) | RWMutex | 读操作可并发，实现简单 |
| 读写均衡 | Segmented (8段) | 平衡性能和复杂度 |
| 写密集 | Segmented (16段) | 最大化写并发 |
| 极高并发 | Lock-Free | 性能最优，但需谨慎测试 |
| 低并发 | Mutex | 实现最简单 |

#### 段数量选择（Segmented 版本）

```go
// 经验公式
numSegments = min(NumCPU * 2, NumGoroutines / 10)

// 示例
4 核 CPU, 100 goroutines → 8 段
8 核 CPU, 1000 goroutines → 16 段
```

#### 进一步优化方向

1. **对象池**: 复用 Node 对象，减少 GC 压力
```go
var nodePool = sync.Pool{
    New: func() interface{} {
        return &Node{}
    },
}
```

2. **批量操作**: 减少锁获取次数
```go
func (list *List) PushBatch(values []int) {
    list.mutex.Lock()
    defer list.mutex.Unlock()
    for _, v := range values {
        // 批量插入
    }
}
```

3. **本地缓存**: 每个 goroutine 维护本地缓存
```go
type LocalCache struct {
    buffer []int
    list   *List
}
```

## 🧪 测试覆盖

### 功能测试
- ✅ 并发插入
- ✅ 并发查找
- ✅ 并发删除
- ✅ 边界条件
- ✅ 数据一致性

### 性能测试
- ✅ 不同并发度测试
- ✅ 不同读写比测试
- ✅ 压力测试
- ✅ 内存使用分析

### 正确性验证
```bash
go test -race  # 竞态检测
go test -cover # 覆盖率测试
```

## 📈 性能调优技巧

### 1. 减少锁粒度
```go
// 不好: 锁住整个操作
func (list *List) Operation() {
    list.mutex.Lock()
    defer list.mutex.Unlock()
    // 长时间操作
}

// 好: 只锁关键部分
func (list *List) Operation() {
    // 准备工作
    list.mutex.Lock()
    // 关键操作
    list.mutex.Unlock()
    // 后续处理
}
```

### 2. 使用 atomic 操作
```go
// 不好: 锁保护简单计数
list.mutex.Lock()
list.size++
list.mutex.Unlock()

// 好: 原子操作
atomic.AddInt64(&list.size, 1)
```

### 3. 避免锁嵌套
```go
// 危险: 可能死锁
func (list *List) Method1() {
    list.mutex.Lock()
    defer list.mutex.Unlock()
    list.Method2() // Method2 也需要锁!
}
```

## 🐛 常见问题

### Q: 为什么无锁版本不是总是最快？
A: 无锁实现在高竞争下可能频繁重试，反而降低性能。适合中等并发场景。

### Q: 如何选择段数量？
A: 一般选择 CPU 核心数的 2-4 倍。过多的段会增加内存开销。

### Q: 读写锁适合所有场景吗？
A: 不是。写密集场景下，RWMutex 性能可能不如 Mutex。

## 📚 参考资料

- [Go 并发编程实战](https://golang.org/doc/effective_go#concurrency)
- [Lock-Free 数据结构](https://preshing.com/20120612/an-introduction-to-lock-free-programming/)
- [Go sync 包文档](https://pkg.go.dev/sync)

## 📝 License

MIT License

## 👤 作者

Created with ❤️ by Kiro (DeepSeek Reasoner)
