package parser

import (
	"strings"
	"unicode"
)

// Parse splits the input string into arguments, handling quotes (' and "),
// backslash escapes, and isolating pipe characters (|) as separate tokens.
func Parse(input string) []string {
	var args []string
	var currentArg strings.Builder
	inSingleQuotes := false
	inDoubleQuotes := false
	inArg := false

	for i := 0; i < len(input); i++ {
		char := input[i]

		// 1. Single Quotes (Literal, no escaping inside)
		if inSingleQuotes {
			if char == '\'' {
				inSingleQuotes = false
			} else {
				currentArg.WriteByte(char)
				inArg = true
			}
			continue
		}

		// 2. Double Quotes (Allows escaping \ " $ \n)
		if inDoubleQuotes {
			if char == '"' {
				inDoubleQuotes = false
			} else if char == '\\' {
				if i+1 < len(input) {
					nextChar := input[i+1]
					if nextChar == '\\' || nextChar == '"' || nextChar == '$' || nextChar == '\n' {
						currentArg.WriteByte(nextChar)
						i++
					} else {
						currentArg.WriteByte('\\')
					}
					inArg = true
				} else {
					currentArg.WriteByte('\\')
					inArg = true
				}
			} else {
				currentArg.WriteByte(char)
				inArg = true
			}
			continue
		}

		// 3. Backslash (Outside quotes)
		if char == '\\' {
			if i+1 < len(input) {
				currentArg.WriteByte(input[i+1])
				i++
				inArg = true
			}
			continue
		}

		// 4. Start Quotes
		if char == '\'' {
			inSingleQuotes = true
			inArg = true
			continue
		}
		if char == '"' {
			inDoubleQuotes = true
			inArg = true
			continue
		}

		// 5. Pipe Separator
		if char == '|' {
			if inArg {
				args = append(args, currentArg.String())
				currentArg.Reset()
				inArg = false
			}
			args = append(args, "|")
			continue
		}

		// 6. Spaces
		if unicode.IsSpace(rune(char)) {
			if inArg {
				args = append(args, currentArg.String())
				currentArg.Reset()
				inArg = false
			}
			continue
		}

		// 7. Regular Character
		currentArg.WriteByte(char)
		inArg = true
	}

	if inArg {
		args = append(args, currentArg.String())
	}

	return args
}