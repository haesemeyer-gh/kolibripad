/* kolibripad / otp/conversion.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp

// replace characters and convert to []rune
func CharacterConversion(str string) []rune {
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

