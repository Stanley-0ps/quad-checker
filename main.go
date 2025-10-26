package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if len(lines) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	width := len(lines[0])
	height := len(lines)

	// Validate all lines have same width
	for _, line := range lines {
		if len(line) != width {
			fmt.Println("Not a quad function")
			return
		}
	}

	var matches []string

	// Check each quad function
	if isQuadA(lines, width, height) {
		matches = append(matches, fmt.Sprintf("[quadA] [%d] [%d]", width, height))
	}
	if isQuadB(lines, width, height) {
		matches = append(matches, fmt.Sprintf("[quadB] [%d] [%d]", width, height))
	}
	if isQuadC(lines, width, height) {
		matches = append(matches, fmt.Sprintf("[quadC] [%d] [%d]", width, height))
	}
	if isQuadD(lines, width, height) {
		matches = append(matches, fmt.Sprintf("[quadD] [%d] [%d]", width, height))
	}
	if isQuadE(lines, width, height) {
		matches = append(matches, fmt.Sprintf("[quadE] [%d] [%d]", width, height))
	}

	if len(matches) == 0 {
		fmt.Println("Not a quad function")
	} else {
		sort.Strings(matches)
		fmt.Println(strings.Join(matches, " || "))
	}
}

func isQuadA(lines []string, width, height int) bool {
	if width < 1 || height < 1 {
		return false
	}

	for y, line := range lines {
		for x, char := range line {
			// Handle 1x1 case
			if width == 1 && height == 1 {
				return char == 'o'
			}
			// Handle 1xN case
			if width == 1 {
				if y == 0 || y == height-1 {
					if char != 'o' {
						return false
					}
				} else {
					if char != '|' {
						return false
					}
				}
				continue
			}
			// Handle Nx1 case
			if height == 1 {
				if x == 0 || x == width-1 {
					if char != 'o' {
						return false
					}
				} else {
					if char != '-' {
						return false
					}
				}
				continue
			}
			// Normal case
			if y == 0 || y == height-1 {
				if x == 0 || x == width-1 {
					if char != 'o' {
						return false
					}
				} else {
					if char != '-' {
						return false
					}
				}
			} else {
				if x == 0 || x == width-1 {
					if char != '|' {
						return false
					}
				} else {
					if char != ' ' {
						return false
					}
				}
			}
		}
	}
	return true
}

func isQuadB(lines []string, width, height int) bool {
	if width < 1 || height < 1 {
		return false
	}

	for y, line := range lines {
		for x, char := range line {
			// Handle 1x1 case
			if width == 1 && height == 1 {
				return char == '/'
			}
			// Handle 1xN case
			if width == 1 {
				if y == 0 {
					if char != '/' {
						return false
					}
				} else if y == height-1 {
					if char != '\\' {
						return false
					}
				} else {
					if char != '*' {
						return false
					}
				}
				continue
			}
			// Handle Nx1 case
			if height == 1 {
				if x == 0 {
					if char != '/' {
						return false
					}
				} else if x == width-1 {
					if char != '\\' {
						return false
					}
				} else {
					if char != '*' {
						return false
					}
				}
				continue
			}
			// Normal case
			if y == 0 {
				if x == 0 {
					if char != '/' {
						return false
					}
				} else if x == width-1 {
					if char != '\\' {
						return false
					}
				} else {
					if char != '*' {
						return false
					}
				}
			} else if y == height-1 {
				if x == 0 {
					if char != '\\' {
						return false
					}
				} else if x == width-1 {
					if char != '/' {
						return false
					}
				} else {
					if char != '*' {
						return false
					}
				}
			} else {
				if x == 0 || x == width-1 {
					if char != '*' {
						return false
					}
				} else {
					if char != ' ' {
						return false
					}
				}
			}
		}
	}
	return true
}

/*func isQuadC(lines []string, width, height int) bool {
	if width < 1 || height < 1 {
		return false
	}

	for y, line := range lines {
		for x, char := range line {
			// Handle 1x1 case
			if width == 1 && height == 1 {
				return char == 'A'
			}
			// Handle 1xN case
			if width == 1 {
				if y == 0 {
					if char != 'A' {
						return false
					}
				} else if y == height-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Handle Nx1 case
			if height == 1 {
				if x == 0 || x == width-1 {
					if char != 'A' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Normal case
			if y == 0 {
				if x == 0 || x == width-1 {
					if char != 'A' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else if y == height-1 {
				if x == 0 || x == width-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else {
				if x == 0 || x == width-1 {
					if char != 'B' {
						return false
					}
				} else {
					if char != ' ' {
						return false
					}
				}
			}
		}
	}
	return true
}*/

func isQuadC(lines []string, width, height int) bool {
	if width < 1 || height < 1 {
		return false
	}

	for y, line := range lines {
		for x, char := range line {
			// Handle 1x1 case
			if width == 1 && height == 1 {
				return char == 'A'
			}
			// Handle 1xN case
			if width == 1 {
				if y == 0 {
					if char != 'A' {
						return false
					}
				} else if y == height-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Handle Nx1 case
			if height == 1 {
				if x == 0 {
					if char != 'A' {
						return false
					}
				} else if x == width-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Normal case
			if y == 0 {
				if x == 0 {
					if char != 'A' {
						return false
					}
				} else if x == width-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else if y == height-1 {
				if x == 0 {
					if char != 'C' {
						return false
					}
				} else if x == width-1 {
					if char != 'A' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else {
				if x == 0 || x == width-1 {
					if char != 'B' {
						return false
					}
				} else {
					if char != ' ' {
						return false
					}
				}
			}
		}
	}
	return true
}

func isQuadD(lines []string, width, height int) bool {
	if width < 1 || height < 1 {
		return false
	}

	for y, line := range lines {
		for x, char := range line {
			// Handle 1x1 case
			if width == 1 && height == 1 {
				return char == 'A'
			}
			// Handle 1xN case
			if width == 1 {
				if y == 0 || y == height-1 {
					if char != 'A' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Handle Nx1 case
			if height == 1 {
				if x == 0 || x == width-1 {
					if char != 'A' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Normal case
			if y == 0 || y == height-1 {
				if x == 0 || x == width-1 {
					if char != 'A' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else {
				if x == 0 || x == width-1 {
					if char != 'B' {
						return false
					}
				} else {
					if char != ' ' {
						return false
					}
				}
			}
		}
	}
	return true
}

/*func isQuadE(lines []string, width, height int) bool {
	if width < 1 || height < 1 {
		return false
	}

	for y, line := range lines {
		for x, char := range line {
			// Handle 1x1 case
			if width == 1 && height == 1 {
				return char == 'A'
			}
			// Handle 1xN case
			if width == 1 {
				if y == 0 {
					if char != 'A' {
						return false
					}
				} else if y == height-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Handle Nx1 case
			if height == 1 {
				if x == 0 {
					if char != 'A' {
						return false
					}
				} else if x == width-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Normal case
			if y == 0 {
				if x == 0 {
					if char != 'A' {
						return false
					}
				} else if x == width-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else if y == height-1 {
				if x == 0 {
					if char != 'C' {
						return false
					}
				} else if x == width-1 {
					if char != 'A' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else {
				if x == 0 || x == width-1 {
					if char != 'B' {
						return false
					}
				} else {
					if char != ' ' {
						return false
					}
				}
			}
		}
	}
	return true
}*/

func isQuadE(lines []string, width, height int) bool {
	if width < 1 || height < 1 {
		return false
	}

	for y, line := range lines {
		for x, char := range line {
			// Handle 1x1 case
			if width == 1 && height == 1 {
				return char == 'A'
			}
			// Handle 1xN case
			if width == 1 {
				if y == 0 {
					if char != 'A' {
						return false
					}
				} else if y == height-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Handle Nx1 case
			if height == 1 {
				if x == 0 {
					if char != 'A' {
						return false
					}
				} else if x == width-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
				continue
			}
			// Normal case
			if y == 0 {
				if x == 0 {
					if char != 'A' {
						return false
					}
				} else if x == width-1 {
					if char != 'C' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else if y == height-1 {
				if x == 0 {
					if char != 'C' {
						return false
					}
				} else if x == width-1 {
					if char != 'A' {
						return false
					}
				} else {
					if char != 'B' {
						return false
					}
				}
			} else {
				if x == 0 || x == width-1 {
					if char != 'B' {
						return false
					}
				} else {
					if char != ' ' {
						return false
					}
				}
			}
		}
	}
	return true
}
