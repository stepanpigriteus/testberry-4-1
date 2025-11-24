package or_test

import (
	"fmt"
	"or/or"
	"time"
)

func signal(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func ExampleOr() {
	start := time.Now()

	<-or.Or(
		signal(2*time.Hour),
		signal(5*time.Minute),
		signal(13*time.Second),
		signal(3*time.Hour),
		signal(1*time.Minute),
	)

	fmt.Printf("completed after %v\n", time.Since(start))
}

func ExampleOr_timeout() {
	workDone := make(chan interface{})
	go func() {
		defer close(workDone)
		time.Sleep(2 * time.Second)
	}()
	timeout := signal(1 * time.Second)

	start := time.Now()
	<-or.Or(workDone, timeout)

	elapsed := time.Since(start)
	if elapsed < 1500*time.Millisecond {
		fmt.Println("timeout occurred")
	} else {
		fmt.Println("work completed")
	}
}

func ExampleOr_cancellation() {
	workDone := signal(500 * time.Millisecond)
	timeout := signal(2 * time.Second)
	userCancel := signal(5 * time.Second)

	start := time.Now()
	<-or.Or(workDone, timeout, userCancel)

	elapsed := time.Since(start)

	switch {
	case elapsed < 600*time.Millisecond:
		fmt.Println("work completed successfully")
	case elapsed < 2100*time.Millisecond:
		fmt.Println("timeout occurred")
	default:
		fmt.Println("cancelled by user")
	}

}

func ExampleOr_multipleWorkers() {
	worker1 := signal(100 * time.Millisecond)
	worker2 := signal(150 * time.Millisecond)
	worker3 := signal(200 * time.Millisecond)

	start := time.Now()
	<-or.Or(worker1, worker2, worker3)

	fmt.Printf("first worker completed after ~%dms\n", time.Since(start).Milliseconds())
}
