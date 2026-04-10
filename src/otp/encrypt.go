/* kolibripad / otp/encrypt.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp

// encrypt a plain text message
func Encrypt() string {
	// get message TODO get key
	message := input()
	pad := characterconversion(examplekey)

	var ciphered = make([]rune, len(message))

	// TODO key too short
	if len(pad) < len(message) {
		return string(message)
	}

	// encrypt message
	for i := 0; i < len(message); i++ {
		index := ( indexof(message[i], keys) + indexof(pad[i], keys) ) % len(keys)
		ciphered[i] = keys[index]
	}

	return string(ciphered)
}

