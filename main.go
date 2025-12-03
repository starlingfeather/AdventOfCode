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

// countZeroCrossings counts how many times the dial passes through zero (position 0)
// during a single rotation operation, excluding the starting position.
// Uses unwrapped values to detect when the rotation crosses 0, 100, -100, etc.
// (all representing the same dial position after modulo 100).
func countZeroCrossings(startDial int, op string, num int) int {
	var newDial int
	if op == "L" {
		newDial = startDial - num
	} else {
		newDial = startDial + num
	}

	// Simulate step-by-step: count when s%100 == 0 during rotation (excluding start)
	count := 0
	
	if newDial > startDial {
		// Forward: count multiples in (startDial, newDial]
		start := startDial + 1
		end := newDial
		for i := ((start + 99) / 100) * 100; i <= end; i += 100 {
			count++
		}
	} else if newDial < startDial {
		// Backward: count multiples in [newDial, startDial)
		// Find first multiple >= newDial
		firstMultiple := (newDial / 100) * 100
		if firstMultiple < newDial {
			// Round up to next multiple
			if newDial < 0 {
				firstMultiple = ((newDial - 99) / 100) * 100
			} else {
				firstMultiple += 100
			}
		}
		// Count all multiples in range
		for i := firstMultiple; i < startDial; i += 100 {
			count++
		}
	}
	
	return count
}

// Constants for zero-crossing logic
const (
	ONE_CROSSING = 1  // Threshold for single crossing special case
	ZERO_VALUE   = 0  // Dial value representing zero
)

// calculateTimesAtZero calculates the total number of times the dial points at zero
// during an operation, accounting for crossings and ending position.
//
// Business rules:
//   - If the dial ends at zero: count all crossings (the last crossing is the ending at zero)
//   - If the dial doesn't end at zero: count crossings, except for the special case
//     where we start at zero and cross 0 boundaries (don't count the starting position)
//
// Edge cases:
//   - Start at 0: If we start at 0 and cross 0 boundaries, don't count it (returns 0)
//   - End at 0: Always count ending at 0, which may be part of crossings or standalone
//   - Zero crossings: Special handling when start=0 and crossings==0
func calculateTimesAtZero(start int, zeroCrossings int, endsAtZero bool) int {
	if endsAtZero {
		// Always count ending at 0
		if zeroCrossings > 0 {
			// If we crossed boundaries to get to 0, the last crossing IS the ending at 0
			// So count all crossings (the last one is the ending)
			return zeroCrossings
		} else {
			// No crossings, just ending at 0
			return ONE_CROSSING
		}
	} else {
		// Count crossings only if we don't end at 0
		timesAtZero := zeroCrossings
		if start == ZERO_VALUE && zeroCrossings == 0 {
			// If we start at 0 and don't cross any boundaries, don't count the start position
			timesAtZero = ZERO_VALUE
		}
		return timesAtZero
	}
}

// shouldDisplayCrossings calculates how many zero crossings should be displayed
// in the output message for a rotation operation.
//
// Business rules:
//   - Only show crossings if we don't end at zero (ending at zero is shown separately)
//   - If we start at zero: only display if we cross more than one boundary
//   - If we start at zero and cross once or less: don't display (returns 0)
//
// Edge cases:
//   - Start at 0: Only display if crossings > 1 (single crossing from 0 is not displayed)
//   - End at 0: Never display crossings (ending at 0 is shown without "during this rotation")
//   - Single crossing: When start=0 and crossings<=1, return 0
func shouldDisplayCrossings(start int, zeroCrossings int, endsAtZero bool) int {
	if endsAtZero {
		// Don't show "during this rotation" if we end at 0
		return ZERO_VALUE
	}
	
	// Only show crossings if we don't end at 0
	displayCrossings := zeroCrossings
	if start == ZERO_VALUE {
		// If we start at 0, only display if we cross more than 1 boundary
		if zeroCrossings <= ONE_CROSSING {
			displayCrossings = ZERO_VALUE
		}
	}
	return displayCrossings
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
		
		// Calculate times at zero using helper function
		timesAtZero := calculateTimesAtZero(dial, zeroCrossings, endsAtZero)
		
		// Count operations where dial equals zero (ends at 0) - separate count
		if endsAtZero {
			equalsZeroCount++
		}
		
		// Calculate display crossings using helper function
		displayCrossings := shouldDisplayCrossings(dial, zeroCrossings, endsAtZero)
		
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

