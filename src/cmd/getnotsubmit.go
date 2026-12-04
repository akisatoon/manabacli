package cmd

import (
	"fmt"

	"manabacli/src/logic"

	"github.com/spf13/cobra"
)

var getnotsubmitCmd = &cobra.Command{
	Use:   "getnotsubmit",
	Short: "未提出課題の一覧を, タイプ・タイトル・コース名・提出先URLの形式で取得します.",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		jar, err := login()
		if err != nil {
			return err
		}

		assignments, err := logic.GetNotSubmittedAssignments(jar)
		if err != nil {
			return err
		}

		if len(assignments) == 0 {
			fmt.Println("未提出の課題はありません")
			return nil
		}
		for _, a := range assignments {
			if a.Course == "" {
				fmt.Printf("[%s] %s -> %s\n", a.Type, a.Title, a.Url)
			} else {
				fmt.Printf("[%s] %s (%s) -> %s\n", a.Type, a.Title, a.Course, a.Url)
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getnotsubmitCmd)
}
