/* kolibripad / otp/keygen.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package otp
import (
	"math/rand"
)

// generate a pseudo-random key
func Keygen(length uint) string {
	var key = make([]rune, length)

	for i := 0; i < len(key); i++ {
		key[i] = keys[ rand.Intn(len(keys)) ]
	}

	return string(key)
}

