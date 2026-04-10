/* kolibripad / otp/input.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp
import (
	"bufio"
	"os"
	"strings"
	"fmt"
)

// read input from stdin (pipe, file or interactive user input)
func input() []rune {
	// if runningg in interactive mode, prompt the user
	fi, _ := os.Stdin.Stat()
	if fi.Mode()&os.ModeCharDevice != 0 {
		fmt.Print("Input Message: ")
	}

	// read string
	r := bufio.NewReader(os.Stdin)
	input, _ := r.ReadString('\n')

	// remove trailing whitespace
	input = strings.TrimSpace(input)

	// convert characters and return
	return characterconversion(input)
}

