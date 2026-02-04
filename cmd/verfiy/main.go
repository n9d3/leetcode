package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	dirs, _ := os.ReadDir("problems")

	total := 0
	pass := 0

	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		total++

		cmd := exec.Command("go", "test", "./problems/"+d.Name()+"/...")
		err := cmd.Run()

		if err == nil {
			pass++
			fmt.Println(" ✅", d.Name())
		} else {
			fmt.Println(" ❌", d.Name())
		}
	}

	fmt.Printf("\nPassed %d / %d\n", pass, total)
}
