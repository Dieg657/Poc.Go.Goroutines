package consumer

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Consumer struct {
	id    int
	debug bool
	wg    *sync.WaitGroup
}

func NewConsumer(id int, debug bool, wg *sync.WaitGroup) *Consumer {
	return &Consumer{
		id:    id,
		debug: debug,
		wg:    wg,
	}
}

func (c *Consumer) Consumer(jobs <-chan int) {
	defer c.wg.Done()
	for job := range jobs {
		randomSleep := time.Duration(rand.Intn(50)+2) * time.Millisecond // Tempo randômico entre 2ms e 52ms
		time.Sleep(randomSleep)                                          // Simula algum trabalho
		if c.debug {
			fmt.Printf("Consumer %d: Finished job %d\n", c.id, job)
		}
	}
}
