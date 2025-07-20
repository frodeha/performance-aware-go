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
	files := []string{
		"listings/part_1/listing_0037_single_register_mov",
		"listings/part_1/listing_0038_many_register_mov",
		"listings/part_1/listing_0039_more_movs",
		"listings/part_1/listing_0040_challenge_movs",
		"listings/part_1/listing_0041_add_sub_cmp_jnz",
		// "listings/part_1/listing_0042_completionist_decode",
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

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			var expected []string
			{
				bb, err := os.ReadFile(fmt.Sprintf("%s.asm", file))
				require.NoError(t, err)
				expected = parse(string(bb))
			}

			var actual []string
			{
				b, err := os.ReadFile(file)
				require.NoError(t, err)

				instructions, err := parseInstructions(b)
				require.NoError(t, err)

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
