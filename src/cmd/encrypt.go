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
	Short: "Encrypts Plain Text with One Time Pad",
	Long: "This command will encrypt plain-text Input from STDIN with a given One Time Pad.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(otp.Encrypt())
	},
}

