package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"math"
	"os"
	"strconv"
)

const sieveLength = 611953 + 1 // math.MaxUint32
const checkFilePath = "../primes_list.txt"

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
	result, err := check(sieve, checkFilePath)
	if err != nil {
		slog.Error("Failed to check sieve against primes list", "error", err)
	}
	fmt.Printf("check passed?: %t\n", result)
}

func check(sieve [sieveLength]bool, checkFilePath string) (bool, error) {
	file, err := os.Open(checkFilePath)
	if err != nil {
		return false, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	i := 4
	for scanner.Scan() {
		line := scanner.Text()
		p, err := strconv.Atoi(line)
		if err != nil {
			return false, fmt.Errorf("failed to convert prime text value to int: %w", err)
		}
		for j := i + 1; j < p; j++ {
			if sieve[j] == true {
				return false, fmt.Errorf("non-prime (%d) marked as true (prime): %w", j, err)
			}
		}
		if !sieve[p] {
			return false, fmt.Errorf("prime number %d marked false: %w", p, err)
		} else {
			i = p
		}
	}

	if err := scanner.Err(); err != nil {
		return false, fmt.Errorf("failed to scan line from prime list: %w", err)
	}
	return true, nil
}
