#!/usr/bin/env bash

# 本物の manaba に対してテストを行うためのスクリプト.
# manaba の HTML が変わっていないかを手元で確かめるときに使う (CI では実行しない).
# env.sh で MANABA_USERNAME と MANABA_PASSWORD を設定しておく.

source env.sh
go test -v -count=1 -tags=live ./src/logic
