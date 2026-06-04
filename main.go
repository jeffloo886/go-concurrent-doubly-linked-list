package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Print(`
╔═══════════════════════════════════════════════════════════════════════════╗
║                  Go 高并发双向链表 - 性能测试套件                          ║
║                                                                           ║
║  实现版本:                                                                 ║
║    1. Mutex        - 全局互斥锁 (基准)                                     ║
║    2. RWMutex      - 读写锁 (读多写少优化)                                 ║
║    3. Segmented    - 分段锁 (减少锁竞争)                                   ║
║    4. Lock-Free    - 无锁实现 (实验性)                                     ║
╚═══════════════════════════════════════════════════════════════════════════╝
`)

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "stress":
			StressTest()
			return
		case "memory":
			MemoryProfile()
			return
		case "demo":
			runDemo()
			return
		}
	}

	// 默认运行完整测试
	CompareScenarios()
	StressTest()
	MemoryProfile()
}

// runDemo 功能演示
func runDemo() {
	fmt.Println("\n【功能演示】")
	
	list := NewRWMutexList()
	
	fmt.Println("\n1. 插入元素 1-10:")
	for i := 1; i <= 10; i++ {
		list.PushBack(i)
	}
	fmt.Printf("   链表大小: %d\n", list.Size())
	
	fmt.Println("\n2. 查找元素:")
	for _, val := range []int{5, 15} {
		found := list.Find(val)
		fmt.Printf("   查找 %d: %v\n", val, found)
	}
	
	fmt.Println("\n3. 并发插入测试 (100 goroutines):")
	config := BenchmarkConfig{
		NumGoroutines: 100,
		NumOps:        100,
		ReadRatio:     0.5,
	}
	result := RunBenchmark("Demo", list, config)
	fmt.Printf("   完成! 耗时: %v, 最终大小: %d\n", 
		result.Duration, list.Size())
	
	fmt.Println("\n✓ 功能演示完成")
}
