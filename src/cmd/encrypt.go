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

func init() {
	rootCmd.AddCommand(encryptCmd)
}

var encryptCmd = &cobra.Command{
	Use:   "encrypt",
	Aliases: []string{"enc", "e"},

	Short: "Encrypts plain text with One Time Pad",
	Long: "This command will encrypt plain-text input from STDIN with a given One Time Pad.",

	Example: ansi_gray + "# start interactive encryption:\n" +
		ansi_green + "kolibripad encrypt\n" +
		ansi_gray + "# encrypt *first line* of file\n" +
		ansi_green + "kolibripad encrypt < myfile.txt\n" +
		ansi_gray + "# encrypt output from differeent command:\n" +
		ansi_green + "echo \"Goodbye cruel World... :(\" | kolibripad encrypt" + ansi_reset,

	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(otp.Encrypt())
	},
}

