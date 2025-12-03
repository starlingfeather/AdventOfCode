package main

import (
	"testing"
)

func TestR3Bug(t *testing.T) {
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
	
	t.Logf("Dial: %d, R3 -> %d", dial, newDial)
	t.Logf("zeroCrossings: %d", zeroCrossings)
	t.Logf("endsAtZero: %v", endsAtZero)
	t.Logf("timesAtZero: %d", timesAtZero)
	t.Logf("Running sum before: %d", runningSumCrossings)
	
	runningSumCrossings += timesAtZero
	
	t.Logf("Running sum after: %d (should be %d)", runningSumCrossings, 6091+timesAtZero)
	
	expectedRunningSum := 6092
	if runningSumCrossings != expectedRunningSum {
		t.Errorf("Running sum should be %d but got %d", expectedRunningSum, runningSumCrossings)
	}
}

