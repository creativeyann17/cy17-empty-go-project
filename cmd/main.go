package main

import (
	"cy17-empty-go-project/config"
	"errors"
	"fmt"
	"time"
	"unsafe"
)

type Player struct {
	name  string
	level int8
}

func worker(id int, jobs <-chan int) {
	for j := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, j)
		time.Sleep(time.Second) // Simulate work
	}
}

func main() {

	start := time.Now()
	conf := config.NewConfig()
	fmt.Printf("FOO=%v LOG_LEVEL=%s\n", conf.Foo, conf.LogLevel)
	p1 := Player{name: "foo", level: 1}
	fmt.Printf("player=%v %d %d %d\n", p1, unsafe.Sizeof(p1), unsafe.Sizeof(p1.name), unsafe.Sizeof(p1.level))

	e1 := fmt.Errorf("Fuck: %s", "blah1")
	e2 := fmt.Errorf("Fuck: [%w]", e1)
	e := errors.Join(e1, e2)
	fmt.Println(e)
	fmt.Println(errors.Unwrap(e2))

	fmt.Printf("Elapsed time: %d\n", time.Since(start).Milliseconds())

	//concurrency()
}

/*
func concurrency() {
	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan int, numJobs)
	var wg sync.WaitGroup

	// Start workers
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1) // One worker to wait for
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				time.Sleep(time.Second) // Simulate async work
				out <- input * 2        // Compute
			}
		}(w)
	}

	// Submit jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // This tells workers: no more jobs

	wg.Wait() // Blocks cleanly until ALL workers exit
	fmt.Println("All done!")
}*/
