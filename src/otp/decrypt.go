/* kolibripad / otp/decrypt.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp

// decrypt a ciphered message
func Decrypt() string {
	// get message TODO get key
	ciphered := input()
	pad := characterconversion(examplekey)

	var message = make([]rune, len(ciphered))

	// TODO key too short
	if len(pad) < len(ciphered) {
		return string(ciphered)
	}

	// decrypt message
	for i := 0; i < len(ciphered); i++ {
		index := ( indexof(ciphered[i], keys) - indexof(pad[i], keys) )
		for index < 0 {
			index += len(keys)
			index = index % len(keys)
		}
		message[i] = keys[index]
	}

	return string(message)
}

