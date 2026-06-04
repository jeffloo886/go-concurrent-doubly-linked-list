package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// BenchmarkResult 存储基准测试结果
type BenchmarkResult struct {
	Name           string
	Duration       time.Duration
	OpsPerSec      float64
	TotalOps       int64
	Goroutines     int
	LockContention float64 // 锁竞争率（估算）
}

// BenchmarkConfig 基准测试配置
type BenchmarkConfig struct {
	NumGoroutines int
	NumOps        int
	ReadRatio     float64 // 读操作比例 (0.0-1.0)
}

// ListInterface 通用链表接口
type ListInterface interface {
	PushBack(value int)
	Find(value int) bool
	Size() int64
}

// RunBenchmark 运行基准测试
func RunBenchmark(name string, list ListInterface, config BenchmarkConfig) BenchmarkResult {
	runtime.GC() // 清理垃圾，确保公平测试
	
	var totalOps int64
	start := time.Now()
	var wg sync.WaitGroup

	// 计算读写goroutine数量
	numReaders := int(float64(config.NumGoroutines) * config.ReadRatio)
	numWriters := config.NumGoroutines - numReaders

	// 写操作
	for i := 0; i < numWriters; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < config.NumOps; j++ {
				list.PushBack(id*config.NumOps + j)
				atomic.AddInt64(&totalOps, 1)
			}
		}(i)
	}

	// 读操作
	for i := 0; i < numReaders; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < config.NumOps; j++ {
				list.Find(id*config.NumOps + j)
				atomic.AddInt64(&totalOps, 1)
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)

	return BenchmarkResult{
		Name:       name,
		Duration:   duration,
		OpsPerSec:  float64(totalOps) / duration.Seconds(),
		TotalOps:   totalOps,
		Goroutines: config.NumGoroutines,
	}
}

// PrintResults 打印基准测试结果
func PrintResults(results []BenchmarkResult) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("                    高并发双向链表性能测试结果")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("%-20s %-15s %-20s %-15s\n", "实现方式", "耗时", "操作数/秒", "总操作数")
	fmt.Println(strings.Repeat("-", 80))

	baseline := results[0].OpsPerSec
	for _, r := range results {
		speedup := r.OpsPerSec / baseline
		fmt.Printf("%-20s %-15v %-20.0f %-15d (%.2fx)\n",
			r.Name,
			r.Duration.Round(time.Millisecond),
			r.OpsPerSec,
			r.TotalOps,
			speedup,
		)
	}
	fmt.Println(strings.Repeat("=", 80) + "\n")
}

// CompareScenarios 对比不同场景
func CompareScenarios() {
	scenarios := []struct {
		name   string
		config BenchmarkConfig
	}{
		{
			name: "读多写少 (90% 读)",
			config: BenchmarkConfig{
				NumGoroutines: 100,
				NumOps:        1000,
				ReadRatio:     0.9,
			},
		},
		{
			name: "读写均衡 (50% 读)",
			config: BenchmarkConfig{
				NumGoroutines: 100,
				NumOps:        1000,
				ReadRatio:     0.5,
			},
		},
		{
			name: "写多读少 (10% 读)",
			config: BenchmarkConfig{
				NumGoroutines: 100,
				NumOps:        1000,
				ReadRatio:     0.1,
			},
		},
	}

	for _, scenario := range scenarios {
		fmt.Printf("\n【场景】%s\n", scenario.name)
		fmt.Printf("配置: %d goroutines, %d ops/goroutine\n\n",
			scenario.config.NumGoroutines, scenario.config.NumOps)

		results := []BenchmarkResult{
			RunBenchmark("Mutex (基准)", NewMutexList(), scenario.config),
			RunBenchmark("RWMutex", NewRWMutexList(), scenario.config),
			RunBenchmark("分段锁 (4段)", NewSegmentedList(4), scenario.config),
			RunBenchmark("分段锁 (8段)", NewSegmentedList(8), scenario.config),
			RunBenchmark("无锁 (实验性)", NewLockFreeList(), scenario.config),
		}

		PrintResults(results)
	}
}

// StressTest 压力测试
func StressTest() {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("                         压力测试")
	fmt.Println(strings.Repeat("=", 80))

	config := BenchmarkConfig{
		NumGoroutines: 1000, // 1000个并发goroutine
		NumOps:        500,
		ReadRatio:     0.7,
	}

	fmt.Printf("极限压力: %d goroutines × %d ops = %d 总操作\n\n",
		config.NumGoroutines, config.NumOps, config.NumGoroutines*config.NumOps)

	results := []BenchmarkResult{
		RunBenchmark("RWMutex", NewRWMutexList(), config),
		RunBenchmark("分段锁 (16段)", NewSegmentedList(16), config),
	}

	PrintResults(results)
}

// MemoryProfile 内存分析
func MemoryProfile() {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("                         内存使用分析")
	fmt.Println(strings.Repeat("=", 80))

	var m1, m2 runtime.MemStats

	// 测试 RWMutex 版本
	runtime.GC()
	runtime.ReadMemStats(&m1)
	
	list := NewRWMutexList()
	for i := 0; i < 100000; i++ {
		list.PushBack(i)
	}
	
	runtime.ReadMemStats(&m2)
	fmt.Printf("RWMutex 版本 (100k 节点):\n")
	fmt.Printf("  内存分配: %.2f MB\n", float64(m2.Alloc-m1.Alloc)/1024/1024)
	fmt.Printf("  堆对象数: %d\n", m2.HeapObjects-m1.HeapObjects)
	fmt.Printf("  GC 次数: %d\n\n", m2.NumGC-m1.NumGC)
}
