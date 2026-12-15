package cmd

// 各コマンドを偽 manaba (fakemanaba_test.go) に対して実行し, 出力と送られたリクエストを確かめる.
// 外部と通信しないので CI でも実行できる.

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// manabacli <args> を実行し, 標準出力の内容を返す.
func run(args ...string) (string, error) {
	var out bytes.Buffer
	deleteAll = false // フラグの値は前の実行から残るので, 毎回初期値に戻す
	rootCmd.SetArgs(args)
	rootCmd.SetOut(&out)
	rootCmd.SetErr(io.Discard)
	err := rootCmd.Execute()
	return out.String(), err
}

// アップロードするファイルを一時ディレクトリに作り, そのパスを返す.
func createFiles(t *testing.T, names ...string) []string {
	t.Helper()
	dir := t.TempDir()
	var paths []string
	for _, name := range names {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte("content of "+name), 0600))
		paths = append(paths, path)
	}
	return paths
}

func TestGetreport(t *testing.T) {
	newFakeManaba(t)

	out, err := run("getreport", reportListUrl)

	require.NoError(t, err)
	assert.Equal(t,
		"第1回レポート -> https://room.chuo-u.ac.jp/ct/course_1_report_2\n"+
			"第2回レポート -> https://room.chuo-u.ac.jp/ct/course_1_report_3\n",
		out)
}

func TestGetnotsubmit(t *testing.T) {
	newFakeManaba(t)

	out, err := run("getnotsubmit")

	require.NoError(t, err)
	assert.Equal(t,
		"[レポート] 第1回レポート (数値計算) -> https://room.chuo-u.ac.jp/ct/course_1_report_2\n"+
			"[アンケート] 授業アンケート -> https://room.chuo-u.ac.jp/ct/course_3_survey_4\n",
		out)
}

func TestUpload(t *testing.T) {
	fake := newFakeManaba(t)
	files := createFiles(t, "report.pdf", "appendix.png")

	out, err := run(append([]string{"upload", reportUrl}, files...)...)

	require.NoError(t, err)
	assert.Equal(t,
		"アップロードに成功しました: "+files[0]+"\n"+
			"アップロードに成功しました: "+files[1]+"\n",
		out)
	assert.Equal(t, []string{"report.pdf", "appendix.png"}, fake.uploaded)
	assert.Empty(t, fake.deleted, "upload は既存ファイルを削除しない")
	assert.False(t, fake.submitted, "upload は提出しない")
}

func TestUpload_FileNotFound(t *testing.T) {
	fake := newFakeManaba(t)
	files := createFiles(t, "report.pdf")

	_, err := run("upload", reportUrl, files[0], "not-exist.pdf")

	require.ErrorContains(t, err, "ファイルが見つかりません: not-exist.pdf")
	assert.Empty(t, fake.uploaded, "1つでもファイルが無ければアップロードを始めない")
}

func TestSubmit(t *testing.T) {
	fake := newFakeManaba(t)
	files := createFiles(t, "report.pdf")

	out, err := run("submit", reportUrl, files[0])

	require.NoError(t, err)
	assert.Equal(t,
		"アップロードに成功しました: "+files[0]+"\n"+
			"提出に成功しました: "+reportUrl+"\n",
		out)
	assert.Equal(t, []string{uploadedFileID1, uploadedFileID2}, fake.deleted, "アップロード済みのファイルをすべて削除する")
	assert.Equal(t, []string{"report.pdf"}, fake.uploaded)
	assert.True(t, fake.submitted)
}

func TestDelete(t *testing.T) {
	fake := newFakeManaba(t)

	out, err := run("delete", reportUrl, uploadedFileName2)

	require.NoError(t, err)
	assert.Equal(t, "削除に成功しました: "+uploadedFileName2+"\n", out)
	assert.Equal(t, []string{uploadedFileID2}, fake.deleted, "指定したファイルだけを削除する")
	assert.False(t, fake.submitted, "delete は提出しない")
}

func TestDelete_MultipleNames(t *testing.T) {
	fake := newFakeManaba(t)

	// 同じ名前を2回指定しても1回だけ削除する
	out, err := run("delete", reportUrl, uploadedFileName2, uploadedFileName1, uploadedFileName2)

	require.NoError(t, err)
	assert.Equal(t,
		"削除に成功しました: "+uploadedFileName2+"\n"+
			"削除に成功しました: "+uploadedFileName1+"\n",
		out)
	assert.Equal(t, []string{uploadedFileID2, uploadedFileID1}, fake.deleted)
}

func TestDelete_All(t *testing.T) {
	fake := newFakeManaba(t)

	out, err := run("delete", reportUrl, "--all")

	require.NoError(t, err)
	assert.Equal(t,
		"削除に成功しました: "+uploadedFileName1+"\n"+
			"削除に成功しました: "+uploadedFileName2+"\n",
		out)
	assert.Equal(t, []string{uploadedFileID1, uploadedFileID2}, fake.deleted)
}

func TestDelete_AllNoFiles(t *testing.T) {
	fake := newFakeManaba(t)
	fake.files = nil

	out, err := run("delete", reportUrl, "--all")

	require.NoError(t, err)
	assert.Equal(t, "アップロード済みのファイルはありません\n", out)
}

func TestDelete_TargetNotSpecified(t *testing.T) {
	// 認証情報がなくても引数のエラーになる = ログインより前に止まる
	t.Setenv("HOME", t.TempDir())

	_, err := run("delete", reportUrl)

	require.ErrorContains(t, err, "削除するファイル名を指定してください")
}

func TestDelete_NamesAndAll(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	_, err := run("delete", reportUrl, uploadedFileName1, "--all")

	require.ErrorContains(t, err, "同時に指定できません")
}

func TestDelete_NameNotFound(t *testing.T) {
	fake := newFakeManaba(t)

	_, err := run("delete", reportUrl, uploadedFileName1, "not-exist.pdf")

	require.ErrorContains(t, err, "not-exist.pdf はアップロードされていません")
	require.ErrorContains(t, err, uploadedFileName1+"\n  "+uploadedFileName2, "アップロード済みのファイル名を表示する")
	assert.Empty(t, fake.deleted, "1つでもファイルが無ければ何も削除しない")
}

func TestDelete_SameNameFiles(t *testing.T) {
	fake := newFakeManaba(t)
	fake.files = append(fake.files, fakeFile{deleteButtonPrefix + "12", uploadedFileName2})

	_, err := run("delete", reportUrl, uploadedFileName1, uploadedFileName2)

	require.ErrorContains(t, err, "1つに決まりません")
	assert.Empty(t, fake.deleted)
}

func TestDelete_AlreadySubmitted(t *testing.T) {
	fake := newFakeManaba(t)
	fake.submitted = true

	out, err := run("delete", reportUrl, "--all")

	require.ErrorContains(t, err, "提出済み")
	assert.NotContains(t, out, "アップロード済みのファイルはありません")
	assert.Empty(t, fake.deleted)
	assert.True(t, fake.submitted, "提出を勝手に取り消さない")
}

func TestFetch(t *testing.T) {
	newFakeManaba(t)

	out, err := run("fetch", materialUrl)

	require.NoError(t, err)
	assert.Equal(t, materialContent, out, "バイナリを加工せずにそのまま出力する")
}

func TestFetch_Redirect(t *testing.T) {
	newFakeManaba(t)

	out, err := run("fetch", materialRedirectUrl)

	require.NoError(t, err)
	assert.Equal(t, materialContent, out, "リダイレクト先の内容を出力する")
}

func TestFetch_NotFound(t *testing.T) {
	newFakeManaba(t)

	out, err := run("fetch", "https://room.chuo-u.ac.jp/ct/not_exist")

	require.ErrorContains(t, err, "404")
	// 偽 manaba は 404 のときこの本文を返す. エラーページの中身をファイルに保存してしまわないよう, 出力しない
	assert.NotContains(t, out, "404 page not found")
}

func TestFetch_NotAbsoluteUrl(t *testing.T) {
	newFakeManaba(t)

	_, err := run("fetch", "ct/course_1_page_5/lecture.pdf")

	require.ErrorContains(t, err, "完全な URL で指定してください")
}

// --- manaba の画面が想定と違うときに, 誤った結果を出さずにエラーにする ---

func TestGetnotsubmit_NoAssignments(t *testing.T) {
	fake := newFakeManaba(t)
	fake.noAssignments = true

	out, err := run("getnotsubmit")

	require.NoError(t, err)
	assert.Equal(t, "未提出の課題はありません\n", out)
}

func TestGetnotsubmit_UnexpectedPage(t *testing.T) {
	fake := newFakeManaba(t)
	fake.unexpectedPages = true

	out, err := run("getnotsubmit")

	require.ErrorContains(t, err, "ページの形が想定と違います")
	assert.NotContains(t, out, "未提出の課題はありません")
}

func TestGetreport_NoReports(t *testing.T) {
	fake := newFakeManaba(t)
	fake.noAssignments = true

	out, err := run("getreport", reportListUrl)

	require.NoError(t, err)
	assert.Equal(t, "レポートはありません\n", out)
}

func TestGetreport_UnexpectedPage(t *testing.T) {
	fake := newFakeManaba(t)
	fake.unexpectedPages = true

	out, err := run("getreport", reportListUrl)

	require.ErrorContains(t, err, "ページの形が想定と違います")
	assert.NotContains(t, out, "レポートはありません")
}

func TestUpload_UnexpectedPage(t *testing.T) {
	fake := newFakeManaba(t)
	fake.unexpectedPages = true
	files := createFiles(t, "report.pdf")

	out, err := run("upload", reportUrl, files[0])

	require.ErrorContains(t, err, "ページの形が想定と違います")
	assert.NotContains(t, out, "アップロードに成功しました")
	assert.Empty(t, fake.uploaded, "想定外のページにはアップロードしない")
}

func TestUpload_NotReflected(t *testing.T) {
	fake := newFakeManaba(t)
	fake.ignoreUploads = true
	files := createFiles(t, "report.pdf")

	out, err := run("upload", reportUrl, files[0])

	require.ErrorContains(t, err, "ファイルが増えていません")
	assert.NotContains(t, out, "アップロードに成功しました")
}

func TestDelete_NotReflected(t *testing.T) {
	fake := newFakeManaba(t)
	fake.ignoreDeletes = true

	out, err := run("delete", reportUrl, uploadedFileName1)

	require.ErrorContains(t, err, "削除できませんでした")
	assert.NotContains(t, out, "削除に成功しました")
}

func TestDelete_UnexpectedPage(t *testing.T) {
	fake := newFakeManaba(t)
	fake.unexpectedPages = true

	out, err := run("delete", reportUrl, "--all")

	require.ErrorContains(t, err, "ページの形が想定と違います")
	assert.NotContains(t, out, "アップロード済みのファイルはありません")
}

func TestDelete_FileNameNotReadable(t *testing.T) {
	fake := newFakeManaba(t)
	fake.hideFileNames = true

	_, err := run("delete", reportUrl, "--all")

	require.ErrorContains(t, err, "名前を読み取れません")
	assert.Empty(t, fake.deleted)
}

func TestSubmit_DeleteNotReflected(t *testing.T) {
	fake := newFakeManaba(t)
	fake.ignoreDeletes = true
	files := createFiles(t, "report.pdf")

	_, err := run("submit", reportUrl, files[0])

	require.ErrorContains(t, err, "削除できませんでした")
	assert.Empty(t, fake.uploaded, "古いファイルが残ったまま進めない")
	assert.False(t, fake.submitted, "古いファイルが残ったまま提出しない")
}

func TestSubmit_NotReflected(t *testing.T) {
	fake := newFakeManaba(t)
	fake.ignoreSubmit = true
	files := createFiles(t, "report.pdf")

	out, err := run("submit", reportUrl, files[0])

	require.ErrorContains(t, err, "提出済みになっていません")
	assert.NotContains(t, out, "提出に成功しました")
}

func TestLogin_WrongPassword(t *testing.T) {
	newFakeManaba(t)
	writeConfig(t, fakeUsername, "wrong-password")

	_, err := run("getnotsubmit")

	require.ErrorContains(t, err, "ログインに失敗しました: incorrect username or password")
}

func TestLogin_NoConfig(t *testing.T) {
	newFakeManaba(t)
	t.Setenv("HOME", t.TempDir())

	_, err := run("getnotsubmit")

	require.ErrorContains(t, err, "設定ファイルが見つかりません")
}
