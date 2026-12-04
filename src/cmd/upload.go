package cmd

import (
	"fmt"
	"io"
	"net/http/cookiejar"
	"os"

	"github.com/akisatoon1/manaba"
	"github.com/spf13/cobra"
)

var uploadCmd = &cobra.Command{
	Use:   "upload <URL> <ファイル名>...",
	Short: "ファイルを manaba にアップロードします",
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
		return uploadAll(cmd.OutOrStdout(), jar, url, filePaths)
	},
}

func init() {
	rootCmd.AddCommand(uploadCmd)
}

// ファイルを順番にアップロード
func uploadAll(out io.Writer, jar *cookiejar.Jar, url string, filePaths []string) error {
	for _, filePath := range filePaths {
		if err := manaba.UploadFile(jar, url, filePath); err != nil {
			return fmt.Errorf("アップロードに失敗しました (%s): %v", filePath, err)
		}
		fmt.Fprintf(out, "アップロードに成功しました: %s\n", filePath)
	}
	return nil
}

func validate(filePaths []string) error {
	// アップロード対象ファイルの存在確認（途中失敗を避けるため、全ファイルを先に検証する）
	for _, filePath := range filePaths {
		info, err := os.Stat(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("ファイルが見つかりません: %s", filePath)
			}
			return fmt.Errorf("ファイルを確認できません: %v", err)
		}
		if info.IsDir() {
			return fmt.Errorf("%s はディレクトリです。ファイルを指定してください", filePath)
		}
	}
	return nil
}
