package logic

import (
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestCreateAssignmentsFromHTML(t *testing.T) {
	html := `<html><body><table class="stdlist">
<tr class="title"><th>タイプ</th><th>タイトル</th><th>受付開始日時</th><th>受付終了日時</th></tr>
<tr>
  <td>レポート</td>
  <td>
    <div class="myassignments-title"><a href="course_111_report_222">第3回レポート</a></div>
    <div class="mycourse-title"><a href="course_111">数値計算</a></div>
  </td>
  <td>2026-12-01 09:00</td><td>2026-12-10 23:59</td>
</tr>
<tr>
  <td>アンケート</td>
  <td>
    <div class="myassignments-title"><a href="course_333_survey_444">授業アンケート</a></div>
    <div><a href="course_333">情報理論</a></div>
  </td>
  <td></td><td></td>
</tr>
<tr>
  <td>小テスト</td>
  <td><div class="myassignments-title"><a href="course_555_query_666">小テスト1</a></div></td>
  <td></td><td></td>
</tr>
</table></body></html>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("HTML の解析に失敗しました: %v", err)
	}
	base, _ := url.Parse("https://room.chuo-u.ac.jp/ct/home_library_query")

	got, err := createAssignmentsFromHTML(doc, base)
	if err != nil {
		t.Fatalf("createAssignmentsFromHTML がエラーを返しました: %v", err)
	}

	want := []Assignment{
		{Type: "レポート", Title: "第3回レポート", Course: "数値計算", Url: "https://room.chuo-u.ac.jp/ct/course_111_report_222"},
		{Type: "アンケート", Title: "授業アンケート", Course: "情報理論", Url: "https://room.chuo-u.ac.jp/ct/course_333_survey_444"},
		{Type: "小テスト", Title: "小テスト1", Course: "", Url: "https://room.chuo-u.ac.jp/ct/course_555_query_666"},
	}
	if len(got) != len(want) {
		t.Fatalf("件数が違います: got %d, want %d (%+v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d 件目が違います:\n got  %+v\n want %+v", i, got[i], want[i])
		}
	}
}
