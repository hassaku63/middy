# 開発ワークフロー — AI が自律的に回すためのハーネス

このドキュメントは、人間でも AI エージェントでも同じ手順で開発を進められるようにする「ハーネス」の説明。ルールの要約は `AGENTS.md`、ここは詳細と理由。

## 開発ループ

```
観察（Issue） → 検討（/propose → 企画 Issue） → 所有者の判断 → backlog に写す
                                                                    │
backlog から 1 項目 → 受け入れ条件を確認 → テストを書く → 実装 → make check
     ↑                                                              │
     └── backlog を更新 ← PR（テンプレート） ← ドキュメント更新 ←──────┘
```

左上の段は、何を作るかが決まっていないときだけ通る。所有者がすでに決めたことは、backlog から始めてよい。

### 1. 項目を選ぶ

- `docs/product/backlog.md` の **Now** を上から見て、最初の `Ready` を選ぶ。
- 選んだら状態を `In progress` にする（同じ PR に含める）。
- 受け入れ条件が曖昧なら、**最も保守的な解釈** を選んで PR 本文に書く。解釈次第で成果物が大きく変わるなら、実装せずに質問する。

### 2. テストを先に書く

| レイヤー | テスト手段 | 例 |
| --- | --- | --- |
| `internal/music` | テーブル駆動の単体テスト。既知の理論的事実をデータとして列挙 | C major の I〜vii° が `C, Dm, Em, F, G, Am, Bdim` |
| ユースケース | fake LLM の台本 + 入出力の検証 | 「雨の日曜」→ minor の候補が含まれる |
| `httpapi` | `httptest` で JSON の形とステータスを検証 | 400 時の problem detail |
| フロント（ロジック） | Vitest。hook/純粋関数は DOM なしで | tick → 小節・拍の変換 |
| フロント（UI） | Testing Library。role/text で検証、スナップショット禁止 | 再生ボタンを押すと status が更新される |

詳細は `testing.md`。

### 3. 実装する

- 配置は `docs/architecture/overview.md`。迷ったら既存コードの隣に置く。
- 既存ファイルは全体書き換えではなく差分編集。
- 依存は追加しない（必要なら ADR）。

### 4. `make check`

```bash
make check
```

通らなければ完了ではない。lint を無効化・テストをスキップして通すことは禁止。

### 4.1 実 API の評価（ADR-0018）

評価は Claude API のクレジットを使う（#334）。必要なときに、必要な分だけ走らせる。CI が緑になったあと、PR にラベルを付けると評価が走り、表が PR にコメントされ、ラベルは外れる。どのラベルを付けるかは、変更が何に届くかで決める。

| 変更 | ラベル |
| --- | --- |
| モデルが受け取るもの全体に効く大きな変更: プロンプトの本文の規則の書き換えや構成の変更、スキーマの必須の項目、理由の文の規則 | `needs-eval-cases`（全件とレビュアー） |
| プロンプトの一部だけに効く変更: スタイル・型・語彙の行を足す、1 つの観点の説明を直す | `needs-eval-cases:<tag>`（その観点のタグ。例: 拍子なら `needs-eval-cases:meter`） |
| プロンプトは変えずに、答えの通り方を変える変更: インテントの検証、理由の文の検査 | `needs-eval-cases:<tag>`（検査が当たる観点のタグ） |
| 評価のケースを足す | `needs-eval-cases:<tag>`（足したケースのタグ） |
| 会話をまたぐ振る舞いに効く変更: 会話の引き継ぎの規則、履歴に送る候補の要点、長さの指示 | `needs-eval-converse`（下の会話の計測） |
| 言い直しの品質を、利用の型ごとに見たいとき: 会話や返事の規則を大きく変えた PR、プロンプトの構成を変えた PR、マイルストーンを閉じる前に 1 回、モデルを替えるとき | `needs-eval-scenarios`（下の会話のシナリオと査読。1 回で、答えに台本の回の数だけ、査読に台本の数だけ、API を呼ぶ） |
| エンジン、プロンプトに出ないデータ、評価の仕組み、フロントエンド、評価のケースの期待を直す | 付けない（fake のテストで足りる） |

- ラベルの名前は「`needs-eval-` のあとが何を走らせるか、`:` のあとが絞り込み」（ADR-0063）。絞り込めるのは `needs-eval-cases` だけ。
- タグは `evals.Tags`（`backend/internal/ideas/evals/evals.go`）にある。`needs-eval-cases:<tag>` は、そのタグと smoke のケースだけを走らせ、レビュアーは呼ばない（ADR-0038）。
- 絞った評価（`needs-eval-cases:<tag>`）を基本にする。全件とレビュアー（`needs-eval-cases`）は、上の表の大きな変更のときと、所有者が頼んだときだけ走らせる（#334 の所有者の判断）。定期の全件は走らせない。
- 迷ったら、絞ったラベルを先に付ける。結果に気になる変化があるときだけ、所有者に全件を相談する。

- 4 分の 1 を超えて落ちたら（ジョブが赤）、同じ PR で直して push し、ラベルを付け直す。付け直すのは、直した結果を測る必要があるときだけにする。
- 赤でなくても、足した語彙が一度も使われない、前回より明らかに悪化した、などの変化があれば、PR の「レビューの見どころ」に書く。直すべきなら直してから測り直す。
- 表は PR 本文に貼らなくてよい（コメントに残る）。
- コメントの見出しのコミット（`評価の結果（abc1234、…）`）が PR の最新のコミットか確かめる。push の直後にラベルを付けると、ひとつ前のコミットで走ることがある。違っていたら、ラベルを付け直す。
- `.github/workflows/eval.yml` を変える PR は、所有者が確認してからマージする（評価のジョブが API に入る手段を決めるファイルなので）。
- 評価のジョブは API キーを持たず、ジョブの身元で API に入る（ADR-0081）。Claude Console のルールが、このリポジトリの `eval` 環境のジョブだけを信頼する。ルールと組織の ID は `eval.yml` に書いてある。入れないとき（401）は、Console の Workload identity の履歴に理由が出る。

会話をまたいだ答え（長さ・sus4・テンションが鳴ったか・文がテンションを主張するか）は、評価とは別に `backend/cmd/converse` で測る（#453）。PR に `needs-eval-converse` を付けると、評価のジョブがその場でサーバーを実 API で起動し、`turns-447.json` を 3 回送って、表を PR にコメントする（`scripts/converse-ci.sh`、BL-313）。鍵を受け取るのはサーバーだけ（`converse-ci.sh converse`）。表は報告だけで、合否には使わない。1 回で 15 回 API を呼ぶので、ラベルを付けたときだけ走る（所有者の判断）。`needs-eval-scenarios` を付けると、同じようにサーバーを起動し、`scenarios` の台本を 1 回ずつ並べて流して、`report` の表と `judge` の査読をコメントする（`scripts/converse-ci.sh scenarios`、BL-316）。鍵を受け取るのはサーバーと `judge` だけ。手元で測るときは次のとおり。

```bash
make dev-backend   # 実 API で動かすときは、手元の環境で LLM の設定をしてから
cd backend
go run ./cmd/converse collect -base http://localhost:8080 -turns cmd/converse/turns-447.json -runs 3 -out converse-out
go run ./cmd/converse report converse-out/*.json
go run ./cmd/converse judge converse-out/*.json   # 実 API の鍵が要る
```

`-turns` には、利用者の文の配列（`turns-447.json`）のほか、利用の型ごとの台本（`backend/cmd/converse/scenarios/*.json`、`{name, turns: [{say, expect}]}`）を渡せる。`expect` は、その回の答えに採り入れてほしいこと（拍子 `meter`、小節数 `bars`、調の種類 `modes`、前の回の最初の例と比べたテンポの向き `tempo`、ラベルや型に含む語 `has`、どれか 1 つでよい語 `hasAny`、進行が順に通る度数 `degrees`。「4536 で」なら `[4, 5, 3, 6]` で、調の持ち和音だけを数える）。台本に期待があると、`report` は表のあとに「期待との照らし合わせ」を出し、期待ごとに、採った例の数（`1/3（例 2）`）と、✓（すべての例）・△（一部の例。幅の内）・✗（どの例も採っていない）を示す（#473、BL-314、ADR-0065）。報告だけで、合否には使わない。台本ごとに別の `-out` に集め、まとめて `report` に渡すと、run の列に台本のディレクトリ名が付く。`collect` は回ごとに進み具合（`run 1, turn 2/4: ok (35s)`）を標準エラーに出す。実 API では 1 回に 1 分ほどかかることがある。`judge` は、集めた会話を 1 本ずつ査読のモデルに読ませ、依頼に従わなかったところを 4 つの区分で数えて一覧にする（ADR-0064、BL-315）。採り入れる程度の幅（ADR-0065）を使ったところは、数えずに「幅の内」として別に一覧にする（BL-322）。鍵が要るのは `judge` だけで（`collect` と `report` は要らない）、サーバーと同じ設定を読む。報告だけで、合否には使わない。

送る履歴は画面と同じ形（利用者の文と、答えの要約に続く各候補の要点）。画面の履歴の作り方（`frontend/src/features/chat/history.ts`）を変えたら、`answerMessage` も合わせる。

### 5. ドキュメントを更新する

| 変更したもの | 更新するもの |
| --- | --- |
| HTTP ハンドラ | `docs/api/openapi.yaml`、`frontend/src/shared/api` |
| ドメインの語彙・規約 | `docs/architecture/domain-model.md`、`docs/glossary.md` |
| 設計判断・依存 | `docs/architecture/adr/NNNN-*.md` と索引 |
| 環境変数 | `backend/.env.example`、`internal/config` のテスト |
| 完了・分割・追加 | `docs/product/backlog.md` |

更新し終えたら `docs-sync` の自己点検（`docs-hygiene.md`）を行う。差分に出てくる識別子・パス・BL-ID を docs から逆引きし、言及が古くなっていないかを確かめる手順。

### 6. コミットと PR

- Conventional Commits。1 コミットは 1 つの意図。
- PR は `.github/pull_request_template.md` を埋める。**「スコープ外」欄が空の PR は疑わしい**（本当に何も思いつかなかったか、黙って実装したか）。
- PR は小さく。目安は 400 行差分以内（生成物・lock ファイル除く）。超えるなら分割し、backlog に分割後の項目を書く。
- 1 ブランチ = 1 項目。ブランチ名は `feat/BL-NNN-short-name` のように backlog ID を含める。

## Issue の使い方（ADR-0014）

Issue は「観察 → 検討 → 判断待ち」を受け持つ。並びと状態は backlog、設計の判断は ADR が持ち、Issue はそれを重複しない。

| 種類 | ラベル | 書く人・とき | 中身 | 閉じるとき |
| --- | --- | --- | --- | --- |
| 観察 | `observation` | 見つけたらすぐ。所有者でもエージェントでも。所有者が会話で報告したことは、エージェントが Issue に写す | 見たこと、どこで（版、実 LLM か fake か）、補足。原因や解決策は不要 | 直した PR がマージされた（`closes #M`）、または企画に取り込まれた（企画へのリンクをコメント） |
| 企画 | `proposal`、判断待ちなら `needs-decision` | エージェントが `/propose` で検討したあと | 問題、事実と推測、選択肢、推奨、決めてほしいこと、スライス案、文書への影響 | スライスがすべて Done、または却下（理由をコメント） |
| 庭仕事 | `docs-gardening` | 月次のワークフロー | `docs-hygiene.md` | 文書を直す PR がマージされた |

判断の基準:

- **Issue にしないもの**: 今のスライスの中で直せる問題（直す）。根拠のない思いつき（backlog の Ideas に 1 行）。スライスごとの Issue（backlog の行で足りる）。
- **企画からの流れ**: 所有者が「決めてほしいこと」にコメントで答える → エージェントが `needs-decision` を外し、スライスを backlog に写して行の見出しに `(#N)` を添える → 以後は通常のループ。設計の判断が要るなら ADR を書き、ADR には「所有者の判断」として結果だけを残す。
- **PR からの参照**: `refs BL-NNN` と `refs #N`（企画）。観察を完全に解消したら `closes #M`。
- **所有者が見る場所**: `label:needs-decision` の Issue 一覧。ここが空なら、エージェントは backlog から進められる。
- **本文とコメント**: Issue と PR の本文も、現在の状態だけを書く（ADR-0006）。「前の本文は〜」「〜に変えた」のような経緯は本文に書かない。議論で見解が変わったり誤りが見つかったりしたら、本文は書き換えずにコメントで補足・訂正する。PR の本文は差分の説明なので、コミットを足したら差分に合うように直す。その理由や評価の読みはコメントに書く。
- **作り方**: テンプレートは `.github/ISSUE_TEMPLATE/`。エージェントは `gh issue create` か GitHub の MCP ツールで作り、ラベルがなければ作る（`observation`、`proposal`、`needs-decision`）。

## 完了の定義（Definition of Done）

- [ ] 受け入れ条件をすべて満たす
- [ ] `make check` がローカルで緑（CI も同じコマンドなので緑になる）
- [ ] 振る舞いにテストがある（バグ修正は再現テストから）
- [ ] 影響するドキュメントを更新した
- [ ] backlog の状態を更新した（`Done` に移動、または分割）
- [ ] プロンプトや語彙を変えたなら、4.1 の表のラベルの評価が通っている
- [ ] PR に「スコープ外」を書いた
- [ ] 新しい秘密情報・依存・API 破壊的変更を含まない（含むなら ADR と明示）

## ガードレールの一覧と理由

| ガードレール | 理由 |
| --- | --- |
| backlog にないものは作らない | 価値の低い「あったほうがいい」機能で複雑さが増えるのを防ぐ |
| LLM に音符を書かせない（ADR-0003） | 再現性・検証可能性・解説との一致 |
| 依存追加には ADR | 依存は将来のコスト。判断を可視化する |
| `make check` 必須 | 局所最適な「動いた」を防ぐ。CI と同一 |
| テストの削除・スキップ禁止 | 緑にする最短経路がテスト破壊になるのを防ぐ |
| PR サイズ上限 | 人間がレビューできる範囲に保つ |
| `.env` を読まない・書かない | 秘密情報の漏洩防止。`.claude/settings.json` でも deny |
| 鍵のあるシェルで、値を表示するコマンド（`env`、`printenv`、`docker compose config`、`docker inspect`）を実行しない | 事故による鍵の読み取りを防ぐ。実 LLM での起動は人が行い、エージェントは起動済みのサーバーに触る（ADR-0011） |
| `main` 直 push・force push 禁止 | 履歴の保護 |

## エージェントのセッション開始チェックリスト

1. `AGENTS.md` を読む（Claude Code は `CLAUDE.md` 経由で自動）。
2. `git status` / `git log --oneline -10` で現在地を確認。
3. `docs/product/backlog.md` の Now を確認し、`In progress` が残っていればそれを引き継ぐ。
4. `make doctor` で版を確認し、`make check` を一度回して出発点が緑であることを確認する。
5. 着手。

## 人間の役割

- backlog の優先順位の最終決定（Now に入れる・外す）。
- 企画 Issue の「決めてほしいこと」への回答（`label:needs-decision`）。
- 受け入れ条件の曖昧さへの回答。
- PR レビューとマージ。
- API に入るワークフロー（`.github/workflows/eval.yml`）の変更の確認。
- ADR の承認。

エージェントはこれらを **代行しない**。提案はできる（backlog の Ideas、ADR の Proposed）。
