/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"maps"
	"slices"

	"manabacli/src/logic"

	"github.com/spf13/cobra"
)

var getreportCmd = &cobra.Command{
	Use:   "getreport <URL>",
	Short: "<URL>にはコースのレポートページのURLを指定してください. レポートの名前と提出先URLの一覧を取得します.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		jar, err := login()
		if err != nil {
			return err
		}

		url := args[0]
		reportNameToUrl, err := logic.GetReportNameToUrl(jar, url)
		if err != nil {
			return err
		}

		if len(reportNameToUrl) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "レポートはありません")
			return nil
		}
		// map の順番は実行ごとに変わるため, 名前順に並べて出力を毎回同じにする
		names := slices.Sorted(maps.Keys(reportNameToUrl))
		for _, name := range names {
			fmt.Fprintf(cmd.OutOrStdout(), "%s -> %s\n", name, reportNameToUrl[name])
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getreportCmd)
}
