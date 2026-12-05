package cmd

import (
	"fmt"
	"net/http/cookiejar"

	"manabacli/src/config"

	"github.com/akisatoon1/manaba"
)

// 設定ファイルの認証情報で manaba にログインし, ログイン済みの Cookie ジャーを返す.
// どのコマンドも最初にログインが必要なため, 共通化した.
func login() (*cookiejar.Jar, error) {
	username, password, err := config.Load()
	if err != nil {
		return nil, err
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("ログイン用の Cookie ジャーの作成に失敗しました: %v", err)
	}
	if err := manaba.Login(jar, username, password); err != nil {
		return nil, fmt.Errorf("ログインに失敗しました: %v", err)
	}
	return jar, nil
}
