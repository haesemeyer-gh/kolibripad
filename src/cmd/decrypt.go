/* kolibripad / cmd/decrypt.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package cmd
import (
	"fmt"
	"github.com/spf13/cobra"
	"haesemeyer/kolibripad/src/otp"
)

func init() {
	rootCmd.AddCommand(decryptCmd)
}

var decryptCmd = &cobra.Command{
	Use:   "decrypt",
	Aliases: []string{"dec", "d"},
	Short: "Decrypts ciphered Text with One Time Pad",
	Long: "This command will decrypt ciphered Input from STDIN with a given One Time Pad.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(otp.Decrypt())
	},
}

