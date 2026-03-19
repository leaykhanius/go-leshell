package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func isExecutable(p string) (bool, string) {
	path, err := exec.LookPath(p)
	if err != nil {
		return false, path
	} else {
		return true, path
	}
}

func parseText(text string) []string {
	text = strings.TrimSpace(text)
	isInQuote := false
	isInDoubleQuote := false
	isEscaped := false
	isSpecial := false
	current := ""
	var args []string

	for _, char := range text {
		switch {
		case isEscaped:
			current += string(char)
			isEscaped = false
		case isSpecial && (char == '"' || char == '\\' || char == '$' || char == '`' || char == '\n'):
			current += string(char)
			isSpecial = false
		case isSpecial:
			current += "\\" + string(char)
			isSpecial = false
		case char == '"' && !isInDoubleQuote && !isInQuote:
			isInDoubleQuote = true
		case char == '"' && isInDoubleQuote && !isInQuote:
			isInDoubleQuote = false
		case char == '\'' && !isInQuote && !isInDoubleQuote:
			isInQuote = true
		case char == '\'' && isInQuote && !isInDoubleQuote:
			isInQuote = false
		case char == '\\' && !isInDoubleQuote && !isInQuote:
			isEscaped = true
		case char == '\\' && isInDoubleQuote && !isInQuote:
			isSpecial = true
		case char == ' ' && !isInQuote && !isInDoubleQuote:
			if current != "" {
				args = append(args, current)
				current = ""
			}
		default:
			current += string(char)
		}
	}
	if current != "" {
		args = append(args, current)
	}
	return args
}

func main() {

	reader := bufio.NewReader(os.Stdin)
	builtins := map[string]bool{
		"echo": true,
		"exit": true,
		"type": true,
		"pwd":  true,
		"cd":   true,
	}
	for {
		fmt.Print("$ ")
		text, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
		}
		input := parseText(text)
		if len(input) == 0 {
			continue
		}
		isRedirect := false
		errRedirect := false
		isAppend := false
		isErrAppend := false
		var redirectIndex int
		for i, arg := range input {
			if arg == ">" || arg == "1>" {
				isRedirect = true
				redirectIndex = i
			} else if arg == "2>" {
				errRedirect = true
				redirectIndex = i
			} else if arg == "1>>" || arg == ">>" {
				isAppend = true
				redirectIndex = i
			} else if arg == "2>>" {
				isErrAppend = true
				redirectIndex = i
			}
		}
		command := input[0]
		var stdout *os.File
		var cleanInput []string
		if isRedirect || errRedirect || isAppend || isErrAppend {
			cleanInput = input[:redirectIndex]
		} else {
			cleanInput = input[:]
		}
		if isRedirect {
			stdout, err = os.Create(input[redirectIndex+1])
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error creating file:", err)
			}
		} else {
			stdout = os.Stdout
		}
		var stderr *os.File
		if errRedirect {
			stderr, err = os.Create(input[len(input)-1])
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error creating file:", err)
			}
		} else {
			stderr = os.Stderr
		}
		if isAppend {
			stdout, err = os.OpenFile(input[redirectIndex+1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error opening append:", err)
			}
		}
		if isErrAppend {
			stderr, err = os.OpenFile(input[redirectIndex+1], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error creating file:", err)
			}
		}
		switch command {
		case "exit":
			os.Exit(0)
		case "echo":
			fmt.Fprintln(stdout, strings.Join(cleanInput[1:], " "))

		case "pwd":
			pwd, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(stderr, "Error getting current working directory:", err)
			}
			fmt.Fprintln(stdout, pwd)
		case "cd":
			if len(cleanInput) < 2 {
				fmt.Fprintln(os.Stderr, "Error parsing command:", command)
				continue
			}
			destDir := cleanInput[1]
			if cleanInput[1] == "~" {
				destDir = os.Getenv("HOME")
			}
			err := os.Chdir(destDir)
			if err != nil {
				fmt.Fprintln(stderr, fmt.Errorf("cd: %s: No such file or directory", destDir))
			}
		case "type":
			if len(cleanInput) < 2 {
				fmt.Fprintf(os.Stderr, "Invalid syntax")
			} else if builtins[cleanInput[1]] {
				fmt.Fprintf(stdout, "%s is a shell builtin\n", cleanInput[1])
			} else {
				ex, path := isExecutable(cleanInput[1])
				if !ex {
					fmt.Fprintf(stderr, "%s: not found\n", cleanInput[1])
				} else {
					fmt.Fprintln(stdout, cleanInput[1]+" is "+path)
				}
			}
		default:
			if ex, _ := isExecutable(command); ex {
				cmd := exec.Command(command, cleanInput[1:]...)
				cmd.Stdout = stdout
				cmd.Stderr = stderr
				cmd.Run()
			} else {
				fmt.Fprintln(stdout, command+": command not found")
			}
		}

	}
}
