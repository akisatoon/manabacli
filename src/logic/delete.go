package logic

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"slices"
	"strings"
)

// 削除できるアップロード済みファイルの一覧を返す.
// 提出済みのときと, ファイル名を読み取れないときはエラーを返す. 違うファイルを消さないため.
func GetDeletableFiles(jar *cookiejar.Jar, reportUrl string) ([]UploadedFile, error) {
	state, err := GetReportPageState(jar, reportUrl)
	if err != nil {
		return nil, err
	}
	// 提出済みのページには削除ボタンがないため, 「ファイルがない」と区別する
	if state.Submitted {
		return nil, fmt.Errorf("URL(%v) は提出済みのため, ファイルを削除できません。"+
			"提出を取り消してから実行してください", reportUrl)
	}
	for _, file := range state.Files {
		if file.Name == "" {
			return nil, fmt.Errorf("URL(%v) のアップロード済みファイルの名前を読み取れません。"+
				"manaba の画面が変わった可能性があります", reportUrl)
		}
	}
	return state.Files, nil
}

// files から, 名前が names と完全に一致するファイルを選ぶ.
// 一致するファイルがない名前や, 1つに決まらない名前が1つでもあればエラーを返す.
func SelectFiles(files []UploadedFile, names []string) ([]UploadedFile, error) {
	var selected []UploadedFile
	for _, name := range names {
		var matched []UploadedFile
		for _, file := range files {
			if file.Name == name {
				matched = append(matched, file)
			}
		}
		switch {
		case len(matched) == 0 && len(files) == 0:
			return nil, fmt.Errorf("%s はアップロードされていません。アップロード済みのファイルはありません", name)
		case len(matched) == 0:
			return nil, fmt.Errorf("%s はアップロードされていません。アップロード済みのファイル:\n%s", name, listNames(files))
		case len(matched) > 1:
			return nil, fmt.Errorf("%s という名前のファイルが %d 個あり, 1つに決まりません", name, len(matched))
		}
		// 同じ名前が2回指定されても, 削除は1回だけにする
		if !slices.Contains(selected, matched[0]) {
			selected = append(selected, matched[0])
		}
	}
	return selected, nil
}

func listNames(files []UploadedFile) string {
	var lines []string
	for _, file := range files {
		lines = append(lines, "  "+file.Name)
	}
	return strings.Join(lines, "\n")
}

// アップロード済みのファイルを1つ削除し, レポート提出ページからなくなったことを確かめる.
func DeleteFile(jar *cookiejar.Jar, reportUrl string, file UploadedFile) error {
	before, err := GetReportPageState(jar, reportUrl)
	if err != nil {
		return err
	}
	if err := postDelete(jar, reportUrl, file.ID, before.sessionValue); err != nil {
		return err
	}
	after, err := GetReportPageState(jar, reportUrl)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(after.Files, func(f UploadedFile) bool { return f.ID == file.ID }) {
		return fmt.Errorf("URL(%v) のアップロード済みファイルを削除できませんでした"+
			"（削除後もページに残っています）。締切後や提出済みなどで削除できなかった可能性があります", reportUrl)
	}
	return nil
}

// アップロード済みのファイルをすべて削除し, 削除されたことを確かめる.
func DeleteAllFiles(jar *cookiejar.Jar, reportUrl string) error {
	state, err := GetReportPageState(jar, reportUrl)
	if err != nil {
		return err
	}
	for _, file := range state.Files {
		if err := DeleteFile(jar, reportUrl, file); err != nil {
			return err
		}
	}
	return nil
}

// 削除ボタンを押したときのフォームを送る.
// manaba ライブラリにはファイルを1つだけ削除する関数がないため, ここで送る.
func postDelete(jar *cookiejar.Jar, reportUrl, deleteButton, sessionValue string) error {
	if sessionValue == "" {
		return fmt.Errorf("URL(%v) のページに, 削除に必要な SessionValue1 がありません。"+
			"manaba の画面が変わった可能性があります", reportUrl)
	}

	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	for _, field := range [][2]string{
		{deleteButton, ""},
		{"manaba-form", "1"},
		{"SessionValue", "@1"},
		{"SessionValue1", sessionValue},
	} {
		if err := mw.WriteField(field[0], field[1]); err != nil {
			return fmt.Errorf("削除リクエストの作成に失敗しました: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		return fmt.Errorf("削除リクエストの作成に失敗しました: %v", err)
	}

	client := &http.Client{Jar: jar}
	resp, err := client.Post(reportUrl, mw.FormDataContentType(), body)
	if err != nil {
		return fmt.Errorf("URL(%v) への削除リクエストに失敗しました: %v", reportUrl, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("URL(%v) への削除リクエストが成功しませんでした: ステータス: %s", reportUrl, resp.Status)
	}
	return nil
}
