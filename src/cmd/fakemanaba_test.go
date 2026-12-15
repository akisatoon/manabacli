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
	"slices"
	"strings"
	"testing"
)

const (
	fakeUsername = "student"
	fakePassword = "secret"

	reportListUrl = "https://room.chuo-u.ac.jp/ct/course_1_report"
	reportUrl     = "https://room.chuo-u.ac.jp/ct/course_1_report_2"

	// fetch で取得する資料ファイル. リダイレクトの先にある場合も試す
	materialUrl         = "https://room.chuo-u.ac.jp/ct/course_1_page_5/lecture.pdf"
	materialRedirectUrl = "https://room.chuo-u.ac.jp/ct/course_1_page_5/latest.pdf"

	// 提出ページにアップロード済みのファイル. ID は削除ボタンの name で, 削除するときに送られる
	deleteButtonPrefix = "action_ReportStudent_datadelete_rptdata"
	uploadedFileID1    = deleteButtonPrefix + "10"
	uploadedFileID2    = deleteButtonPrefix + "11"
	uploadedFileName1  = "old1.pdf"
	uploadedFileName2  = "old2.pdf"

	// 資料ファイルの中身. バイナリが壊れずに届くかを確かめるため, NUL や UTF-8 として不正なバイトを含める
	materialContent = "%PDF-1.4\x00\xff\xfe\x80binary\r\n"

	// manaba の画面が変わったときやエラー時に返る, 想定外のページ
	unexpectedPage = `<title>manaba</title><p>エラーが発生しました</p>`
)

// レポート提出ページにあるアップロード済みファイル.
type fakeFile struct {
	id   string // 削除ボタンの name
	name string
}

// 偽 manaba の状態と, 受け取った操作の記録. テストでコマンドが正しいリクエストを送ったかを確かめるために使う.
type fakeManaba struct {
	files     []fakeFile // レポート提出ページにあるアップロード済みファイル
	nextID    int        // 次にアップロードされたファイルに付ける ID の番号
	uploaded  []string   // アップロードされたファイル名
	deleted   []string   // 削除されたアップロード済みファイルの ID
	submitted bool       // 提出されたか

	// 想定外の動きをさせるための設定. manaba の画面が変わったときやエラー画面が返ったときを再現する.
	unexpectedPages bool // ログイン後のページをすべて想定外のページにする
	noAssignments   bool // 一覧ページの表を空にする（本当に 0 件のとき）
	ignoreUploads   bool // アップロードを受け付けても反映しない
	ignoreDeletes   bool // 削除を受け付けても反映しない
	ignoreSubmit    bool // 提出を受け付けても反映しない
	hideFileNames   bool // アップロード済みファイルの名前を表示しない
}

// 偽 manaba を用意し, 設定ファイルにテスト用の認証情報を書く.
// レポート提出ページには, アップロード済みのファイルが2つある状態から始める.
// テストが終わると http.DefaultTransport は元に戻る.
func newFakeManaba(t *testing.T) *fakeManaba {
	t.Helper()
	writeConfig(t, fakeUsername, fakePassword)

	f := &fakeManaba{
		files:  []fakeFile{{uploadedFileID1, uploadedFileName1}, {uploadedFileID2, uploadedFileName2}},
		nextID: 20,
	}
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
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/course_1_report", f.page(func(w http.ResponseWriter, r *http.Request) {
		if f.noAssignments {
			writeHTML(w, `<title>レポート</title><table class="stdlist"></table>`)
			return
		}
		writeHTML(w, `<title>レポート</title>
<table class="stdlist">
  <tr><td><h3 class="report-title"><a href="course_1_report_3">第2回レポート</a></h3></td></tr>
  <tr><td><h3 class="report-title"><a href="course_1_report_2">第1回レポート</a></h3></td></tr>
</table>`)
	}))
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/home_library_query", f.page(func(w http.ResponseWriter, r *http.Request) {
		if f.noAssignments {
			writeHTML(w, `<title>未提出の課題</title>
<table class="stdlist">
  <tr class="title"><th>タイプ</th><th>タイトル</th></tr>
</table>`)
			return
		}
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
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/course_1_report_2", f.page(func(w http.ResponseWriter, r *http.Request) {
		writeHTML(w, f.reportPage())
	}))
	mux.HandleFunc("POST room.chuo-u.ac.jp/ct/course_1_report_2", f.page(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if r.FormValue("SessionValue1") != "session-value" {
			http.Error(w, "SessionValue1 がありません", http.StatusBadRequest)
			return
		}
		// 削除ボタンの name がフォームにあれば, そのファイルの削除
		deleteID := ""
		for _, file := range f.files {
			if r.MultipartForm.Value[file.id] != nil {
				deleteID = file.id
				break
			}
		}
		switch {
		case r.MultipartForm.File["RptSubmitFile"] != nil:
			name := r.MultipartForm.File["RptSubmitFile"][0].Filename
			f.uploaded = append(f.uploaded, name)
			if !f.ignoreUploads {
				f.files = append(f.files, fakeFile{fmt.Sprintf("%s%d", deleteButtonPrefix, f.nextID), name})
				f.nextID++
			}
		case r.MultipartForm.Value["action_ReportStudent_commitdone"] != nil:
			if !f.ignoreSubmit {
				f.submitted = true
			}
		case deleteID != "":
			f.deleted = append(f.deleted, deleteID)
			if !f.ignoreDeletes {
				f.files = slices.DeleteFunc(f.files, func(file fakeFile) bool { return file.id == deleteID })
			}
		default:
			// 削除済みのファイルの削除など. 本物の manaba と同じく, エラーでも 200 でページを返す
		}
		writeHTML(w, f.reportPage())
	}))

	// --- 資料ファイル ---
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/course_1_page_5/lecture.pdf", requireLogin(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = io.WriteString(w, materialContent)
	}))
	mux.HandleFunc("GET room.chuo-u.ac.jp/ct/course_1_page_5/latest.pdf", requireLogin(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, materialUrl, http.StatusFound)
	}))

	return mux
}

// レポート提出ページの HTML. manaba ライブラリとこのリポジトリのコードが読むフォームだけを書く.
// 提出前はアップロード欄・ファイルの削除ボタン・提出ボタンがあり, 提出後は提出取消ボタンだけがある.
func (f *fakeManaba) reportPage() string {
	var b strings.Builder
	b.WriteString(`<title>第1回レポート</title>
<form>
  <input type="hidden" name="SessionValue1" value="session-value">
`)
	if f.submitted {
		b.WriteString(`  <input type="submit" name="action_ReportStudent_uncommitdone" value="提出取消(再提出する)">
`)
	} else {
		b.WriteString(`  <input type="file" name="RptSubmitFile">
  <input type="submit" name="action_ReportStudent_submitdone" value="アップロード">
`)
		for _, file := range f.files {
			// 本物と同じく, アイコンだけのリンクとファイル名のリンクがある
			href := "course_1_report_2_" + strings.TrimPrefix(file.id, deleteButtonPrefix) + "/" + file.name
			fmt.Fprintf(&b, `  <a href="%s"><img src="/icon-file1.gif"></a>
`, href)
			if !f.hideFileNames {
				fmt.Fprintf(&b, `  <a href="%s">%s</a>
`, href, file.name)
			}
			fmt.Fprintf(&b, `  <span title='%s : この レポートファイルを削除しますか？'
    ><input type=image
      name="%s"
      src="/button_delete.png" class="inline" title='削除'></span>
`, file.name, file.id)
		}
		b.WriteString(`  <input type="submit" name="action_ReportStudent_commitdone" value="提出">
`)
	}
	b.WriteString(`</form>`)
	return b.String()
}

// ログインが必要なページ. unexpectedPages のときは, 本来のページの代わりに想定外のページを返す.
func (f *fakeManaba) page(next http.HandlerFunc) http.HandlerFunc {
	return requireLogin(func(w http.ResponseWriter, r *http.Request) {
		if f.unexpectedPages {
			writeHTML(w, unexpectedPage)
			return
		}
		next(w, r)
	})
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
	_, _ = io.WriteString(w, "<html><head><meta charset=\"utf-8\"></head><body>"+body+"</body></html>")
}
