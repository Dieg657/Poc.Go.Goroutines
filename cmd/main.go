package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/Dieg657/Poc.Go.Goroutines/internal/consumer"
	"github.com/Dieg657/Poc.Go.Goroutines/internal/producer"
)

const (
	numJobs    = 1000000 // Init Size: Número de itens a serem produzidos
	numWorkers = 10000   // Init Worker's Pool Size: Número de consumidores
	debug      = true    // true para exibir os logs de cada consumidor, false para não exibir
)

func main() {

	// Inicia o cronômetro para medir o tempo de execução total
	startTime := time.Now()

	// Inicia o canal com buffer para armazenar os trabalhos
	jobs := make(chan int, numJobs)

	// Cria um grupo de espera que vai aguardar todas as goroutines terminarem
	var wg sync.WaitGroup

	// Inicia o produtor adicionando a goroutine de produção ao grupo de espera
	wg.Add(1)
	producer := producer.NewProducer(numJobs, &wg)
	go producer.Produce(jobs)

	// Inicia os consumidores adicionando as goroutines de consumo ao grupo de espera
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		consumer := consumer.NewConsumer(w, debug, &wg)
		go consumer.Consumer(jobs)
	}

	// Espera que todas as goroutines (produtor e consumidores) terminem
	wg.Wait()

	// Exibe o tempo de execução total para processar todos os trabalhos iniciados pelo produtor
	fmt.Println("Done in: ", time.Since(startTime).Seconds(), "s")
}
