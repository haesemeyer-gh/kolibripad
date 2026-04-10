/* kolibripad / otp/main.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp

// tmp
var examplekey = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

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

