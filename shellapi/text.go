package shellapi

import (
	"fmt"
)

// Text manipulation utilities

// Echo returns text directly (no command execution)
func Echo(text string) string {
	return text
}

// Print prints text without command execution
func Print(text string) string {
	return text
}

// Printf returns formatted text  
func Printf(format string, args ...interface{}) (string, error) {
	// Convert args to strings and format
	formattedArgs := make([]interface{}, len(args))
	for i, arg := range args {
		formattedArgs[i] = fmt.Sprintf("%v", arg)
	}
	result := fmt.Sprintf(format, formattedArgs...)
	return result, nil
}

// PrintfNoNewline formats a string without newline
func PrintfNoNewline(format string, args ...interface{}) (string, error) {
	// Convert args to strings and format
	formattedArgs := make([]interface{}, len(args))
	for i, arg := range args {
		formattedArgs[i] = fmt.Sprintf("%v", arg)
	}
	result := fmt.Sprintf(format, formattedArgs...)
	return result, nil
}
