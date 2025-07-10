package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestE2E(t *testing.T) {
	tcs := []struct {
		InputFile    string
		ExpectedFile string
	}{
		{InputFile: TestFiles[0], ExpectedFile: fmt.Sprintf("%s.asm", TestFiles[0])},
		{InputFile: TestFiles[1], ExpectedFile: fmt.Sprintf("%s.asm", TestFiles[1])},
		{InputFile: TestFiles[2], ExpectedFile: fmt.Sprintf("%s.asm", TestFiles[2])},
		{InputFile: TestFiles[3], ExpectedFile: fmt.Sprintf("%s.asm", TestFiles[3])},
	}

	parse := func(input string) []string {
		var (
			output []string
			lines  = strings.Split(input, "\n")
		)

		for _, s := range lines {
			// Ignore comments and empty lines
			if !strings.HasPrefix(s, ";") && strings.TrimSpace(s) != "" {
				output = append(output, s)
			}
		}

		return output
	}

	for _, tc := range tcs {
		t.Run(tc.InputFile, func(t *testing.T) {
			var expected []string
			{
				bb, err := os.ReadFile(tc.ExpectedFile)
				assert.NoError(t, err)
				expected = parse(string(bb))
			}

			var actual []string
			{
				b, err := os.ReadFile(tc.InputFile)
				assert.NoError(t, err)

				instructions, err := parseInstructions(b)
				assert.NoError(t, err)

				w := new(bytes.Buffer)
				printInstructions(w, instructions)
				actual = parse(w.String())
			}

			require.Len(t, actual, len(expected))
			for idx := range actual {
				assert.Equal(t, expected[idx], actual[idx], "output does not match on line %d", idx+1)
			}
		})
	}
}
