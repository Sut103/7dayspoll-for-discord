# CLAUDE.md

@CONTRIBUTING.md
@AGENTS.md

以上を前提とした、Claude Code固有の補足。

## モデル階層の対応

| 階層 | モデル・エフォート |
|---|---|
| 軽量 | Haiku、または Sonnet low |
| 標準 | Sonnet high |
| 高性能・中 | Opus medium |
| 高性能・高 | Opus high |

## スキルとサブエージェント

| 用途 | 定義 |
|---|---|
| Issue実装（リーダー手順） | `.claude/skills/implement-issue/` |
| セルフレビュー | `.claude/skills/self-review/` |
| 実装ワーカー | `.claude/agents/implementer.md`（起動時に階層に応じた `model`・`effort` を指定） |
| 3観点レビュアー | `.claude/agents/{architecture,security,performance}-reviewer.md` |
| 文章レビュアー | `.claude/agents/japanese-writing-reviewer.md` |

## GitHub操作

- クラウドセッションでは GitHub MCP ツール（`mcp__github__*`）を使う
- ラベル更新（`issue_write`）はラベル一覧の全置換となるため、既存ラベルを保持したうえで付け替える
- 署名のモデル・エフォートは、クラウドセッションでは `get_session`（`session_id` 省略）の `session_context.model`・`effort_level` から取得する
- セッションの帰属表示行を付す場合は署名より前に置き、署名を末尾とする
