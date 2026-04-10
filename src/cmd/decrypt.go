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

	Short: "Decrypts ciphered text with One Time Pad",
	Long: "This command will decrypt ciphered input from STDIN with a given One Time Pad.",

	Example: ansi_gray + "# start interactive decryption:\n" +
		ansi_green + "kolibripad decrypt\n" +
		ansi_gray + "# decrypt *first line* of file\n" +
		ansi_green + "kolibripad decrypt < myfile.txt\n" +
		ansi_gray + "# decrypt output from different command:\n" +
		ansi_green + "echo \"?Th1sIs3NcrYP73D!\" | kolibripad decrypt" + ansi_reset,

	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(otp.Decrypt())
	},
}

