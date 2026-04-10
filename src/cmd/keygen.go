/* kolibripad / cmd/keygen.go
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

var flagKeygenSize int
func init() {
	keygenCmd.Flags().IntVarP(&flagKeygenSize, "size", "s", 128, "specify length of generated pad")

	rootCmd.AddCommand(keygenCmd)
}

var keygenCmd = &cobra.Command{
	Use:   "keygen",
	Aliases: []string{"gen", "generate", "gen", "get", "k"},

	Short: "Generates a pseudo-random One Time Pad.",
	Long: "This command will generate a pseudo-random One Time Pad.",

	Example: ansi_gray + "# generate a pseudo-random one time pad:\n" +
		ansi_green + "kolibripad keygen\n" +
		ansi_gray + "# generate a pseudo-random one time password that is 1024 characters long:\n" +
		ansi_green + "kolibripad keygen --size 1024\n" + ansi_reset,

	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(otp.Keygen(uint(flagKeygenSize)))
	},
}

