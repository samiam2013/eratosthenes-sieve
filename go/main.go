package main

import (
	"bufio"
	"fmt"
	"log"
	"log/slog"
	"math"
	"os"
	"strconv"
)

const sieveLength = 611953 + 1 // math.MaxUint32

func main() {
	// todo: time the initialization
	fmt.Printf("sieve length: %d\n", sieveLength)
	var sieve [sieveLength]bool
	for i := range sieveLength {
		sieve[i] = true
	}
	root := int(math.Sqrt(float64(sieveLength)))
	for i := 2; i <= root; i++ {
		for j := i * 2; j < sieveLength; j += i {
			// fmt.Printf("elimintating %d\n", j)
			// todo: consider benchmarking a read-write sequence vs blindly writing
			sieve[j] = false
		}
	}
	// check against a list of primes
	fmt.Printf("check passed?: %t\n", check(sieve))
}

func check(sieve [sieveLength]bool) bool {
	file, err := os.Open("../primes_list.txt")
	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	i := 4
	for scanner.Scan() {
		line := scanner.Text()
		p, err := strconv.Atoi(line)
		if err != nil {
			slog.Error("Failed to convert prime text value to int", "line", line, "error", err)
		}
		// fmt.Printf("got prime: %d\n", p)
		for j := i + 1; j < p; j++ {
			// fmt.Printf("checking that %d is marked false\n", j)
			if sieve[j] == true {
				slog.Error("Non-prime marked true", "j", j, "error", err)
				return false
			}
		}
		if !sieve[p] {
			slog.Error("Prime number marked false", "p", p, "error", err)
			return false
		} else {
			i = p
		}
	}

	// Check for errors during the scan
	if err := scanner.Err(); err != nil {
		slog.Error("Failed to scan line", "error", err)
	}
	return true
}
