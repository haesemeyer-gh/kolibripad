/* kolibripad / otp/decrypt.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp

// decrypt a ciphered message
func Decrypt(msg, key string) string {
	ciphered := CharacterConversion(msg)
	pad := CharacterConversion(key)

	var message = make([]rune, len(ciphered))

	// handle key too short
	for len(pad) < len(ciphered) {
		pad = []rune( string(pad) + string(pad) )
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

