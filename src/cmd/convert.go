/* kolibripad / cmd/convert.go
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
	rootCmd.AddCommand(convertCmd)
}

var convertCmd = &cobra.Command{
	Use:   "convert",
	Aliases: []string{"map", "cnv", "c"},

	Short: "Replaces characters with the ones used for encryption",
	Long: "This command will read input from STDIN and simply output it with any characters that would have to be replaced.\n" +
		"Same as encrypting or decrypting with a key that contains only the first possible character.",

	Example: ansi_gray + "# see what this text would look like if one were to encrypt and decrypt it again:\n" +
		ansi_green + "echo \"I wonder what thi$ would look like.\" | kolibripad convert\n" + ansi_reset,

	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(otp.Decrypt(otp.Input(), string(otp.FirstKey), false))
	},
}

