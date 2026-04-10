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

var flagDecryptPad string
func init() {
	decryptCmd.Flags().StringVarP(&flagDecryptPad, "pad", "p", "", "one time pad (key)")
	if err := decryptCmd.MarkFlagRequired("pad"); err != nil { panic(err) }

	rootCmd.AddCommand(decryptCmd)
}

var decryptCmd = &cobra.Command{
	Use:   "decrypt",
	Aliases: []string{"dec", "d"},

	Short: "Decrypts ciphered text with One Time Pad",
	Long: "This command will decrypt ciphered input from STDIN with a given One Time Pad.",

	Example: ansi_gray + "# start interactive decryption:\n" +
		ansi_green + "kolibripad decrypt --pad 5eCRe7\n" +
		ansi_gray + "# decrypt *first line* of file\n" +
		ansi_green + "kolibripad decrypt --pad 5eCRe7 < myfile.txt\n" +
		ansi_gray + "# decrypt output from different command:\n" +
		ansi_green + "echo \"?Th1sIs3NcrYP73D!\" | kolibripad decrypt --pad 5eCRe7" + ansi_reset,

	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(otp.Decrypt(otp.Input(), flagDecryptPad))
	},
}

