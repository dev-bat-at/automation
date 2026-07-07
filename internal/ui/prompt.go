package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"golang.org/x/term"
)

func Ask(label string) string {
	fmt.Printf("%s: ", label)
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func AskSecret(label string) string {
	fmt.Printf("%s: ", label)
	b, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return Ask(label + " (visible)")
	}
	return strings.TrimSpace(string(b))
}

func Confirm(label string) bool {
	answer := strings.ToLower(Ask(label + " [y/N]"))
	return answer == "y" || answer == "yes"
}

func PrintOK(msg string) {
	fmt.Println("✓", msg)
}

func PrintWarn(msg string) {
	fmt.Println("!", msg)
}

func PrintStep(msg string) {
	fmt.Println("→", msg)
}
