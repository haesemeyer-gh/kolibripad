/* kolibripad / otp/encrypt.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp

// encrypt a plain text message
func Encrypt(msg, key string, allowShort bool) string {
	message := CharacterConversion(msg)
	pad := CharacterConversion(key)

	var ciphered = make([]rune, len(message))

	// handle key too short
	for len(pad) < len(message) {
		if !allowShort {
			return "Pad too short to encrypt message. Provide a longer key or use the --short flag."
		}

		// very simple and not elegant: just append the pad to itself until it's long enough.
		pad = []rune( string(pad) + string(pad) )
	}

	// encrypt message
	for i := 0; i < len(message); i++ {
		index := ( indexof(message[i], keys) + indexof(pad[i], keys) ) % len(keys)
		ciphered[i] = keys[index]
	}

	return string(ciphered)
}

