package logic

import (
	"fmt"
	"net/http/cookiejar"

	"github.com/akisatoon1/manaba"
)

// レポート提出ページの URL に対して提出を行い, 提出済みになったことを確かめる.
// アップロード済みのファイルをブラウザを開かずに提出できるようにするため.
func SubmitReport(jar *cookiejar.Jar, reportUrl string) error {
	if err := manaba.SubmitReports(jar, reportUrl); err != nil {
		return fmt.Errorf("URL(%v) の提出に失敗しました: %v", reportUrl, err)
	}
	state, err := GetReportPageState(jar, reportUrl)
	if err != nil {
		return err
	}
	if !state.Submitted {
		return fmt.Errorf("URL(%v) を提出しましたが, ページが提出済みになっていません。"+
			"締切後などで提出できなかった可能性があります", reportUrl)
	}
	return nil
}
