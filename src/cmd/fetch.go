package cmd

import (
	"manabacli/src/logic"

	"github.com/spf13/cobra"
)

var fetchCmd = &cobra.Command{
	Use:   "fetch <URL>",
	Short: "ログインした状態で<URL>を取得し, 内容をそのまま標準出力に書き出します. ファイルは `> file.pdf` のようにリダイレクトで保存できます.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		jar, err := login()
		if err != nil {
			return err
		}
		return logic.Fetch(jar, args[0], cmd.OutOrStdout())
	},
}

func init() {
	rootCmd.AddCommand(fetchCmd)
}
