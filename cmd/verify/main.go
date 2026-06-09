package main

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
)

func main() {
	dirs, _ := os.ReadDir("problems")

	type result struct {
		name string
		ok   bool
	}

	var wg sync.WaitGroup
	results := make(chan result, len(dirs))

	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			cmd := exec.Command("go", "test", "./problems/"+name+"/...")
			results <- result{name: name, ok: cmd.Run() == nil}
		}(d.Name())
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	total, pass := 0, 0
	for r := range results {
		total++
		if r.ok {
			pass++
			fmt.Println(" ✅", r.name)
		} else {
			fmt.Println(" ❌", r.name)
		}
	}

	fmt.Printf("\nPassed %d / %d\n", pass, total)
}
