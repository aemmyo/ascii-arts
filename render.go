package main

import "strings"

func render(input string, charMap map[string][]string) string {

	// strings.Builder is more memory efficient
	var Result strings.Builder

	inputLine := strings.ReplaceAll(input, "\\n", "\n")

	inputLines := strings.Split(inputLine, "\n")

	for i, line := range inputLines {
		if line == "" {
			// write a newline for empty lines
			if i < len(inputLines)-1 {
				Result.WriteString("\n")
			}
			continue
		}

		for row := 0; row <= 7; row++ {
			// for each row, write that row of every character in the line side by side
			for _, char := range line {
				charStr := string(char)
				artLines := charMap[charStr]
				Result.WriteString(artLines[row])
			}
			Result.WriteString("\n")
		}
	}

	return Result.String()
}					