package logic

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"

	"github.com/PuerkitoBio/goquery"
	"github.com/akisatoon1/manaba"
)

// manaba は失敗時のエラー画面も HTTP 200 で返すことがあり, manaba ライブラリは 200 なら成功とみなす.
// そのため, 削除・アップロード・提出のあとにレポート提出ページを取り直し, 操作が反映されたかを確かめる.
//
// ページの判定に使う目印は, manaba ライブラリが削除・アップロード・提出で送っているフォームの名前.
const (
	uploadFileField    = "RptSubmitFile"                     // アップロードするファイルの入力欄
	uploadButton       = "action_ReportStudent_submitdone"   // 「アップロード」ボタン
	submitButton       = "action_ReportStudent_commitdone"   // 「提出」ボタン
	cancelSubmitButton = "action_ReportStudent_uncommitdone" // 「提出取消(再提出する)」ボタン. 提出済みのときだけある
)

// 削除の繰り返し回数の上限. 削除が反映されないときに無限に繰り返さないため.
const maxDeleteAttempts = 20

// レポート提出ページの状態.
type ReportPageState struct {
	Submitted bool     // 提出済みか
	FileIDs   []string // アップロード済みファイルの削除ボタンの name
}

// レポート提出ページを取得し, 状態を返す.
// レポート提出ページの目印が見つからなければエラーを返す.
func GetReportPageState(jar *cookiejar.Jar, reportUrl string) (ReportPageState, error) {
	client := &http.Client{Jar: jar}
	resp, err := client.Get(reportUrl)
	if err != nil {
		return ReportPageState{}, fmt.Errorf("URL(%v) への GETリクエストに失敗しました: %v", reportUrl, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ReportPageState{}, fmt.Errorf("URL(%v) への GETリクエストが成功しませんでした: ステータス: %s", reportUrl, resp.Status)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return ReportPageState{}, fmt.Errorf("HTML の解析に失敗しました: %v", err)
	}

	state, err := parseReportPageState(doc)
	if err != nil {
		return ReportPageState{}, fmt.Errorf("URL(%v): %v", reportUrl, err)
	}
	return state, nil
}

func parseReportPageState(doc *goquery.Document) (ReportPageState, error) {
	isReportPage := false
	for _, name := range []string{uploadFileField, uploadButton, submitButton, cancelSubmitButton} {
		if doc.Find(fmt.Sprintf("[name=%q]", name)).Length() > 0 {
			isReportPage = true
			break
		}
	}
	if !isReportPage {
		return ReportPageState{}, fmt.Errorf("レポート提出ページの形が想定と違います" +
			"（アップロード欄・提出ボタン・提出取消ボタンのどれも見つかりません）。" +
			"URL が違うか, manaba の画面が変わった可能性があります")
	}

	state := ReportPageState{
		Submitted: doc.Find(fmt.Sprintf("[name=%q]", cancelSubmitButton)).Length() > 0,
	}
	// manaba ライブラリと同じく, input.inline の name をアップロード済みファイルの ID とみなす
	doc.Find("input.inline").Each(func(_ int, s *goquery.Selection) {
		if name, ok := s.Attr("name"); ok {
			state.FileIDs = append(state.FileIDs, name)
		}
	})
	return state, nil
}

// アップロード済みのファイルをすべて削除し, 削除されたことを確かめる.
// 削除が一部しか反映されない場合に備え, 減っていることを確かめながら, ファイルがなくなるまで繰り返す.
func DeleteAllFiles(jar *cookiejar.Jar, reportUrl string) error {
	for range maxDeleteAttempts {
		state, err := GetReportPageState(jar, reportUrl)
		if err != nil {
			return err
		}
		if len(state.FileIDs) == 0 {
			return nil
		}
		if err := manaba.DeleteAllFiles(jar, reportUrl); err != nil {
			return fmt.Errorf("URL(%v) のファイル削除に失敗しました: %v", reportUrl, err)
		}
		after, err := GetReportPageState(jar, reportUrl)
		if err != nil {
			return err
		}
		if len(after.FileIDs) >= len(state.FileIDs) {
			return fmt.Errorf("URL(%v) のアップロード済みファイルを削除できませんでした"+
				"（削除後も %d 個残っています）。提出済みの場合は, 提出を取り消してから実行してください",
				reportUrl, len(after.FileIDs))
		}
	}
	return fmt.Errorf("URL(%v) のアップロード済みファイルを %d 回削除しても, なくなりませんでした", reportUrl, maxDeleteAttempts)
}

// ファイルを1つアップロードし, レポート提出ページのファイルが1つ増えたことを確かめる.
func UploadFile(jar *cookiejar.Jar, reportUrl string, filePath string) error {
	before, err := GetReportPageState(jar, reportUrl)
	if err != nil {
		return err
	}
	if err := manaba.UploadFile(jar, reportUrl, filePath); err != nil {
		return err
	}
	after, err := GetReportPageState(jar, reportUrl)
	if err != nil {
		return err
	}
	if len(after.FileIDs) != len(before.FileIDs)+1 {
		return fmt.Errorf("アップロード後のページでファイルが増えていません（前: %d 個, 後: %d 個）。"+
			"締切後や提出済みなどでアップロードできなかった可能性があります",
			len(before.FileIDs), len(after.FileIDs))
	}
	return nil
}
