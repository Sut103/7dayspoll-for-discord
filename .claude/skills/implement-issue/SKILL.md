---
name: implement-issue
description: ai:readyが付与されたIssueを、リーダーとしてワーカーへ委任しながら実装し、main宛PRの作成までを行う。Routineの「Issue: ラベル付き」トリガー、または「Issue #N を実装して」等で起動。
---

AGENTS.md の「Issue実装手順」を、以下のClaude Code固有事項に従って実行する。リーダー自身はコードを編集しない。

## 対象Issue

- Routineから起動した場合: トリガーのイベント情報からIssue番号を取得する
- 手動起動の場合: 引数のIssue番号。無ければ open かつ `ai:ready` のIssueのうち最古の1件

## GitHub操作

| 操作 | ツール |
|---|---|
| Issue取得 | `mcp__github__issue_read` |
| ラベル付け替え | `mcp__github__issue_write`（全置換のため既存ラベルを保持） |
| コメント | `mcp__github__add_issue_comment` |
| PR作成 | `mcp__github__create_pull_request`（base: `main`） |

投稿する文章は全て、投稿前に `japanese-writing-reviewer` で添削する。

## ブランチ

セッションに指定ブランチがあればそれを使う。無ければ `ai/<Issue番号>-<英語slug>` を `main` から作成する。

ワーカーへ委任する前に、CLAUDE.md の「コミットの作成者の設定」を実施する。

## 委任

- `implementer` をAgentツールで起動し、作業単位ごとに CLAUDE.md の階層表から `model`・`effort` を指定する
- 作業単位は直列に委任する（同一作業ツリーでのコミット競合を避けるため）
- 差し戻しは SendMessage で同一ワーカーへ継続指示するか、上位階層で新規に起動する

## 検収

テストコミット時点の失敗確認は、作業ツリーを汚さないよう一時worktreeで行う。

```bash
dir=$(mktemp -d) && git worktree add "$dir" <test-commit-sha>
(cd "$dir/app" && go test ./...)   # 失敗を期待
git worktree remove --force "$dir"
```

HEADでは検証コマンドの成功を確認する。

## セルフレビュー

`self-review` スキルを実行する。

## 完了時の出力

PRのURL、ラベル遷移の結果、未解決事項の有無を簡潔に報告して終了する。マージ・PRレビューは行わない。
