package models

import (
	"fmt"
	"time"
)

// ReaderWriter 读者-写者模型
// 写进程写文件，读进程读文件
// 写进程运行时其它进程都退出，可以有多个读进程同时读
type ReaderWriter struct {
	count   int        // count 读进程的计数器
	mutex   *Semaphore // mutex 对 count 的互斥
	rwMutex *Semaphore // rwMutex 读写进程的互斥
	w       *Semaphore // w 相对写优先，防止饥饿
}

func NewReaderWriter() *ReaderWriter {
	return &ReaderWriter{
		count:   0,
		mutex:   NewSemaphore(1),
		rwMutex: NewSemaphore(1),
		w:       NewSemaphore(1),
	}
}

func (rw *ReaderWriter) writer(id int) {
	for {
		rw.w.P()
		rw.rwMutex.P()
		fmt.Printf("writer #%d 写文件\n", id)
		time.Sleep(2000 * time.Millisecond)
		rw.rwMutex.V()
		rw.w.V()
	}
}

func (rw *ReaderWriter) reader(id int) {
	for {
		rw.w.P()
		rw.mutex.P()
		// 如果没有读进程，则需要考虑读写互斥
		// 如果有读进程，写肯定阻塞，不用考虑读写互斥
		if rw.count == 0 {
			rw.rwMutex.P()
		}
		rw.count++
		rw.mutex.V()
		rw.w.V()
		fmt.Printf("reader #%d 读文件\n", id)
		time.Sleep(1000 * time.Millisecond)
		rw.mutex.P()
		rw.count--
		// 如果没有读进程，释放对写阻塞
		if rw.count == 0 {
			rw.rwMutex.V()
		}
		rw.mutex.V()
	}
}

func (rw *ReaderWriter) Run(rNum, wNum int) {
	for i := 0; i < rNum; i++ {
		go rw.reader(i)
	}
	for i := 0; i < wNum; i++ {
		go rw.writer(i)
	}
	select {}
}
