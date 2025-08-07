package models

import (
	"fmt"
	"time"
)

// Philosopher 哲学家用餐模型（解决死锁）
// n 位哲学家坐在圆桌，有 n 根筷子，每个人只有同时拿起两根筷子才能用餐
// 有 3 种思路：
// 1. 同时只允许 n - 1 个哲学家拿筷子（信号量设为 n - 1）
// 2. 左右筷子均可用才允许拿（获取动作互斥）
// 3. 奇数号哲学家只能先拿左筷子，再拿右筷子，偶数相反，这样最后总有一人可以用餐（奇偶判断，获取动作不互斥）
// 这里实现方法 2
type Philosopher struct {
	n          int
	mutex      *Semaphore
	chopsticks []*Semaphore
}

func NewPhilosopher(n int) *Philosopher {
	p := &Philosopher{
		n:          n,
		mutex:      NewSemaphore(1),
		chopsticks: make([]*Semaphore, n),
	}
	for i := 0; i < n; i++ {
		p.chopsticks[i] = NewSemaphore(1)
	}
	return p
}

func (p *Philosopher) meal(id int) {
	for {
		p.mutex.P()
		p.chopsticks[id].P()
		p.chopsticks[(id+1)%p.n].P()
		p.mutex.V()
		fmt.Printf("philosopher #%d meal\n", id)
		time.Sleep(3000 * time.Millisecond)
		p.chopsticks[id].V()
		p.chopsticks[(id+1)%p.n].V()
		fmt.Printf("philosopher #%d think\n", id)
		time.Sleep(1000 * time.Millisecond)
	}
}

func (p *Philosopher) Run() {
	for i := 0; i < p.n; i++ {
		go p.meal(i)
	}
	select {}
}
