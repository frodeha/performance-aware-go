package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRead(t *testing.T) {
	tcs := []struct {
		name     string
		start    int
		count    int
		expected byte
	}{
		{name: "read from start", start: 0, count: 3, expected: byte(0b110)},
		{name: "read in middle", start: 3, count: 2, expected: byte(0b11)},
		{name: "read at end", start: 4, count: 4, expected: byte(0b1001)},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			b := byte(0b11011001)
			assert.Equal(t, tc.expected, readBits(b, tc.start, tc.count))
		})
	}

}
