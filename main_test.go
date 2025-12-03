package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestL423Operation(t *testing.T) {
	// Test L423 operation starting from dial = 50
	// Expected: 50 - 423 = -373
	// After wrapping: if dial < 0, dial = 100 + dial = 100 + (-373) = -273
	// But -273 is still negative, so we need to handle this properly
	
	// Starting dial value
	dial := 50
	
	// Apply L423
	result := processDialOperation(dial, "L", 423)
	
	// Verify the result is in the valid range [0, 99]
	if result < 0 || result > 99 {
		t.Errorf("Result %d is out of valid range [0, 99]", result)
	}
	
	// Calculate expected value using proper modulo arithmetic
	// For negative numbers: ((dial % 100) + 100) % 100
	expected := ((50 - 423) % 100 + 100) % 100
	
	if result != expected {
		t.Errorf("L423 operation failed: got %d, expected %d", result, expected)
	}
	
	// Verify specific expected value
	// 50 - 423 = -373
	// -373 mod 100 = -373 + 400 = 27 (or using formula: ((-373 % 100) + 100) % 100 = (-73 + 100) % 100 = 27)
	expectedValue := 27
	if result != expectedValue {
		t.Errorf("L423 operation: got %d, expected %d", result, expectedValue)
	}
}

func TestR423Operation(t *testing.T) {
	// Test R423 operation starting from dial = 50
	// Expected: 50 + 423 = 473
	// After wrapping: 473 % 100 = 73
	
	// Starting dial value
	dial := 50
	
	// Apply R423
	result := processDialOperation(dial, "R", 423)
	
	// Verify the result is in the valid range [0, 99]
	if result < 0 || result > 99 {
		t.Errorf("Result %d is out of valid range [0, 99]", result)
	}
	
	// Calculate expected value using proper modulo arithmetic
	// For positive numbers > 99: dial % 100 wraps correctly
	expected := (50 + 423) % 100
	
	if result != expected {
		t.Errorf("R423 operation failed: got %d, expected %d", result, expected)
	}
	
	// Verify specific expected value
	// 50 + 423 = 473
	// 473 mod 100 = 73
	expectedValue := 73
	if result != expectedValue {
		t.Errorf("R423 operation: got %d, expected %d", result, expectedValue)
	}
}

func TestTwoLineFile(t *testing.T) {
	// Create a temporary file with R423 and R27
	tmpfile, err := os.CreateTemp("", "test-*.txt")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	defer tmpfile.Close()

	// Write test content
	content := "R423\nR27\n"
	if _, err := tmpfile.WriteString(content); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpfile.Close()

	// Process the file similar to main()
	file, err := os.Open(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to open temp file: %v", err)
	}
	defer file.Close()

	dial := 50
	zeroCount := 0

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
				t.Fatalf("Error parsing number from line '%s': %v", line, err)
			}
		} else if strings.HasPrefix(line, "R") {
			op = "R"
			numStr := line[1:]
			var err error
			num, err = strconv.Atoi(numStr)
			if err != nil {
				t.Fatalf("Error parsing number from line '%s': %v", line, err)
			}
		} else {
			t.Fatalf("Invalid line format: '%s'", line)
		}

		// Count zero crossings during this operation
		zeroCrossings := countZeroCrossings(dial, op, num)
		zeroCount += zeroCrossings

		// Apply the operation and handle wrapping
		dial = processDialOperation(dial, op, num)
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("Error reading file: %v", err)
	}

	// Verify expected results:
	// R423: 50 + 423 = 473, crosses boundaries at 100, 200, 300, 400 = 4 crossings
	//        After wrapping: 473 % 100 = 73
	// R27:  73 + 27 = 100, crosses boundary at 100 = 1 crossing
	//        After wrapping: 100 % 100 = 0
	// Total zero crossings: 4 + 1 = 5
	expectedZeroCount := 5
	if zeroCount != expectedZeroCount {
		t.Errorf("Zero count mismatch: got %d, expected %d", zeroCount, expectedZeroCount)
	}

	// Verify final dial value
	expectedDial := 0
	if dial != expectedDial {
		t.Errorf("Final dial value mismatch: got %d, expected %d", dial, expectedDial)
	}
}

func TestR350Operation(t *testing.T) {
	// Test R350 operation starting from dial = 50
	// Expected: 50 + 350 = 400, wraps to 0
	// This crosses boundaries at 100, 200, 300, 400 (4 crossings)
	// And ends at 0
	// Question: should we count 4 crossings + 1 ending = 5, or 3 crossings + 1 ending = 4?
	// The last crossing (400) brings us to 0, so maybe that crossing IS the ending at 0
	
	// Starting dial value
	dial := 50
	
	// Apply R350
	result := processDialOperation(dial, "R", 350)
	
	// Verify the result is in the valid range [0, 99]
	if result < 0 || result > 99 {
		t.Errorf("Result %d is out of valid range [0, 99]", result)
	}
	
	// Verify specific expected value
	// 50 + 350 = 400
	// 400 mod 100 = 0
	expectedValue := 0
	if result != expectedValue {
		t.Errorf("R350 operation: got %d, expected %d", result, expectedValue)
	}
	
	// Count zero crossings
	zeroCrossings := countZeroCrossings(dial, "R", 350)
	
	// Count times at zero using the correct logic
	endsAtZero := (result == 0)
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
	
	// R350: crosses boundaries at 100, 200, 300, 400 (4 crossings), ends at 0
	// The last crossing (400) brings us to 0, so that crossing IS the ending at 0
	// So we count: 4 crossings total (the last one is the ending)
	expectedTimesAtZero := 4
	if timesAtZero != expectedTimesAtZero {
		t.Errorf("R350 timesAtZero: got %d, expected %d (zeroCrossings=%d, endsAtZero=%v)", 
			timesAtZero, expectedTimesAtZero, zeroCrossings, endsAtZero)
	}
}

func TestR3EndingAtZero(t *testing.T) {
	// Test R3 operation starting from dial = 97
	// Expected: 97 + 3 = 100, wraps to 0
	// This crosses the 100 boundary to get to 0
	// Should count as 1 (the crossing IS the ending at 0)
	// And should update the running sum
	
	// Starting dial value
	dial := 97
	runningSum := 6091  // Starting running sum from the example
	
	// Count zero crossings
	zeroCrossings := countZeroCrossings(dial, "R", 3)
	
	// Apply the operation
	newDial := processDialOperation(dial, "R", 3)
	
	// Count times at zero using the correct logic
	endsAtZero := (newDial == 0)
	timesAtZero := 0
	if endsAtZero {
		if zeroCrossings > 0 {
			timesAtZero = zeroCrossings
		} else {
			timesAtZero = 1
		}
	} else {
		timesAtZero = zeroCrossings
		if dial == 0 && zeroCrossings <= 1 {
			timesAtZero = 0
		}
	}
	
	// Update running sum
	runningSum += timesAtZero
	
	// Verify dial ends at 0
	if newDial != 0 {
		t.Errorf("R3 operation: expected dial to end at 0, got %d", newDial)
	}
	
	// Verify zero crossings
	expectedZeroCrossings := 1  // Crosses 100 boundary
	if zeroCrossings != expectedZeroCrossings {
		t.Errorf("R3 zeroCrossings: got %d, expected %d", zeroCrossings, expectedZeroCrossings)
	}
	
	// Verify times at zero (should be 1: the crossing IS the ending)
	expectedTimesAtZero := 1
	if timesAtZero != expectedTimesAtZero {
		t.Errorf("R3 timesAtZero: got %d, expected %d (zeroCrossings=%d, endsAtZero=%v)", 
			timesAtZero, expectedTimesAtZero, zeroCrossings, endsAtZero)
	}
	
	// Verify running sum was updated
	expectedRunningSum := 6092  // 6091 + 1
	if runningSum != expectedRunningSum {
		t.Errorf("R3 running sum: got %d, expected %d (should add 1 for ending at 0)", 
			runningSum, expectedRunningSum)
	}
}

func TestR1000Operation(t *testing.T) {
	// Test R1000 operation starting from dial = 50
	// Expected: 50 + 1000 = 1050, wraps to 50
	// This crosses boundaries at 100, 200, 300, 400, 500, 600, 700, 800, 900, 1000 = 10 crossings
	// Since it doesn't end at 0, we count all 10 crossings
	// As mentioned: "if the dial were pointing at 50, a single rotation like R1000 would 
	// cause the dial to point at 0 ten times before returning back to 50!"
	
	// Starting dial value
	dial := 50
	
	// Count zero crossings
	zeroCrossings := countZeroCrossings(dial, "R", 1000)
	
	// Apply the operation
	newDial := processDialOperation(dial, "R", 1000)
	
	// Count times at zero using the correct logic
	endsAtZero := (newDial == 0)
	timesAtZero := 0
	if endsAtZero {
		if zeroCrossings > 0 {
			timesAtZero = zeroCrossings
		} else {
			timesAtZero = 1
		}
	} else {
		timesAtZero = zeroCrossings
		if dial == 0 && zeroCrossings <= 1 {
			timesAtZero = 0
		}
	}
	
	// Verify dial wraps back to 50
	if newDial != 50 {
		t.Errorf("R1000 operation: expected dial to wrap to 50, got %d", newDial)
	}
	
	// Verify zero crossings (should be 10)
	expectedZeroCrossings := 10
	if zeroCrossings != expectedZeroCrossings {
		t.Errorf("R1000 zeroCrossings: got %d, expected %d", zeroCrossings, expectedZeroCrossings)
	}
	
	// Verify times at zero (should be 10, since we don't end at 0)
	expectedTimesAtZero := 10
	if timesAtZero != expectedTimesAtZero {
		t.Errorf("R1000 timesAtZero: got %d, expected %d (zeroCrossings=%d, endsAtZero=%v)", 
			timesAtZero, expectedTimesAtZero, zeroCrossings, endsAtZero)
	}
	
	// Verify it doesn't end at 0
	if endsAtZero {
		t.Errorf("R1000: should not end at 0, but got newDial=%d", newDial)
	}
}

