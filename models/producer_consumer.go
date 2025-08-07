package models

import (
	"fmt"
	"time"
)

// ProducerConsumer 生产者-消费者模型
// 生产者向缓冲区放数据，消费者从缓冲区拿数据
// 缓冲区操作互斥，只有缓冲区不空才能取数据，只有缓冲区不满才能放数据
type ProducerConsumer struct {
	mutex *Semaphore
	full  *Semaphore
	empty *Semaphore
}

func NewProducerConsumer(n int) *ProducerConsumer {
	return &ProducerConsumer{
		mutex: NewSemaphore(1),
		full:  NewSemaphore(0),
		empty: NewSemaphore(n),
	}
}

func (pc *ProducerConsumer) producer(id int) {
	for {
		fmt.Printf("producer #%d 生产\n", id)
		time.Sleep(2000 * time.Millisecond)
		pc.empty.P()
		pc.mutex.P()
		fmt.Printf("producer #%d 放入缓冲区\n", id)
		pc.mutex.V()
		pc.full.V()
	}
}

func (pc *ProducerConsumer) consumer(id int) {
	for {
		pc.full.P()
		pc.mutex.P()
		fmt.Printf("consumer #%d 从缓冲区取\n", id)
		pc.mutex.V()
		pc.empty.V()
		fmt.Printf("consumer #%d 消费\n", id)
		time.Sleep(5000 * time.Millisecond)
	}
}

func (pc *ProducerConsumer) Run(pNum, cNum int) {
	for i := 0; i < pNum; i++ {
		go pc.producer(i)
	}
	for i := 0; i < cNum; i++ {
		go pc.consumer(i)
	}
	select {}
}
