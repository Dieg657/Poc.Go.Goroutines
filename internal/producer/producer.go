package producer

import "sync"

type Producer struct {
	numJobs int
	wg      *sync.WaitGroup
}

func NewProducer(numJobs int, wg *sync.WaitGroup) *Producer {
	return &Producer{
		numJobs: numJobs,
		wg:      wg,
	}
}

func (p *Producer) Produce(jobs chan int) {
	defer p.wg.Done()
	for i := 1; i <= p.numJobs; i++ {
		jobs <- i
	}
	close(jobs) // Fecha o canal de trabalho após o produtor terminar sinalizando aos consumidores que não há mais trabalho
}
