package models

// Semaphore 信号量
// 使用 channel 模拟 PV 操作
type Semaphore struct {
	ch chan struct{}
}

func NewSemaphore(n int) *Semaphore {
	return &Semaphore{ch: make(chan struct{}, n)}
}

func (s *Semaphore) P() { s.ch <- struct{}{} }
func (s *Semaphore) V() { <-s.ch }
