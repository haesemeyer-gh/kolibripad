/* kolibripad / otp/main.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp

// tmp
var examplekey = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
var examplemsg = "Hey I am an Idiot lol lmao"
var examplecph = "_9föää7sf9dbRoN?Hü´C6;1lwV"

// array of all types on my typewriter
// for encryption: `len(keys)` is N
var keys = [88]rune{
	'1', '2', '3', '4', '5', '6', '7', '8', '9', '+', 'ß', '´',
	'q', 'w', 'e', 'r', 't', 'z', 'u', 'i', 'o', 'p', 'ü',
	'a', 's', 'd', 'f', 'g', 'h', 'j', 'k', 'l', 'ö', 'ä',
	'y', 'x', 'c', 'v', 'b', 'n', 'm', ',', '.', '-',
	';', '"', '=', '%', '&', '(', ')', '_', '§', '/', ':', '`',
	'Q', 'W', 'E', 'R', 'T', 'Z', 'U', 'I', 'O', 'P', 'Ü',
	'A', 'S', 'D', 'F', 'G', 'H', 'J', 'K', 'L', 'Ö', 'Ä',
	'Y', 'X', 'C', 'V', 'B', 'N', 'M', '?', '!', '\'',
}
var otherkey = 55 // '`' as replacement for any non-exitent keys

// replace some pre-defined characters and convert to []rune
func characterconversion(str string) []rune {
	var message = []rune(str)

	// replace some pre-defined characters
	for i := 0; i < len(message); i++ {
		switch message[i] {
		case ' ':
			message[i] = '_'
		case '0':
			message[i] = 'O'
		}
	}

	return message
}

// read input from stdin (pipe, file or interactive user input)
func input() []rune {
	// TODO accept user input
	return characterconversion(examplemsg)
}

// returns index of character
// stupid argument shit why is [88]rune not the same as []rune i hate it
func indexof(char rune, arr [len(keys)]rune) int {
	for i := 0; i < len(arr); i++ {
		if char == arr[i] {
			return i
		}
	}
	return otherkey
}

