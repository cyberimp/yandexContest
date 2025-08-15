package main

import "testing"

func Test_taskA(t *testing.T) {
	tests := []testCase{
		{"princess"},
		{"yandex"},
		{"veryLong"},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, runTest(tt, taskA),
		)
	}
}
