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
	assert.Equal(t, []string{uploadedFileID}, fake.deleted, "アップロード済みのファイルを削除する")
	assert.Equal(t, []string{"report.pdf"}, fake.uploaded)
	assert.True(t, fake.submitted)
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
