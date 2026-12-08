package logic

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
)

// ログイン済みの Cookie で URL を GET し, レスポンスボディを加工せずに w へ書き出す.
// 資料ページの解析やファイル名の決定は呼び出す側 (AI など) に任せるため, 取得以外のことはしない.
// バイナリ (PDF など) も壊さないよう, 文字列に変換せずにそのままコピーする.
// ステータスが 200 以外のときは, w に何も書かずにエラーを返す.
func Fetch(jar *cookiejar.Jar, rawUrl string, w io.Writer) error {
	u, err := url.Parse(rawUrl)
	if err != nil {
		return fmt.Errorf("URL(%v) の解析に失敗しました: %v", rawUrl, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("URL(%v) は http:// か https:// で始まる完全な URL で指定してください", rawUrl)
	}

	client := &http.Client{Jar: jar}
	resp, err := client.Get(u.String())
	if err != nil {
		return fmt.Errorf("URL(%v) への GETリクエストに失敗しました: %v", rawUrl, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("URL(%v) への GETリクエストが成功しませんでした: ステータス: %s", rawUrl, resp.Status)
	}

	if _, err := io.Copy(w, resp.Body); err != nil {
		return fmt.Errorf("URL(%v) の内容の書き出しに失敗しました: %v", rawUrl, err)
	}
	return nil
}
