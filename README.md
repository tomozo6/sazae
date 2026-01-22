![](./docs/images/sazae-logo.png)

# sazae
アジャイル(スクラム)開発で使えるような便利な機能をまとめたツールです。

## サブコマンド

### ghprtime
GitHubの指定したリポジトリについて、指定した期間のPRを取得し、それらが作成されてからマージされるまでの時間の平均を取得を表示します。

#### 前提条件
GitHubからトークンを取得し設定してください（権限は repo scopeがあれば十分です）。

```bash
export GITHUB_TOKEN="${yourGithubPatToken}"
```

#### 実行例
例として、GitHubのとあるCLIツールのリポジトリ cli/cli の2026年1月のデータを取得する場合

```bash
sazae ghprtime --repo maas-honda/SAB-INFRA --startdate 20260101 --enddate 20260131
```