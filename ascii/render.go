package ascii

import (
	"os"
	"strings"
)

func ReadBanner(file string) ([]string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	return lines, nil
}

func BuildAsciiMap(lines []string) map[rune][]string {
	asciiMap := make(map[rune][]string)
	char := 32
	for i := 1; i < len(lines); i += 9 {
		asciiMap[rune(char)] = lines[i : i+8]
		char++
	}
	return asciiMap
}

func PrintAscii(text string, asciiMap map[rune][]string) string {
	var result strings.Builder

	lines := strings.Split(text, "\\n")

	for i, line := range lines {
		if line == "" {
			if i != 0 {
				result.WriteString("\n")
			}
			continue
		}

		for row := 0; row < 8; row++ {
			for _, char := range line {
				result.WriteString(asciiMap[char][row])
				}
			result.WriteString("\n")
				}
	}
	return result.String()
}