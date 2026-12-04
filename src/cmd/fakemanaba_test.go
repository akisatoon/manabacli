package cmd

// テスト用の偽 manaba.
//
// 本物の manaba と通信せずにコマンドを最初から最後まで動かすため, http.DefaultTransport を差し替えて
// すべての HTTP リクエストをこのファイルのハンドラで受ける. manaba ライブラリもこのリポジトリのコードも
// http.Client{Jar: jar} で通信しているので, どちらの通信もここに届く.
// ここで扱わない URL には 404 を返すため, テストが外部と通信することはない.
//
// 返す HTML は, manaba ライブラリとこのリポジトリのコードが読む部分だけを書いた最小限のもの.
// 本物の manaba の HTML が変わったかどうかは, 実サーバに対するテスト (go test -tags=live) で確かめる.

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

const (
	fakeUsername = "student"
	fakePassword = "secret"

	reportListUrl = "https://room.chuo-u.ac.jp/ct/course_1_report"
	reportUrl     = "https://room.chuo-u.ac.jp/ct/course_1_report_2"

	// 提出ページにアップロード済みのファイルを削除するときに送られるフォームの名前
	uploadedFileID = "RptSubmitFile_del_10"
)

// 偽 manaba が受け取った操作の記録. テストでコマンドが正しいリクエストを送ったかを確かめるために使う.
type fakeManaba struct {
	uploaded  []string // アップロードされたファイル名
	deleted   []string // 削除されたアップロード済みファイルの ID
	submitted bool     // 提出されたか
}

// 偽 manaba を用意し, 設定ファイルにテスト用の認証情報を書く.
// テストが終わると http.DefaultTransport は元に戻る.
func newFakeManaba(t *testing.T) *fakeManaba {
	t.Helper()
	writeConfig(t, fakeUsername, fakePassword)

	f := &fakeManaba{}
	orig := http.DefaultTransport
	http.DefaultTransport = handlerTransport{f.handler()}
	t.Cleanup(func() { http.DefaultTransport = orig })
	return f
}

// ~/.manabacli/config を一時ディレクトリに作る.
func writeConfig(t *testing.T, username, password string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".manabacli")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	content := fmt.Sprintf("username=%s\npassword=%s\n", username, password)
	if err := os.WriteFile(filepath.Join(dir, "config"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

// HTTP リクエストをネットワークに送らず, ハンドラに直接渡す http.RoundTripper.
type handlerTransport struct {
	handler http.Handler
}

func (h handlerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// リダイレクト後のリクエストは Host が空なので, 本物の Transport と同じく URL のホストを使う
	serverReq := req.Clone(req.Context())
	if serverReq.Host == "" {
		serverReq.Host = req.URL.Host
	}
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, serverReq)
	res := rec.Result()
	// manaba ライブラリはレスポンスの URL (res.Request.URL) でページ遷移を確認するため設定する
	res.Request = req
	return res, nil
}

func (f *fakeManaba) handler() http.Handler {
	mux := http.NewServeMux()

	// --- ログイン ---
	// manaba ライブラリの Login は次の順にページをたどる.
	// 1. manaba のホーム → 未ログインなのでログインページへリダイレクト
	// 2. ログインフォームを POST → 次のページへの meta refresh が返る
	// 3. SAML のページ → フォームを POST
	// 4. Cookie が発行され, manaba のホームへリダイレクト
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/home", func(w http.ResponseWriter, r *http.Request) {
		if !loggedIn(r) {
			http.Redirect(w, r, "https://gakunin-idp.c.chuo-u.ac.jp/pub/login.cgi", http.StatusFound)
			return
		}
		writeHTML(w, `<title>manaba</title>`)
	})
	mux.HandleFunc("GET gakunin-idp.c.chuo-u.ac.jp/pub/login.cgi", func(w http.ResponseWriter, r *http.Request) {
		writeHTML(w, `<title>Web Single Sign On System</title>
<form><input name="username"><input name="password"></form>`)
	})
	mux.HandleFunc("POST gakunin-idp.c.chuo-u.ac.jp/pub/login.cgi", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("username") != fakeUsername || r.FormValue("password") != fakePassword {
			writeHTML(w, `<title>Web Single Sign On System</title>
<div id="comment"><p>User Name or password is invalid</p></div>`)
			return
		}
		writeHTML(w, `<title>Untitled Document</title>
<meta http-equiv="refresh" content="0;URL=https://gakunin-idp.c.chuo-u.ac.jp/saml/saml2/idp/SSOService.php">`)
	})
	mux.HandleFunc("GET gakunin-idp.c.chuo-u.ac.jp/saml/saml2/idp/SSOService.php", func(w http.ResponseWriter, r *http.Request) {
		writeHTML(w, `<title>SAML 2.0 POST</title>
<form><input name="SAMLResponse" value="dummy"></form>`)
	})
	mux.HandleFunc("POST room.chuo-u.ac.jp/Shibboleth.sso/SAML2/POST", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "ok", Path: "/"})
		http.Redirect(w, r, "https://room.chuo-u.ac.jp/ct/home", http.StatusFound)
	})

	// --- ログイン後のページ ---
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/course_1_report", requireLogin(func(w http.ResponseWriter, r *http.Request) {
		writeHTML(w, `<title>レポート</title>
<table class="stdlist">
  <tr><td><h3 class="report-title"><a href="course_1_report_3">第2回レポート</a></h3></td></tr>
  <tr><td><h3 class="report-title"><a href="course_1_report_2">第1回レポート</a></h3></td></tr>
</table>`)
	}))
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/home_library_query", requireLogin(func(w http.ResponseWriter, r *http.Request) {
		writeHTML(w, `<title>未提出の課題</title>
<table class="stdlist">
  <tr class="title"><th>タイプ</th><th>タイトル</th></tr>
  <tr>
    <td>レポート</td>
    <td>
      <div class="myassignments-title"><a href="course_1_report_2">第1回レポート</a></div>
      <div class="mycourse-title"><a href="course_1">数値計算</a></div>
    </td>
  </tr>
  <tr>
    <td>アンケート</td>
    <td><div class="myassignments-title"><a href="course_3_survey_4">授業アンケート</a></div></td>
  </tr>
</table>`)
	}))

	// レポート提出ページ. アップロード・削除・提出はすべてこの URL への POST で行われる.
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/course_1_report_2", requireLogin(func(w http.ResponseWriter, r *http.Request) {
		writeHTML(w, `<title>第1回レポート</title>
<form>
  <input type="hidden" name="SessionValue1" value="session-value">
  <input class="inline" type="submit" name="`+uploadedFileID+`" value="削除">
</form>`)
	}))
	mux.HandleFunc("POST room.chuo-u.ac.jp/ct/course_1_report_2", requireLogin(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.FormValue("SessionValue1") != "session-value" {
			http.Error(w, "SessionValue1 がありません", http.StatusBadRequest)
			return
		}
		switch {
		case r.MultipartForm.File["RptSubmitFile"] != nil:
			f.uploaded = append(f.uploaded, r.MultipartForm.File["RptSubmitFile"][0].Filename)
		case r.MultipartForm.Value["action_ReportStudent_commitdone"] != nil:
			f.submitted = true
		case r.MultipartForm.Value[uploadedFileID] != nil:
			f.deleted = append(f.deleted, uploadedFileID)
		default:
			http.Error(w, "想定していないフォームです", http.StatusBadRequest)
			return
		}
		writeHTML(w, `<title>第1回レポート</title>`)
	}))

	return mux
}

func loggedIn(r *http.Request) bool {
	c, err := r.Cookie("session")
	return err == nil && c.Value == "ok"
}

// ログインしていないリクエストを拒否する. コマンドがログインしてからページを取得しているかを確かめるため.
func requireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !loggedIn(r) {
			http.Error(w, "ログインしていません", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func writeHTML(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, "<html><head><meta charset=\"utf-8\"></head><body>"+body+"</body></html>")
}
