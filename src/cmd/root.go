/* kolibripad / cmd/root.go
 * One Time Pad Encryption Tool
 * AGPL-3.0-or-later
 * © 2026 haesemeyer <haesemeyer@mailbox.org>
 * codeberg.org/haesemeyer/kolibripad
 */

package cmd
import (
	"fmt"
	"github.com/spf13/cobra"
)

var ansi_reset = "\033[0m"
var ansi_red = "\033[31m"
var ansi_green = "\033[32m"
var ansi_yellow = "\033[33m"
var ansi_blue = "\033[34m"
var ansi_magenta = "\033[35m"
var ansi_cyan = "\033[36m"
var ansi_gray = "\033[37m"
var ansi_white = "\033[97m"

var rootCmd = &cobra.Command{
	Use:   "kolibripad",
	Short: "One Time Pad Encryption Tool",

	Long: ansi_green + "KolibriPad" + ansi_reset + " is a One Time Pad Encryption Tool.\n" +
		"It is free software licensed under " + ansi_cyan+ "AGPL-3.0-or-later" + ansi_reset + ".\n" +
		"development @ " + ansi_blue + "https://codeberg.org/haesemeyer/kolibripad" + ansi_reset,

	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(ansi_green + "KolibriPad" + ansi_reset + " is a One Time Pad Encryption Tool.")
		fmt.Println("It is free software licensed under " + ansi_cyan + "AGPL-3.0-or-later" + ansi_reset + ".")
		fmt.Println("development @ " + ansi_blue + "https://codeberg.org/haesemeyer/kolibripad" + ansi_reset)
	},
}

func Execute() error {
	return rootCmd.Execute()
}

