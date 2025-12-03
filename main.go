package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// processDialOperation applies a rotation operation to the dial and returns the new dial value
func processDialOperation(dial int, op string, num int) int {
	// Apply the operation
	if op == "L" {
		dial -= num
	} else {
		dial += num
	}

	// Handle wrapping according to the problem:
	// Use modulo arithmetic to wrap values into range [0, 99]
	// For negative numbers: ((dial % 100) + 100) % 100 ensures proper wrapping
	// For positive numbers > 99: dial % 100 wraps correctly
	dial = ((dial % 100) + 100) % 100

	return dial
}

// countZeroCrossings counts how many times the dial passes through 0 during a single operation
func countZeroCrossings(startDial int, op string, num int) int {
	var newDial int
	if op == "L" {
		newDial = startDial - num
	} else {
		newDial = startDial + num
	}

	// Count how many times we cross a multiple of 100 boundary
	// Each time we cross a 100-boundary, we pass through 0 (either 99->0 or 0->99)
	// For example: 50 + 423 = 473 crosses boundaries at 100, 200, 300, 400 = 4 times
	// For example: 50 - 423 = -373 crosses boundaries at 0, -100, -200, -300 = 4 times
	
	// Calculate how many 100-boundaries we cross
	minDial := startDial
	maxDial := newDial
	if newDial < startDial {
		minDial = newDial
		maxDial = startDial
	}
	
	minHundreds := minDial / 100
	maxHundreds := maxDial / 100
	
	// If we cross from positive to negative or vice versa, we cross 0
	if (startDial >= 0 && newDial < 0) || (startDial < 0 && newDial >= 0) {
		// Cross zero: count boundaries on both sides plus the zero crossing itself
		return abs(minHundreds) + abs(maxHundreds) + 1
	} else {
		// Same side of 0, count the difference in hundreds
		return abs(maxHundreds - minHundreds)
	}
}

// abs returns the absolute value of an integer
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input-file>")
		os.Exit(1)
	}

	filename := os.Args[1]
	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	dial := 50
	equalsZeroCount := 0      // Count operations where dial equals zero (ends at 0)
	zeroCrossingsCount := 0   // Count zero crossings (passing through 0)
	runningSumCrossings := 0  // Running sum of displayed zero crossings

	fmt.Printf("The dial starts by pointing at %d.\n", dial)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Parse the line: L<number> or R<number>
		var op string
		var num int
		if strings.HasPrefix(line, "L") {
			op = "L"
			numStr := line[1:]
			var err error
			num, err = strconv.Atoi(numStr)
			if err != nil {
				fmt.Printf("Error parsing number from line '%s': %v\n", line, err)
				continue
			}
		} else if strings.HasPrefix(line, "R") {
			op = "R"
			numStr := line[1:]
			var err error
			num, err = strconv.Atoi(numStr)
			if err != nil {
				fmt.Printf("Error parsing number from line '%s': %v\n", line, err)
				continue
			}
		} else {
			fmt.Printf("Invalid line format: '%s'\n", line)
			continue
		}

		// Count how many times the dial equals 0 (points at 0) during this operation
		// This includes: times during rotation (crossing boundaries) + time at end (if ends at 0)
		zeroCrossings := countZeroCrossings(dial, op, num)
		
		// Apply the operation and handle wrapping
		newDial := processDialOperation(dial, op, num)
		
		// Count total times dial points at 0
		endsAtZero := (newDial == 0)
		
		// Rule: 
		// 1. Always count when we END at 0 (regardless of starting condition)
		// 2. Count crossings that happen during rotation, but if the last crossing brings us to 0,
		//    that crossing IS the ending at 0 (don't double-count)
		timesAtZero := 0
		if endsAtZero {
			// Always count ending at 0
			if zeroCrossings > 0 {
				// If we crossed boundaries to get to 0, the last crossing IS the ending at 0
				// So count all crossings (the last one is the ending)
				timesAtZero = zeroCrossings
			} else {
				// No crossings, just ending at 0
				timesAtZero = 1
			}
		} else {
			// Count crossings only if we don't end at 0
			timesAtZero = zeroCrossings
			if dial == 0 && zeroCrossings <= 1 {
				// If we start at 0 and only cross 1 boundary, don't count it
				timesAtZero = 0
			}
		}
		
		// Count operations where dial equals zero (ends at 0) - separate count
		if endsAtZero {
			equalsZeroCount++
		}
		
		// For display: only show "during this rotation" if we cross boundaries AND don't end at 0
		// If we end at 0, don't show "during this rotation" (even if we crossed to get there)
		displayCrossings := 0
		if !endsAtZero {
			// Only show crossings if we don't end at 0
			displayCrossings = zeroCrossings
			if dial == 0 {
				// If we start at 0, only display if we cross more than 1 boundary
				if zeroCrossings <= 1 {
					displayCrossings = 0
				}
			}
		}
		
		// Update the total count of times dial points at 0
		zeroCrossingsCount += timesAtZero
		
		dial = newDial

		// Update running sum with total count (not just displayed)
		runningSumCrossings += timesAtZero

		// Print the rotation result with zero crossing info if applicable
		if displayCrossings > 0 {
			if displayCrossings == 1 {
				fmt.Printf("The dial is rotated %s%d to point at %d; during this rotation, it points at 0 once (running sum: %d).\n", op, num, dial, runningSumCrossings)
			} else {
				fmt.Printf("The dial is rotated %s%d to point at %d; during this rotation, it points at 0 %d times (running sum: %d).\n", op, num, dial, displayCrossings, runningSumCrossings)
			}
		} else if endsAtZero && timesAtZero > 0 {
			// Show running sum when ending at 0 (even if we don't show "during this rotation")
			fmt.Printf("The dial is rotated %s%d to point at %d (running sum: %d).\n", op, num, dial, runningSumCrossings)
		} else {
			fmt.Printf("The dial is rotated %s%d to point at %d.\n", op, num, dial)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Number of times dial equals zero: %d\n", equalsZeroCount)
	fmt.Printf("Number of zero crossings: %d\n", zeroCrossingsCount)
}

