package main

import (
	"fmt"
	"sync"
	"time"
)

// TODO: 完成 Worker Pool 练习
type Task struct {
	fn func() int
}

type WorkerPool struct {
	workerNum int
	taskQueue chan Task
	wg        sync.WaitGroup
	result    chan int
}

func NewWorkerPool(workerNum int) *WorkerPool {
	return &WorkerPool{
		workerNum: workerNum,
		taskQueue: make(chan Task, 100),
		result:    make(chan int, 100),
	}
}
func (wp *WorkerPool) Start() {
	for range wp.workerNum {
		wp.wg.Add(1)
		go func() {
			for task := range wp.taskQueue {
				time.Sleep(100 * time.Millisecond)
				wp.result <- task.fn()
			}
			wp.wg.Done()
		}()
	}
}
func (wp *WorkerPool) Submit(task func() int) {
	wp.taskQueue <- Task{fn: task}
}
func (wp *WorkerPool) Wait() {
	close(wp.taskQueue)
	wp.wg.Wait()
	close(wp.result)
}
func main() {
	fmt.Print("=== Worker Pool 综合练习 ===\n")

	// TODO: 1. 定义 Task 和 WorkerPool 结构体
	// TODO: 2. 实现 NewWorkerPool, Start, Submit, Wait 方法
	// TODO: 3. 创建 3 个 worker 的池
	// TODO: 4. 提交 10 个任务并收集结果
	wp := NewWorkerPool(3)
	wp.Start()

	for i := range 10 {
		n := i
		wp.Submit(func() int {
			return n
		})
	}

	wp.Wait()
	for res := range wp.result {
		fmt.Printf("取出结果：%v\n", res)
	}
}
