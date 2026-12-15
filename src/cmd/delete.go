package cmd

import (
	"errors"
	"fmt"

	"manabacli/src/logic"

	"github.com/spf13/cobra"
)

var deleteAll bool

var deleteCmd = &cobra.Command{
	Use:   "delete <URL> (<ファイル名>... | --all)",
	Short: "アップロード済み（未提出）のファイルを削除します",
	Args: func(cmd *cobra.Command, args []string) error {
		if err := cobra.MinimumNArgs(1)(cmd, args); err != nil {
			return err
		}
		// 誤って全部消さないよう, 削除する対象を必ず明示させる
		hasNames := len(args) > 1
		if !hasNames && !deleteAll {
			return errors.New("削除するファイル名を指定してください。すべて削除する場合は --all を付けてください")
		}
		if hasNames && deleteAll {
			return errors.New("ファイル名と --all は同時に指定できません")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		url := args[0]
		names := args[1:]
		out := cmd.OutOrStdout()

		jar, err := login()
		if err != nil {
			return err
		}
		targets, err := logic.GetDeletableFiles(jar, url)
		if err != nil {
			return err
		}
		if !deleteAll {
			// 途中まで削除して止まらないよう, 指定されたファイルがすべてあるかを先に確かめる
			if targets, err = logic.SelectFiles(targets, names); err != nil {
				return err
			}
		}
		if len(targets) == 0 {
			fmt.Fprintln(out, "アップロード済みのファイルはありません")
			return nil
		}
		for _, file := range targets {
			if err := logic.DeleteFile(jar, url, file); err != nil {
				return fmt.Errorf("削除に失敗しました (%s): %v", file.Name, err)
			}
			fmt.Fprintf(out, "削除に成功しました: %s\n", file.Name)
		}
		return nil
	},
}

func init() {
	deleteCmd.Flags().BoolVar(&deleteAll, "all", false, "アップロード済みのファイルをすべて削除する")
	rootCmd.AddCommand(deleteCmd)
}
