package logic

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// manaba の未提出課題一覧ページの URL.
const notSubmittedListUrl = "https://room.chuo-u.ac.jp/ct/home_library_query"

// 未提出課題一覧の1行分.
type Assignment struct {
	Type   string // レポート, アンケート, 小テスト など
	Title  string
	Course string // コース名. 取得できなかった場合は空文字
	Url    string // 提出先 URL
}

// コーストップページへのリンク (例: course_1234567) にマッチする.
var courseTopHrefPattern = regexp.MustCompile(`^course_[0-9]+$`)

// 未提出課題一覧ページを取得し, 課題のリストをページの並び順で返す.
// 課題名はコースをまたいで重複し得るため, map ではなくスライスで返す.
func GetNotSubmittedAssignments(jar *cookiejar.Jar) ([]Assignment, error) {
	base, err := url.Parse(notSubmittedListUrl)
	if err != nil {
		return nil, fmt.Errorf("URL(%v) の解析に失敗しました: %v", notSubmittedListUrl, err)
	}

	client := &http.Client{Jar: jar}
	resp, err := client.Get(notSubmittedListUrl)
	if err != nil {
		return nil, fmt.Errorf("URL(%v) への GETリクエストに失敗しました: %v", notSubmittedListUrl, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("URL(%v) への GETリクエストが成功しませんでした: ステータス: %s", notSubmittedListUrl, resp.Status)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("HTML の解析に失敗しました: %v", err)
	}

	return createAssignmentsFromHTML(doc, base)
}

// htmlを解析して, 課題のリストを作る.
func createAssignmentsFromHTML(doc *goquery.Document, base *url.URL) ([]Assignment, error) {
	assignments := []Assignment{}

	// 表がないときに「0件」と誤って返さないため, 想定どおりのページかを先に確かめる.
	// 表はあって行がないときだけを「本当に 0 件」とみなす.
	if doc.Find("table.stdlist").Length() == 0 {
		return nil, fmt.Errorf("未提出課題一覧のページの形が想定と違います（一覧の表 table.stdlist が見つかりません）。" +
			"manaba の画面が変わったか, 別のページが返された可能性があります")
	}

	// 一覧テーブルの各行は <td>タイプ</td><td><div class="myassignments-title"><a href="...">タイトル</a></div>
	// <div class="mycourse-title"><a href="course_xxx">コース名</a></div></td>... という形.
	// 見出し行 (class="title") は飛ばす.
	var err error = nil
	doc.Find("table.stdlist tr").Not(".title").EachWithBreak(func(_ int, row *goquery.Selection) bool {
		typ := strings.TrimSpace(row.Find("td").First().Text())
		link := row.Find(".myassignments-title a").First()
		title := strings.TrimSpace(link.Text())
		if typ == "" || title == "" {
			err = fmt.Errorf("課題のタイプまたはタイトルが空です")
			return false
		}
		href, ok := link.Attr("href")
		if !ok {
			err = fmt.Errorf("課題(%v) に href 属性がありません", title)
			return false
		}
		ref, parseErr := url.Parse(strings.TrimSpace(href))
		if parseErr != nil {
			err = fmt.Errorf("課題(%v) の href(%v) の解析に失敗しました: %v", title, href, parseErr)
			return false
		}
		// href は相対 URL なので、一覧ページの URL を基準に絶対 URL へ解決する
		assignments = append(assignments, Assignment{
			Type:   typ,
			Title:  title,
			Course: findCourseName(row),
			Url:    base.ResolveReference(ref).String(),
		})
		return true
	})
	if err != nil {
		return nil, err
	}

	return assignments, nil
}

// 一覧の1行からコース名を取り出す. 見つからなければ空文字を返す.
// コース名は表示の補助情報なので, 取れなくてもエラーにはしない.
func findCourseName(row *goquery.Selection) string {
	if name := strings.TrimSpace(row.Find(".mycourse-title a").First().Text()); name != "" {
		return name
	}
	// クラス名が想定と異なる場合に備え, コーストップページへのリンクを探す
	name := ""
	row.Find("a").EachWithBreak(func(_ int, a *goquery.Selection) bool {
		href, _ := a.Attr("href")
		if courseTopHrefPattern.MatchString(strings.TrimSpace(href)) {
			name = strings.TrimSpace(a.Text())
			return false
		}
		return true
	})
	return name
}
