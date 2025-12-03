package main

import (
	"fmt"
)

func TestR3Bug() {
	// Simulate the exact scenario from input.txt
	dial := 97
	runningSumCrossings := 6091
	
	// L87 operation (already done, running sum is 6091)
	// Now do R3
	op := "R"
	num := 3
	
	zeroCrossings := countZeroCrossings(dial, op, num)
	newDial := processDialOperation(dial, op, num)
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
	
	fmt.Printf("Dial: %d, R3 -> %d\n", dial, newDial)
	fmt.Printf("zeroCrossings: %d\n", zeroCrossings)
	fmt.Printf("endsAtZero: %v\n", endsAtZero)
	fmt.Printf("timesAtZero: %d\n", timesAtZero)
	fmt.Printf("Running sum before: %d\n", runningSumCrossings)
	
	runningSumCrossings += timesAtZero
	
	fmt.Printf("Running sum after: %d (should be %d)\n", runningSumCrossings, 6091+timesAtZero)
	
	if runningSumCrossings != 6092 {
		fmt.Printf("BUG: Running sum should be 6092 but got %d\n", runningSumCrossings)
	}
}


