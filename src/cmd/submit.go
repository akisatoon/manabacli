package cmd

import (
	"fmt"

	"manabacli/src/logic"

	"github.com/akisatoon1/manaba"
	"github.com/spf13/cobra"
)

var submitCmd = &cobra.Command{
	Use:   "submit <URL> <ファイル名>...",
	Short: "既存のアップロード済みファイルを削除し, 指定したファイルをアップロードして提出します",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]
		filePaths := args[1:]

		if err := validate(filePaths); err != nil {
			return err
		}
		jar, err := login()
		if err != nil {
			return err
		}

		// 指定したファイルだけを提出するため, アップロード済みのファイルを先に削除する
		if err := manaba.DeleteAllFiles(jar, url); err != nil {
			return fmt.Errorf("既存ファイルの削除に失敗しました: %v", err)
		}
		if err := uploadAll(cmd.OutOrStdout(), jar, url, filePaths); err != nil {
			return err
		}
		if err := logic.SubmitReport(jar, url); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "提出に成功しました: %s\n", url)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(submitCmd)
}
