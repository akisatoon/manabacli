# manaba CLI

[`github.com/akisatoon1/manaba`](https://github.com/akisatoon1/manaba) ライブラリを使って、
コマンドラインから manabaのレポート提出ページにファイルをアップロードする CLI です。

## 使い方

`manabacli` はサブコマンド形式です。以下のコマンドが利用できます。

| コマンド | 説明 |
| --- | --- |
| `upload` | ファイルを manaba のレポート提出ページにアップロードします |
| `submit` | 既存のアップロード済みファイルを削除し、指定ファイルをアップロードして提出します |
| `delete` | アップロード済み（未提出）のファイルを削除します |
| `getreport` | コースのレポートページから、レポート名と提出先 URL の一覧を取得します |
| `getnotsubmit` | 未提出課題の一覧を、タイプ・タイトル・コース名・提出先 URL の形式で取得します |
| `fetch` | ログインした状態で URL を取得し、内容をそのまま標準出力に書き出します（資料のダウンロードなど） |

### upload — ファイルをアップロードする

```
manabacli upload <URL> <ファイル名>...
```

- `<URL>`: 提出先の manaba レポート提出ページ URL
- `<ファイル名>`: manaba にアップロードするローカルファイルのパス（スペース区切りで複数指定できます）

例:

```
manabacli upload https://manaba.example.ac.jp/ct/course_xxxx_report_yyyy report.pdf
```

複数ファイルをまとめてアップロードする例:

```
manabacli upload https://manaba.example.ac.jp/ct/course_xxxx_report_yyyy report.pdf appendix.png slides.pptx
```

成功すると、アップロードしたファイルごとに `アップロードに成功しました: report.pdf` と表示されます。
（指定したファイルは先にすべて存在確認され、1つでも見つからなければアップロードを開始せず終了します。）
（`upload` はアップロードのみを行い、提出は実行しません。提出まで行う場合は `submit` を使ってください。）

### submit — ファイルを提出する

```
manabacli submit <URL> <ファイル名>...
```

引数は `upload` と同じです。以下の順に処理します。

1. 指定したファイルがすべて存在するか確認する
2. 提出ページにアップロード済みのファイルをすべて削除する
3. 指定したファイルをアップロードする
4. 提出する

指定したファイルだけが提出されます。成功すると `提出に成功しました: <URL>` と表示されます。

```
manabacli submit https://manaba.example.ac.jp/ct/course_xxxx_report_yyyy report.pdf
```

### delete — アップロード済みのファイルを削除する

`upload` でアップロードした、まだ提出していないファイルを取り消します。

```
manabacli delete <URL> <ファイル名>...
manabacli delete <URL> --all
```

- `<URL>`: manaba レポート提出ページ URL（`upload` と同じ）
- `<ファイル名>`: 提出ページに表示されているファイル名（スペース区切りで複数指定できます）
- `--all`: アップロード済みのファイルをすべて削除します

例:

```
manabacli delete https://manaba.example.ac.jp/ct/course_xxxx_report_yyyy report.pdf
```

成功すると、ファイルごとに `削除に成功しました: report.pdf` と表示されます。

- 削除前の確認はありません。
- 指定した名前のファイルが1つでも見つからないときや、同じ名前のファイルが複数あるときは、何も削除せずにエラーで終了します。
- 提出済みのレポートのファイルは削除できません。提出の取り消しも行いません。

### getreport — レポート一覧を取得する

提出先のレポート提出ページ URL が分からないときに使います。コースのレポートページ URL を渡すと、
レポート名と提出先 URL の一覧を `レポート名 -> URL` の形式で出力します。ここで得た URL を
`upload` コマンドに渡してファイルをアップロードできます。

```
manabacli getreport <URL>
```

- `<URL>`: コースのレポートページ URL

例:

```
manabacli getreport https://manaba.example.ac.jp/ct/course_xxxx_report
```

### getnotsubmit — 未提出課題の一覧を取得する

manaba の未提出課題一覧ページから、全コースの未提出課題を `[タイプ] タイトル (コース名) -> URL` の形式で出力します。
コース名を取得できなかった課題は `(コース名)` を省いて出力します。
引数はありません。受付終了済みの課題も、manaba の一覧に表示されていればそのまま出力します。
未提出の課題が無い場合は `未提出の課題はありません` と表示します。

```
manabacli getnotsubmit
```

出力例:

```
[レポート] レポート課題１ (数値計算) -> https://manaba.example.ac.jp/ct/course_xxxx_report_yyyy
[アンケート] 授業アンケート (情報理論) -> https://manaba.example.ac.jp/ct/course_xxxx_survey_yyyy
```

### fetch — URL の内容を取得する

ログインした状態で URL を取得し、届いた内容を加工せずに標準出力へ書き出します。
manaba のページはログインが必要なので、curl などでは直接取得できません。その代わりに使います。

```
manabacli fetch <URL>
```

- `<URL>`: 取得する URL。`https://` から始まる完全な URL で指定します（`ct/course_xxxx` のような URL の一部は受け付けません）

HTML のページならそのまま HTML が出ます。PDF・`.py`・`.c` などのファイルは、リダイレクトで保存できます。

```
manabacli fetch https://manaba.example.ac.jp/ct/course_xxxx_page > page.html
manabacli fetch https://manaba.example.ac.jp/ct/xxxx/lecture3.pdf > lecture3.pdf
```

- ページの解析やファイル名の決定はしません。資料の URL を探すときは、ページの HTML を `fetch` で取得してリンクを読み取ってください（AI に任せる想定です）。
- リダイレクトは自動でたどります。
- ステータスが 200 以外のときは、標準出力に何も書かずにエラーで終了します（終了コード 1）。

## 認証情報の設定

`~/.manabacli/config`というファイルを作成し、manaba のユーザー名・パスワードを保存します。

ファイルの作成
```
mkdir -p ~/.manabacli && touch ~/.manabacli/config && chmod 600 ~/.manabacli/config
```

ファイルの中身
```
username=あなたのユーザー名
password=あなたのパスワード
```

- 1行1項目の `key=value` 形式です。
- `#` で始まる行と空行は無視されます。
- パスワードは平文で保存されるため、`chmod 600` でファイル権限を制限することを推奨します。

## 学校の PC にインストールする方法

Go をインストールできない・管理者権限（sudo）が使えない学校の PC でも、
[Releases](https://github.com/akisatoon1/manabacli/releases) に置いてあるビルド済みバイナリを
ダウンロードして PATH を通すだけで利用できます。

1. **バイナリをダウンロードする。** ホームディレクトリ配下の `~/.local/bin`（無ければ作成）に
   最新リリースの `manabacli` を保存します。

   ```
   mkdir -p ~/.local/bin
   curl -L -o ~/.local/bin/manabacli https://github.com/akisatoon1/manabacli/releases/latest/download/manabacli
   chmod +x ~/.local/bin/manabacli
   ```

   `curl` が使えない場合は、ブラウザで [Releases](https://github.com/akisatoon1/manabacli/releases)
   を開き、最新リリースの `manabacli` を `~/.local/bin/` に保存して `chmod +x ~/.local/bin/manabacli` を実行してください。

2. **`~/.local/bin` に PATH を通す。** シェルの設定ファイル（bash なら `~/.bashrc`、zsh なら `~/.zshrc`）に
   次の1行を追記します。管理者権限は不要です。

   ```
   echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
   ```

   追記したら設定を再読み込みします（または端末を開き直します）。

   ```
   source ~/.bashrc
   ```

3. **確認する。** どこからでも `manabacli` コマンドが実行できれば成功です。

   ```
   manabacli
   ```

   Usage が表示されればインストール完了です。あとは「[認証情報の設定](#認証情報の設定)」を済ませれば使えます。

> ダウンロードしたバイナリは Linux 向けです。後でアップデートするときは、同じ手順で `~/.local/bin/manabacli` を上書きしてください。

## ビルド

Go 1.22 以上が必要です。

```
go build -o manabacli .
```

生成された `manabacli` バイナリを PATH の通った場所に置くと、どこからでも実行できます。

```
go install .          # $GOBIN もしくは ~/go/bin に manabacli としてインストール
# または
sudo cp manabacli /usr/local/bin/
```

## テスト

```
go test ./...
```

各コマンドを、テスト内の偽の manaba（`src/cmd/fakemanaba_test.go`）に対して実行して確かめます。
外部と通信しないので、CI でも PR と main への push のたびに実行されます。

本物の manaba の HTML が変わっていないかは、実サーバに対するテストで確かめます（CI では実行しません）。
`env.sh` で `MANABA_USERNAME` と `MANABA_PASSWORD` を設定してから実行してください。

```
./live_test.sh
```

## エラーと終了コード

| 状況 | 終了コード | 出力先 |
| --- | --- | --- |
| 引数の数が不正 | 2 | 標準エラー（Usage を表示） |
| 設定ファイル欠落・不備 | 1 | 標準エラー |
| ファイルが見つからない／ディレクトリ指定 | 1 | 標準エラー |
| ログイン失敗（認証情報誤り等） | 1 | 標準エラー |
| アップロード失敗 | 1 | 標準エラー |
| 削除失敗（ファイルがない・提出済みなど） | 1 | 標準エラー |
| fetch で取得失敗（200 以外・URL が不正） | 1 | 標準エラー |
| 成功 | 0 | 標準出力 |
