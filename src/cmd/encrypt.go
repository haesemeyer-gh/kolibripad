/* kolibripad / cmd/encrypt.go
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

var flagEncryptPad string
var flagEncryptShort *bool
func init() {
	encryptCmd.Flags().StringVarP(&flagEncryptPad, "pad", "p", "", "one time pad (key)")
	if err := encryptCmd.MarkFlagRequired("pad"); err != nil { panic(err) }
	flagEncryptShort = encryptCmd.Flags().BoolP("short", "s", false, "allow keys that are too short")

	rootCmd.AddCommand(encryptCmd)
}

var encryptCmd = &cobra.Command{
	Use:   "encrypt",
	Aliases: []string{"enc", "e"},

	Short: "Encrypts plain text with One Time Pad",
	Long: "This command will encrypt plain-text input from STDIN with a given One Time Pad.",

	Example: ansi_gray + "# start interactive encryption:\n" +
		ansi_green + "kolibripad encrypt --pad 5eCRe7\n" +
		ansi_gray + "# encrypt *first line* of file\n" +
		ansi_green + "kolibripad encrypt --pad 5eCRe7 < myfile.txt\n" +
		ansi_gray + "# encrypt output from differeent command:\n" +
		ansi_green + "echo \"Goodbye cruel World... :(\" | kolibripad encrypt --pad 5eCRe7" + ansi_reset,

	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(otp.Encrypt(otp.Input(), flagEncryptPad, *flagEncryptShort))
	},
}

