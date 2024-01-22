package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	colorPtr := flag.String("color", "", "specify the color for the text")

	if os.Args[1] == "--color" {
		fmt.Println("Usage: go run . [OPTION] [STRING]")
		fmt.Println("EX: go run . --color=<color> <letters to be colored> something")
		return
	} else {
		flag.Parse()
	}

	file, err := os.Open("standard.txt")
	if err != nil {
		fmt.Println("Error:", err)
	}
	defer file.Close()

	asciiChrs := make(map[int][]string)
	dec := 31

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			dec++
		} else {
			asciiChrs[dec] = append(asciiChrs[dec], line)
		}
	}

	args := flag.Args()
	if len(os.Args) == 3 {
		arg := args[len(args)-1]
		arg = strings.ReplaceAll(arg, "\\n\\n", "\\n")

		if strings.Contains(arg, "\\n") {
			parts := strings.Split(arg, "\\n")
			for _, part := range parts {
				if len(strings.TrimSpace(part)) > 0 {
					applyColorAndPrint(part, asciiChrs, *colorPtr)

				}
			}

		} else {
			applyColorAndPrint(arg, asciiChrs, *colorPtr)
		}
	} else if len(os.Args) == 4 {
		arg1 := args[len(args)-2]
		arg2 := args[len(args)-1]

		if strings.Contains(arg2, "\\n") {
			parts := strings.Split(arg2, "\\n")
			for _, part := range parts {
				if len(strings.TrimSpace(part)) > 0 {
					applyColorAndPrintIfContained(arg1, part, asciiChrs, *colorPtr)

				}
			}

		} else {
			applyColorAndPrintIfContained(arg1, arg2, asciiChrs, *colorPtr)
		}

	}
}

func applyColorAndPrint(text string, asciiChrs map[int][]string, color string) {
	applyColor(color)

	for j := 0; j < len(asciiChrs[32]); j++ {
		for _, letter := range text {
			fmt.Print(asciiChrs[int(letter)][j])
		}
		fmt.Println()
	}

	fmt.Print("\033[0m")
}
func applyColorAndPrintIfContained(arg1, arg2 string, asciiChrs map[int][]string, color string) {
	for j := 0; j < len(asciiChrs[32]); j++ {
		if strings.Contains(arg2, arg1) {
			parts := strings.Fields(arg2)
			for _, part := range parts {
				if strings.Contains(part, arg1) {
					for _, letter := range part {
						if strings.ContainsRune(arg1, letter) {
							applyColor(color)
							fmt.Print(asciiChrs[int(letter)][j])
							fmt.Print("\033[0m")
						} else {
							fmt.Print(asciiChrs[int(letter)][j])
						}
					}
					fmt.Print(asciiChrs[32][j])
				} else {
					for _, letter := range part {
						fmt.Print(asciiChrs[int(letter)][j])
					}
					fmt.Print(asciiChrs[32][j])
				}
			}
		} else if !strings.Contains(arg2, arg1) {
			parts := strings.Fields(arg2)
			for _, part := range parts {
				for _, letter := range part {
					if strings.ContainsRune(arg1, letter) {
						applyColor(color)
						fmt.Print(asciiChrs[int(letter)][j])
						fmt.Print("\033[0m")
					} else {
						fmt.Print(asciiChrs[int(letter)][j])
					}
				}
				fmt.Print(asciiChrs[32][j])
			}
		}
		fmt.Println()
	}

}

func applyColor(color string) {
	switch color {
	case "red":
		fmt.Print("\033[31m")
	case "green":
		fmt.Print("\033[32m")
	case "yellow":
		fmt.Print("\033[33m")
	case "blue":
		fmt.Print("\033[34m")
	case "orange":
		fmt.Print("\033[38;5;208m")
	default:
		fmt.Print("\033[36m")
	}
}
