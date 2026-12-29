# Family mruby SDK 入門ガイド

[English](getting_started.md)

この文書は、何も入っていない PC から始めて、TinyGo で書いたアプリを Family mruby の上で動かすまでの手順を
示す。Linux のシミュレーション (sim)、WiFi で送る ESP32-P4 のボード、Web のブラウザ版の 3 か所で動かす。
アプリは新しいディレクトリに作る自分のプロジェクトで、SDK は TinyGo でライブラリを使うときの通常の方法
(`go get`) で取り込む。C・Rust・Zig のアプリも、それぞれの言語のツールで同じように作る (6 章)。題材は
このリポジトリの `tinygo/examples/hello` と同じアプリ。`hello` を自分のアプリの名前に読み替えれば、同じ手順で
自分のアプリを作れる。

状態: 試験的。SDK は fmruby-core の develop に追従しており、以下の名前や形はまだ変わることがある。

## 1. SDK とは

Family mruby のアプリは普通は Ruby で書く。この SDK を使うと、ほかの言語でも書ける。アプリは PC で
WebAssembly (`.app.wasm`) にコンパイルし、端末ではファームウェアが WAMR (インタプリタ) で、Ruby の
アプリと同じアプリシェルの中で動かす。Window とその枠・タイトルバー、ループ、タイマーはシェルが
受け持つ。アプリはいくつかのフック (`OnCreate`・`OnUpdate`・`OnEvent` など) を実装し、Window の中に描く。

アプリから呼べるもの (描画、アプリ自身の情報、音、ファイル、ログ) が、アプリとファームウェアの境界になる。
境界はファームウェアの型定義 (fmruby-core の `sig/*.rbs`) の 1 か所で決まり、Ruby・Lua・MicroPython の
関数も同じ定義から作られる。C 向けにはジェネレータがヘッダ (fmruby-core の `sdk/c/fmrb_boundary.h`) を
出力する (この SDK の `c/fmrb_boundary.h`)。これが ABI (関数の名前と引数、イベントのレコード、フック) になる。
ジェネレータは境界をデータ (`boundary/boundary.json`) にも書き出し、この SDK はそこから TinyGo のパッケージ
`tinygo/fmrb/raw` (全部の関数・レコード・列挙型) を生成する。パッケージ `tinygo/fmrb` はその上の手書きの層
(フックと、よく使う関数の Go らしい形)。Rust と Zig も同じ 2 層で、生成の `rust/src/raw/`・`zig/src/raw.zig` の
上に手書きの crate `fmrb` (`rust/src/lib.rs`)・モジュール `fmrb` (`zig/src/fmrb.zig`) が載る。生成物が境界と
食い違っていないかは `tools/check_bindings.rb` で確認する。

今 wasm のアプリが動く端末:

| 端末 | wasm のアプリ |
|---|---|
| ESP32-P4 のボード (Modern。M5Stack Tab5 など) | 動く |
| Linux の sim (docker) | 動く |
| ESP32-S3 (Retro) | 動かない。起動は `wasm apps are not in this build` で断られる |
| ネイティブ版 (Linux の 1 プロセス)、ブラウザ版 | 動く (公開中のブラウザ版には C・TinyGo・Rust・Zig の tour が入っている。7 章の c) |

## 2. 用意するもの

使う言語のツールチェーンを、その言語の文書のとおりにインストールし、コマンドが `PATH` で見つかるようにする:

| 言語 | 必要なもの | 確認したバージョン |
|---|---|---|
| TinyGo | **TinyGo** と、それに合う **Go** (<https://tinygo.org/getting-started/install/>・<https://go.dev/dl/>) | TinyGo 0.44.0・Go 1.26.11 |
| Rust | **Rust** (rustup) と `wasm32-unknown-unknown` のターゲット: `rustup target add wasm32-unknown-unknown` | Rust 1.97.0 |
| Zig | **Zig** 0.15 以降 (<https://ziglang.org/download/>) | Zig 0.17.1 |
| C | **Zig** (`zig cc` を使う)、または **clang** と **wasm-ld** (lld)。libc は要らない | Zig 0.17.1 |

ほかに:

- **git** (Go・Cargo・Zig が SDK を git のリポジトリから取ってくる)。
- sim で動かすなら: Family mruby の開発用のツリー (`family-mruby` のリポジトリに `fmruby-core` と
  `fmruby-graphics-audio` を取ってきたもの) と Docker。そのリポジトリの README の「Testing Without Hardware」を参照。
- ボードで動かすなら: WiFi を設定した ESP32-P4 のボード (fmruby-core の `config/wifi.toml.example`) と `curl`。
  ファームウェアは開発用ビルドか、リリースビルドなら PC を一度登録する (下の「(b) ESP32-P4 のボードで WiFi 経由で動かす」)。

TinyGo のツールチェーンの確認:

```
tinygo version
go version
```

## 3. プロジェクトを作る

TinyGo のアプリは、それ自身が 1 つの Go のモジュール。モジュールを作り、SDK の TinyGo のモジュールを取り込む:

```
mkdir hello && cd hello
go mod init example.com/hello
go get github.com/family-mruby/family-mruby-sdk/tinygo
```

SDK には、Family mruby のアプリを作るための TinyGo の設定がターゲットファイル `fmrb.json` として入っている。
取ってきたモジュールからプロジェクトにコピーする:

```
cp "$(go list -m -f '{{.Dir}}' github.com/family-mruby/family-mruby-sdk/tinygo)/fmrb.json" .
chmod u+w fmrb.json   # copied read-only from the module cache; needed only if you edit it
```

中身は数行で、`wasm-unknown` のターゲット (WASI なし)、conservative の GC (メモリを解放する)、デバッグ情報なし。
サイズの最適化は TinyGo の既定のまま:

```json
{
	"inherits": ["wasm-unknown"],
	"gc": "conservative",
	"ldflags": ["--strip-debug"]
}
```

ディレクトリに `main.go` (4 章) と `hello.app.toml` (5 章) を書いて、ビルドする:

```
tinygo build -target=fmrb.json -o hello.app.wasm .
```

`hello.app.wasm` と `hello.app.toml` の 2 つがアプリになる。SDK のバージョンは自動で `.wasm` に
入る (8 章の「SDK のバージョン」)。変更のたびに同じコマンドでビルドし直す。

モジュールの中身:

| パッケージ | 中身 |
|---|---|
| `github.com/family-mruby/family-mruby-sdk/tinygo/fmrb` | フック、`Window` (描画・スプライト・タイル)、`App` (クリップボード・統計も)、音 (音符・FMSQ の曲・WAV)、ファイル、UART、ログ |
| `github.com/family-mruby/family-mruby-sdk/tinygo/fmrb/raw` | 境界のすべての関数・レコード・選択肢 (生成物) |

SDK のリポジトリ (<https://github.com/family-mruby/family-mruby-sdk>) には言語ごとのサンプル
(`<言語>/examples/`) もあり、主な機能を 10 ページで見せる `tour` もそこにある。アプリを書くのにリポジトリの
checkout は要らない。

## 4. アプリの形

アプリは Go の `main` パッケージ。型を 1 つ作り、その値を `init` から `fmrb.SetApp` で登録し、使いたいフックを
メソッドとして書く。書かなかったフックは呼ばれない。`main.go` の全体 (SDK の
`tinygo/examples/hello/main.go` と同じ):

```go
package main

import "github.com/family-mruby/family-mruby-sdk/tinygo/fmrb"

type hello struct {
	count  int64
	key    string
	bg, fg int32
}

func (h *hello) OnCreate() {
	h.bg = fmrb.RGB(255, 255, 255) // white paper (never 0x01: the transparent key)
	h.fg = fmrb.RGB(0, 0, 0)
	h.key = "-"
	fmrb.LogInfo("hello: started")
}

func (h *hello) OnUpdate() int32 {
	h.count++
	g := fmrb.Window
	g.FillRect(0, 0, g.AreaWidth(), g.AreaHeight(), h.bg)
	g.DrawText(4, 4, "Hello, Family mruby!", h.fg)
	g.DrawText(4, 16, "count "+fmrb.Itoa(h.count), h.fg)
	g.DrawText(4, 28, "key   "+h.key, h.fg)
	g.Present()
	return 100 // call me again in 100 ms
}

func (h *hello) OnEvent(ev fmrb.Event) {
	if ev.Type != fmrb.KeyDown || ev.Character == 0 {
		return
	}
	switch ev.Character {
	case 'q':
		fmrb.App.Stop()
	case ' ':
		h.count = 0
		h.key = "space"
	default:
		h.key = string(rune(ev.Character))
	}
}

func (h *hello) OnDestroy() {
	fmrb.LogInfo("hello: bye at count " + fmrb.Itoa(h.count))
}

func init() { fmrb.SetApp(&hello{}) }

func main() {}
```

`main` は空のままにする。フックを呼ぶのはファームウェアで、アプリ側にループは無い。

SDK の `tinygo/examples/tour` は、より多くの機能を使うサンプルで、図形・日本語の文字・画像・スプライト・タイル・音・
FMSQ の曲と WAV の声・ファイル・ポインタで描く線・打ったキー・時計・クリップボード・アプリの情報と wasm の数値・
UART を 10 ページで見せる。SDK のどの言語でも同じアプリ (C は `c/examples/tour/app.c`。仕様は `docs/tour.md`) なので、
言語ごとの書き方を比べられる。`fmrb` パッケージがラップしていないものは `fmrb/raw` にある (生成物。境界の
関数 1 つに Go の関数 1 つ。例 `raw.GfxFillArc`)。

### フック

| メソッド | 呼ばれるとき | 補足 |
|---|---|---|
| `OnCreate()` | 起動時に 1 回 | Window はもう開いている |
| `OnUpdate() int32` | 繰り返し | 次に呼ばれるまでの ms を返す。負の数なら既定の 330 ms。描画はここで行う |
| `OnEvent(ev fmrb.Event)` | キー・マウス・ゲームパッド・かなモードの入力 | 「入力」を参照 |
| `OnDestroy()` | 終了時に 1 回 | 鳴らした音はここで止める |
| `OnSuspend()` / `OnResume()` | 画面がほかのアプリに移ったとき / 戻ってきたとき | |
| `OnResize(w, h int32)` | Window の大きさが変わったとき | 新しい描画領域は `Window.AreaWidth/AreaHeight` で読む |
| `OnQuitRequest()` | 閉じてよいかを聞かれたとき | |

`fmrb.App` の関数 (`Name`・`Pid`・`Platform`・`Language`・`UserAreaWidth/Height`・`ThemeBg/Fg/Accent`・
`Stop`) はどのフックからでも呼べる。`App.Stop()` を呼ぶと、そのフックから戻った後にアプリが終わる。

### Window に描く

- `fmrb.Window` は Window の描画先。枠の内側の**描画領域**に描く。`(0, 0)` が描画領域の左上で、大きさは
  `Window.AreaWidth()` と `Window.AreaHeight()`。`.app.toml` で指定する Window の大きさは枠とタイトルバー
  込みなので、描画領域はそれより小さい。
- 描いてから `Window.Present()` を呼ぶと画面に出る。呼ぶまでは何も見えない。
- 図形: `FillRect`・`DrawRect`・`FillRoundRect`・`DrawRoundRect`・`FillCircle`・`DrawCircle`・`DrawLine`・
  `FillTriangle`・`SetPixel`。
- 文字: `DrawText(x, y, text, color)` (背景は透明)、`DrawTextBg(..., bg)`、`SetTextSize(1..4)`。既定の
  フォントは 6x8 ドットの ASCII。日本語のフォントは TinyGo のパッケージにまだ入っていない。
- タイルと絵: `DrawTile` はスプライトの絵の一部を描き、`DrawTileScaled` は同じ物を大きく・小さく描く (倍率 2〜32、
  -2〜-32 で 1/2〜1/32)。`WriteSpriteImage` はスプライトの絵に RGB332 の画素を書く。`PictureInfo(path)` は PNG・
  BMP をデコードせずに大きさを読む。
- 描画領域を消すには塗りつぶす: `FillRect(0, 0, AreaWidth(), AreaHeight(), bg)`。`Window.Clear` は
  キャンバス全体 (枠とタイトルバーも) を塗るので、全画面のアプリで使う。
- **色**は 8 ビット (RGB332: 赤 3 ビット・緑 3 ビット・青 2 ビット)。`fmrb.RGB(r, g, b)` に 0〜255 の値を
  渡して作る。近い色は同じ値になる。テーマの色は `App.ThemeBg()`・`ThemeFg()`・`ThemeAccent()`。
- **0x01 は透明になる。** デスクトップは 0x01 をカラーキー (透明の目印) に使っている (Window の角を丸く
  見せる仕組み)。そのため 0x01 で塗った所は Window の後ろが透けて見える。暗い青がこれに当たりやすく、
  `RGB(0, 0, 64)` は 0x01、`RGB(0, 0, 128)` は 0x02 になる。背景が透けるときは、色が 0x01 になっていないか確認する。

### 入力

`OnEvent` には、ファームウェアの 60 バイトのイベントレコードのコピーが渡る。`ev.Type` は `fmrb.KeyDown`・
`KeyUp`・`MouseDown`・`MouseUp`・`MouseMove`・`MouseWheel`・`GamepadDown`・`GamepadUp`・`GamepadAxis`・
`KanaMode` のどれか。意味のあるフィールドは種類で決まり、ほかは 0:

| 種類 | フィールド |
|---|---|
| キー | `Keycode`・`Scancode`・`Modifier`・`Character` (文字コード。矢印など文字の無いキーでは 0) |
| マウスのボタン (押す・離す) | `Button`、`X`・`Y` (描画領域の座標)、`WX`・`WY` (Window の座標) |
| マウスの移動 | `X`・`Y`・`WX`・`WY` |
| ホイール | `Delta`・`X`・`Y`・`WX`・`WY` |
| ゲームパッドのボタン | `GamepadID`・`Button` |
| ゲームパッドの軸 | `GamepadID`・`Axis`・`Value` |
| かなモード | `Mode` |

### 音

```go
var audio = fmrb.NewAudio()

audio.NoteOn(0, 440)                 // channel 0, 440 Hz (volume 10, duty 2)
audio.NoteOnRaw(0, 440, 12, 2, 0)    // volume 0-15, duty 0-3, sweep
audio.NoteOff(0)
```

音は `NoteOff` を呼ぶまで鳴り続ける。短い音なら数回後の `OnUpdate` で自分で止め、`OnDestroy` でも止める。
tour の音のページ (`tinygo/examples/tour`) が両方を行っている。

### ファイル

`FileRead`・`FileWrite`・`FileExist`・`FileSize`・`FileDelete`・`FileList` は、パスを指定してファイル全体を
読み書きする。使える場所は Ruby のアプリと同じ (自分のデータは `/home` の下に置く)。読むとファイル全体が
アプリのメモリに載る。

```go
fmrb.FileWrite("/home/hello.txt", []byte("hi"))
if data, ok := fmrb.FileRead("/home/hello.txt"); ok { ... }
```

### UART

`fmrb.OpenUart(unit, txdPin, rxdPin, baudrate)` はボードのピンのシリアルを開く (8N1、受信のバッファ 4 KB。使わない
ピンは -1)。`OpenUartWith` はデータビット・ストップビット・パリティ・バッファの大きさも取る。2 つ目の戻り値は開けたら
0、開けなければその理由の番号で、`why.Text()` で文にする (Ruby の例外と同じ文)。**読み取りは待たない**: `Read(buf)` と
`ReadLine(buf)` は、届くまでは何も返さないので、`OnUpdate` で毎回呼ぶ。`Write` と `WriteString` は送り出すまで待つ。

```go
u, why := fmrb.OpenUart(2, 47, 48, 115200)
if why != 0 {
	fmrb.LogWarn("uart: " + why.Text())
	return
}
u.WriteString("hello\n")
var buf [64]byte
if n, ok := u.ReadLine(buf[:]); ok { ... buf[:n] ... }
u.Close()
```

アプリが開ける番号とピンはボードで違う (`fmrb.UartUnitMask()` が番号ごとのビット)。UART0 とシステムが使う番号、
システムやほかのアプリが使っているピンは開けない。アプリが終わるとファームウェアが閉じる。Linux の sim には、書いた
内容をそのまま読める代替の UART2 (ループバック) があり、ブラウザ版には UART が無い (`not available in this
environment`)。Rust と Zig にも同じ `Uart` がある (Rust の `Uart::open` は `Result`、Zig の `Uart.open` は UART と
開けなかった理由の union を返す)。C は生成された `fmrb_uart_*` を呼び、`fmrb.h` に `fmrb_uart_write_s` と
`fmrb_uart_refusal_s` がある。

### ログ

`fmrb.LogDebug/LogInfo/LogWarn/LogError(msg)` はファームウェアのログ (Ruby のアプリと同じもの) に書く。
`fmt` と `strconv` は使わない (アプリがかなり大きくなる)。整数の文字列化には `fmrb.Itoa` を使う。

## 5. .app.toml

`hello.app.wasm` の隣に、同じ名前の `hello.app.toml` を置く。ランチャーに出す名前と Window の位置を
決めるファイル。`hello` では:

```toml
app_screen_name = "TinyGo hello"
language = "tinygo"
default_window_mode = "window"
default_window_width = 160
default_window_height = 70
default_window_pos_x = 60
default_window_pos_y = 50
```

ファームウェア (fmruby-core のアプリの起動処理とランチャー) が読むキー:

| キー | 意味 | 既定 |
|---|---|---|
| `app_screen_name` | ランチャーとタイトルバーに出る名前 | ファイル名 |
| `app_screen_name_<言語>` | その言語 (`ja`・`en`) のときにランチャーに出す名前 | `app_screen_name` |
| `default_window_mode` | `"window"`・`"fullscreen"`・`"background"` (Window なし) | `"window"` |
| `default_window_width`・`default_window_height` | Window の大きさ (ピクセル、枠込み) | 100・100 |
| `default_window_pos_x`・`default_window_pos_y` | Window を開く位置 | 50・50 |
| `resizable` | 1: ユーザが大きさを変えられる (`OnResize` が呼ばれる) | 0 |
| `min_window_width`・`min_window_height` | 大きさを変えられるときの最小 | 0 (デスクトップの既定) |
| `window_frame` | `"normal"` か `"none"` (枠・タイトルバー・閉じるボタンなし) | `"normal"` |
| `window_drag` | `"title"`・`"anywhere"`・`"none"` | 枠ありは `"title"`、枠なしは `"anywhere"` |
| `rounded_corners` | 0: 角の丸くない不透明な Window (カラーキーを使わない) | 1 |
| `fullscreen_hires` | `true`: 全画面のアプリが、ある端末では 640x360 の画面を使う | false |
| `fullscreen_switchable` | 1: 全画面のアプリを Ctrl+Tab で裏に回せる (`OnSuspend` で隠し `OnResume` で描き直すこと) | 0 |
| `single_instance` | `true`: 同じアプリの 2 つ目の起動を断る | false |
| `exclusive_group` | 名前: 同じグループのアプリが動いている間は起動を断る | なし |
| `large_memory` | 1: 大きいメモリプールを使う | 0 |
| `task_stack_kb` | アプリのタスクの C スタック (KB)。16〜64 | 16 |
| `wasm_memory_pages` | リニアメモリが増えてよい最大 (64 KB のページ数)。1 からアプリのメモリプールの空き (ESP32-P4 で 14) まで。範囲外の値は理由つきで断られる | 4 |
| `icon` | ランチャーのアイコン。先頭の `/` なしのパス (例 `"app/mine/hello.icon"`) | wasm のアイコン (`usr/share/icon/wasm.icon`) |
| `launcher_visible` | `false`: ランチャーに出さず、パス指定の起動だけにする | 出す |

- **カテゴリは `/app` の下のディレクトリで決まる** (`/app/tinygo/`・`/app/mine/` など。どのディレクトリでも
  よい)。ランチャーは全カテゴリのアプリを名前順に並べて出す (端末の設定でカテゴリごと隠すこともできる)。
- エンジンは拡張子 (`.wasm`) で決まる。`tour.app.toml` にある `language = "tinygo"` は人向けのメモで、
  ファームウェアは読まない。
- SDK のバージョンを書くキーは無い。SDK が `.wasm` に入れる (8 章の「SDK のバージョン」)。
- ファームウェアは SDK の言語ごとのアイコンを持っている。`icon = "usr/share/icon/c.icon"` (`tinygo.icon`・
  `rust.icon`・`zig.icon` も) と書けば、その言語のアイコンになる (端末に入っている例はこの形)。
- 自分のアイコンは 12x12 の文字の格子 (`.icon`。`1` が点、`.` が空き、色は最初のコメント行の `color=0xNN`
  (RGB332)) と、そこから作る PNG を隣に置く (fmruby-core の `tools/gen_icon_png.rb <ディレクトリ>`、または
  そこで `rake icons`)。端末が読むのは PNG。fmruby-core の `flash/usr/share/icon/` にある `.icon` を
  コピーして書き換えるとよい。

## 6. Rust・Zig・C

どの言語も、その言語の通常の方法で SDK を取り込む。アプリはどれも同じで、`<名前>.app.wasm` の隣に
`<名前>.app.toml` (5 章) を置き、同じフックをその言語の名前で書く。

### Rust

SDK は crate `family-mruby-sdk` (ライブラリの名前は `fmrb`)。crates.io に出すまでは、Cargo が git の
リポジトリから取ってくる:

```
cargo new --lib hello && cd hello
cargo add --git https://github.com/family-mruby/family-mruby-sdk family-mruby-sdk
```

(公開した後は `cargo add family-mruby-sdk`。) アプリは `cdylib` のライブラリ。`Cargo.toml` に足す:

```toml
[lib]
crate-type = ["cdylib"]
```

ビルドの設定はプロジェクトの `.cargo/config.toml` に書く (SDK の `rust/.cargo/config.toml` と同じもの):

```toml
[build]
target = "wasm32-unknown-unknown"

[target.wasm32-unknown-unknown]
# a 16 KB stack: without it the linker reserves 1 MiB and the app starts
# with 17 pages (64 KB each) of memory
rustflags = ["-C", "link-arg=-zstack-size=16384"]

[profile.release]
opt-level = "s"
lto = true
panic = "abort"
codegen-units = 1
strip = true
```

`src/lib.rs` (`cargo new` が書いたものは置き換える) と `hello.app.toml` を書いて:

```
cargo build --release
cp target/wasm32-unknown-unknown/release/hello.wasm hello.app.wasm
```

アプリは `no_std`。`fmrb::App` (フックはどれも既定で何もしない) と `Default` を実装した型を作り、
`fmrb::app!(Hello);` で 1 度だけ名前を渡す。このマクロがフック、イベントバッファ、SDK のバージョンを export する。

```rust
#![no_std]
use fmrb::{Event, Text, WINDOW};

#[derive(Default)]
struct Hello { count: i64 }

impl fmrb::App for Hello {
    fn on_update(&mut self) -> i32 {
        self.count += 1;
        WINDOW.fill_rect(0, 0, WINDOW.area_width(), WINDOW.area_height(), 0xFF);
        WINDOW.draw_text(4, 4, "Hello, Family mruby!", 0x00);
        WINDOW.draw_text(4, 16, Text::<32>::from("count ").int(self.count).as_str(), 0x00);
        WINDOW.present();
        100
    }
    fn on_event(&mut self, ev: &Event) {
        if ev.kind() == fmrb::KEY_DOWN && ev.character == 'q' as i32 {
            fmrb::app::stop();
        }
    }
}

fmrb::app!(Hello);
```

アロケータは使わない。ファームウェアが返す文字列 (`fmrb::app::name()` など) は `Text<N>` (固定の大きさの
バッファ) で受け取る。`Text` は描く行を組み立てるのにも使える (`push`・`int`・`core::fmt::Write`)。crate は
トラップする panic handler を持つ (自分のものを使うなら既定の feature `panic-handler` を外す)。ほかの関数は
`fmrb::raw` にある (`unsafe`)。より大きい例は SDK の `rust/examples/hello` と `rust/examples/tour`。

### Zig

SDK は Zig のパッケージ (`family_mruby_sdk`) で、モジュール `fmrb` と、設定を持つビルドの関数 `addApp` が入っている。
プロジェクトを作ってパッケージを取ってくる:

```
mkdir hello && cd hello
zig init --minimal
zig fetch --save git+https://github.com/family-mruby/family-mruby-sdk
```

`zig init` が書いた `build.zig` を次で置き換える:

```zig
const std = @import("std");
const fmrb_sdk = @import("family_mruby_sdk");

pub fn build(b: *std.Build) void {
    const app = fmrb_sdk.addApp(b, .{
        .name = "hello",
        .root_source_file = b.path("src/main.zig"),
        .app_toml = b.path("hello.app.toml"),
    });
    b.installArtifact(app);
}
```

`src/main.zig` と `hello.app.toml` を書いて:

```
zig build
```

`zig-out/bin/hello.app.wasm` ができ、隣に `hello.app.toml` がコピーされる。`addApp` の設定は
`wasm32-freestanding`、エントリポイントなし、export を残す、`ReleaseSmall`、strip、16 KB のスタック。

アプリはモジュール `fmrb` を import するルートのファイルで、全部のフィールドに既定値のある struct に、使うフックを
メソッド (`onCreate`・`onUpdate`・`onEvent` など) として書き、`fmrb.exportApp` で export する:

```zig
const fmrb = @import("fmrb");
pub const panic = fmrb.panic; // panic はトラップにする (アプリが小さくなる)

const Hello = struct {
    count: i64 = 0,

    pub fn onUpdate(self: *Hello) i32 {
        self.count += 1;
        const g = fmrb.window;
        g.fillRect(0, 0, g.areaWidth(), g.areaHeight(), 0xFF);
        g.drawText(4, 4, "Hello, Family mruby!", 0x00);
        g.present();
        return 100;
    }
    pub fn onEvent(_: *Hello, ev: *const fmrb.Event) void {
        if (ev.type == fmrb.key_down and ev.character == 'q') fmrb.app.stop();
    }
};

comptime {
    fmrb.exportApp(Hello);
}
```

文字列を返す関数は、渡したバッファに書いてスライスを返す (`fmrb.app.name(&buf)`)。描く行は
`std.fmt.bufPrint` で組み立てる。ほかの関数は `fmrb.raw` にある。より大きい例は SDK の `zig/examples/hello` と
`zig/examples/tour`。

### C

SDK はリポジトリの `c/` にある 2 つのヘッダ、`fmrb_boundary.h` (すべての関数・レコード・フック) と
`fmrb_sdk_version.h` で、使うなら 3 つ目の `fmrb.h` (後述) を足す。プロジェクトにコピーするか、リポジトリを
git の submodule にする:

```
mkdir hello && cd hello
curl -O https://raw.githubusercontent.com/family-mruby/family-mruby-sdk/main/c/fmrb_boundary.h
curl -O https://raw.githubusercontent.com/family-mruby/family-mruby-sdk/main/c/fmrb_sdk_version.h
curl -O https://raw.githubusercontent.com/family-mruby/family-mruby-sdk/main/c/fmrb.h   # 使うなら
```

C のアプリは両方を include して C の関数を直接呼び (`fmrb_gfx_fill_rect(0, x, y, w, h, color)`。描画先 0 が
Window)、使うフック (`void on_create(void)`・`int32_t on_update(void)`・`void on_event(const fmrb_app_event_t *ev)`
など) を定義し、どれか 1 つのファイルに次の 2 行を書く:

```c
#include "fmrb_boundary.h"
#include "fmrb_sdk_version.h"

FMRB_EVENT_BUFFER();         /* the place for on_event's record */
FMRB_SDK_VERSION_SECTION();  /* the SDK version, into the .wasm */
```

`hello` の C 版の全体は SDK の `c/examples/hello/hello.c`。ビルドは `zig cc` か clang の 1 行:

```
zig cc -target wasm32-freestanding -nostdlib -Os -I. -Wl,--no-entry -Wl,-z,stack-size=16384 -Wl,--strip-all hello.c -o hello.app.wasm
clang --target=wasm32 -nostdlib -Os -I. -Wl,--no-entry -Wl,-z,stack-size=16384 -Wl,--strip-all hello.c -o hello.app.wasm
```

libc は無く (`-nostdlib`)、エントリポイントも無い (フックを呼ぶのはファームウェア)。コンパイラが `memcpy`・`memset`
を求めたら自分で定義する。文字列はポインタと長さで渡し、NUL 終端ではない。

`fmrb.h` は手書きの C のラッパーで、ほかの言語の手書きのラッパーに当たる (残りの 2 つを include する)。`FMRB_APP_SETUP();` の
1 行が上の 2 行と `memcpy`・`memset` の代わりになる。C の文字列を受け取る関数 (名前の終わりが `_s`。
`fmrb_draw_text_s(FMRB_WINDOW, x, y, "hi", color, bg)`・`fmrb_file_write_s`・`fmrb_log_info_s`・
`fmrb_app_name_s(buf, size)` など)、行を組み立てるテキストバッファ (`fmrb_text_t` と `fmrb_put`・`fmrb_put_int`
など)、`FMRB_WINDOW`・`FMRB_AUDIO`・`FMRB_RGB`、イベントのレコード用の `fmrb_event_char` がある。関数は static
なので、呼ばないものはサイズに入らない。`c/examples/tour/app.c` がこれを使っている。ファイルが増えたら小さな Makefile で (SDK の `c/examples/hello/Makefile` と同じ形。`FMRB_SDK` はヘッダの
場所で、submodule なら `family-mruby-sdk/c` など。SDK の中のものは `../..`):

```make
FMRB_SDK ?= .
APP      ?= hello
SRCS     ?= $(wildcard *.c)
CC       := zig cc
TARGET   ?= -target wasm32-freestanding
CFLAGS   ?= -Os
WASMFLAGS = $(TARGET) -nostdlib -I$(FMRB_SDK) -Wl,--no-entry -Wl,-z,stack-size=16384 -Wl,--strip-all

$(APP).app.wasm: $(SRCS) $(FMRB_SDK)/fmrb_boundary.h $(FMRB_SDK)/fmrb_sdk_version.h
	$(CC) $(WASMFLAGS) $(CFLAGS) $(SRCS) -o $@
```

(clang なら `make CC=clang TARGET=--target=wasm32`。)

## 7. 動かす

### (a) Linux の sim で動かす

Family mruby の開発用のツリーで行う (以下の `<fmruby-core>` はその中の `fmruby-core` ディレクトリ)。

1. sim の `/app` にアプリを置く。Linux では `/app` は fmruby-core の `flash/app` ディレクトリで、
   置いたファイルが読まれる (イメージの作り直しは要らない)。その下のディレクトリがカテゴリになる。ここでは `mine`:

   ```
   mkdir -p <fmruby-core>/flash/app/mine
   cp hello.app.wasm hello.app.toml <fmruby-core>/flash/app/mine/
   ```

2. fmruby-core と fmruby-graphics-audio を Linux 向けにビルドし (それぞれで `rake build:linux`。直前が
   ESP32 向けのビルドなら先に `rake clean_all`)、sim を起動する (family-mruby で `docker compose up`)。
3. アプリを起動する:
   - ランチャーから: ランチャーは一覧を前回の起動から覚えているので、先に読み直す (タイトルバーの
     Reload ボタン、または F5)。その後 `TinyGo hello` をダブルクリックする。
   - パスを指定して: デバッグ用のクライアントを使う (Python の `msgpack` が要る)。

     ```
     python3 <fmruby-core>/tools/debug/fmrb_dbg_client.py localhost spawn path=/app/mine/hello.app.wasm
     ```

4. キーを押す。押した文字が `key` の行に出る。スペースでカウンタが 0 に戻り、`q` でアプリが閉じる
   (閉じるボタンでも閉じる)。
5. ログを見る: `docker logs fmruby_core 2>&1 | grep -E "wasm|hello"`。

### (b) ESP32-P4 のボードで WiFi 経由で動かす

ファームウェアの開発用ビルドには HTTP (port 80) のリモート操作が入っていて、ファイルの書き込みとアプリの起動が
できる。ファームウェアの書き込み直しは要らない。ボードのアドレス (ルータのクライアント一覧、または mDNS の名前
`fmruby-XXXXXX.local`) を調べ、`<device-ip>` に入れる:

```
curl -X POST "http://<device-ip>/fs/mkdir?path=/app/mine"
curl -T hello.app.wasm "http://<device-ip>/fs/put?path=/app/mine/hello.app.wasm"
curl -T hello.app.toml "http://<device-ip>/fs/put?path=/app/mine/hello.app.toml"
curl -X POST "http://<device-ip>/app/launch?path=/app/mine/hello.app.wasm"
```

どれも JSON (`{"ok":true,...}`) を返す。起動の応答には `pid` も入る。`/fs/put` はディレクトリを作らない
ので、カテゴリのディレクトリは最初に 1 回 `/fs/mkdir` で作る (既にあればエラーが返るが、問題はない)。ビルドし
直したら `.wasm` を put して起動し直す。止めるには `q`、閉じるボタン、または
`curl -X POST "http://<device-ip>/app/kill?pid=<pid>"` を使う (動いているアプリの一覧は `GET /app/list`)。

curl の代わりに、Family mruby のリポジトリの `tools/fmrb_rd_fs.rb` (`put`・`ls`・`get`・`mkdir` と対話モード) と
`tools/fmrb_rd_launch.rb` も使える:

```
ruby tools/fmrb_rd_fs.rb <device-ip> put hello.app.wasm /app/mine/hello.app.wasm
ruby tools/fmrb_rd_launch.rb <device-ip> /app/mine/hello.app.wasm
```

**開発用ビルド**のリモート操作には認証が無く、同じネットワークの誰でも使える。信頼できるネットワークでのみ
使うこと。開発用ビルドでは下の手順は要らない。

#### リリースビルドの場合: PC を登録する

**リリースビルド**は、端末で許可した PC からのリクエストだけを受け付ける。端末ごとに 1 回、次を行う:

1. 端末で Config を開き、**システム**タブの**遠隔操作**の行を左右の矢印キーで進める。値は
   `オフ` → `オン` → `PCを登録 123456` → `登録取消 N PC` → `オフ` と巡る。最初は `オフ`。`オン` はすぐ効き、
   再起動しても残る。この行は WiFi が上がっているときだけ出る。
2. 6 桁の番号が付いた `PCを登録` まで進める。新しい PC を受け付けるのは、行がこの番号を出している間だけ
   (行を離れるか Config を閉じると終わる)。
3. PC からその番号を送り、返ってきたトークンを控える:

   ```
   curl -X POST "http://<device-ip>/pair?code=<番号>"
   # {"ok":true,"token":"<token>"}
   ```

   番号は PC が 1 台登録するたびに替わる。端末が覚える PC は 4 台までで、5 台目を登録すると最も古いものが
   消える。
4. **すべての**リクエストにトークンを `X-Fmrb-Token` ヘッダで付ける:

   ```
   TOKEN=<token>
   curl -H "X-Fmrb-Token: $TOKEN" "http://<device-ip>/auth"     # 200 なら通る
   curl -H "X-Fmrb-Token: $TOKEN" -T hello.app.wasm "http://<device-ip>/fs/put?path=/app/mine/hello.app.wasm"
   curl -H "X-Fmrb-Token: $TOKEN" -X POST "http://<device-ip>/app/launch?path=/app/mine/hello.app.wasm"
   ```

トークンは再起動の後も使える。登録済みの PC は、行が `オン` になっていれば通る。`オフ` にするとリモート操作は
すぐ閉じる (開いている接続も切れる)。登録した PC をすべて取り消すには、行を `登録取消 N PC` まで進めて Save を
押す。その後は登録し直す。上の Ruby のツールでも同じことができ、`ruby tools/fmrb_rd_fs.rb <device-ip> pair <番号>`
を一度実行すれば、以降はトークンを自動で付けて送る。

リリースビルドで書き込み (`/fs/put`・`/fs/mkdir`・`/fs/del`) ができるのは `/home`・`/app`・`/mnt/sd` の下だけ。
`/app/mine/...` はそのまま使える。

応答の JSON の `guard` に理由が入る (`{"ok":false,"guard":"closed",...}`)。

| 応答 | 意味 | 対処 |
|---|---|---|
| 401 `closed` | 遠隔操作が `オフ` | 端末で `オン` にする |
| 401 `no_token` / `bad_token` | トークンが無いか、端末に登録されていないトークン (取り消された、または 5 台目の登録で消えた) | この PC を登録する |
| 403 `closed` (`/pair` の応答) | 遠隔操作が `オフ` | `オン` にしてから `PCを登録` へ進める |
| 403 `not_pairing` | 行が番号付きの `PCを登録` になっていない | 行を `PCを登録` まで進める |
| 403 `wrong` | 番号が違う (応答に残りの回数が入る) | 画面の番号を確認する |
| 403 `locked` | 番号違いが 5 回になった | 行をいったん離れて戻る (または Config を開き直す)。新しい番号が出る |
| 書き込みで 403 | `/home`・`/app`・`/mnt/sd` の外を指している | アプリは `/app` の下に置く |

ボードのログはシリアルに出る (fmruby-core の `rake monitor` か、任意のシリアルモニタ)。WiFi には流れない。

### (c) ブラウザで動かす

公開中のブラウザ版 <https://family-mruby.github.io/studio/> でも wasm のアプリが動く (同じ WAMR をページに
組み込んである)。何もインストールしなくてよい。ランチャーには各言語の tour (`C tour`・`TinyGo tour`・`Rust tour`・`Zig tour`) が入っている。
自分のアプリを動かすには:

1. アプリの 2 つのファイルを、アプリの名前のフォルダに入れる: `hello/hello.app.wasm` と `hello/hello.app.toml`
   (ほかに送りたくないファイルが無ければ、プロジェクトのディレクトリも使える。Zig の `zig-out/bin` には両方がある)。
2. ページを開き、デスクトップが出るまで待つ。画面の下の **Your files** の領域で **Add Folder...** からフォルダを
   選ぶか、フォルダをページのどこかにドロップする。一番上に `<名前>.app.toml` があるフォルダは
   `/app/usr/<フォルダ>/` (自分で足すアプリの場所) に入る。それ以外は `/home` に入る。**Files...** で
   ファイルを 1 つずつ足すときは、**into** の一覧で選んだ場所に入るので `/app/usr` を選ぶ。
3. ランチャーの一覧を読み直して (タイトルバーの Reload ボタン、または F5) アプリをダブルクリックする。
   または Shell を開いて `run /app/usr/hello/hello.app.wasm` と打つ。
4. ログはブラウザの開発者ツールのコンソール (F12) に、sim と同じ行で出る。

ファイルはブラウザのストレージに残る (`/app/usr` と `/home` はページを読み直しても消えない。**Your files** の **Backup** で
.tar に保存できる)。ビルドし直したら、もう一度フォルダを足すと新しいファイルで置き換わる。SDK より古い
ブラウザ版では、ブラウザ版に無い関数を使うアプリは起動せず、理由が表示される (8 章)。

## 8. うまくいかないとき

| 症状 | 原因と対処 |
|---|---|
| アプリの代わりに**エラーの Window** (`Error: <名前>`、クリックで閉じる) が出る | 読み込みの時点でエラーになったか、フックがトラップしたか、実行が長すぎた。理由は Window とログ (`wasm: [<名前>] <フック> stopped: <理由>`) に出る。そのアプリのフックはもう呼ばれない |
| `on_update: Exception: instruction limit exceeded` | 1 回のフックの呼び出しで実行できるのは 500 万命令まで (ESP32-P4 で約 0.9 秒)。長い処理は複数回の `OnUpdate` に分ける |
| `... Exception: unreachable` などのトラップ | たいていは Go の panic (範囲外の添字、nil、メモリ不足)。そのフックの処理を見直す。`LogInfo` を挟むと場所を絞れる |
| `No on_create, on_update or on_event in ...` | 3 つのどれも export していないので、読み込みの時点でエラーになった。`fmrb` パッケージでビルドした TinyGo のアプリは必ず export するので、C などほかの言語向けの話 |
| `wasm: [<名前>] <フック> takes N and returns M values, expected ...` | フックのシグネチャが違う (古い SDK でビルドしたアプリ)。今の SDK でビルドし直す |
| `on_event needs fmrb_event_buffer (the SDK's event buffer) or a stack pointer global (__stack_pointer) for its record` | 古い SDK でビルドしたアプリで、ファームウェアがイベントのレコードを置く場所が無い (最適化でスタックポインタが消えた小さいアプリ)。今の SDK でビルドし直す。`fmrb` パッケージは、ファームウェアがレコードを書き込む置き場 `fmrb_event_buffer` を export する (C のアプリはどれか 1 つのファイルに `FMRB_EVENT_BUFFER();` と書く) |
| `imports fmrb.<名前>, which this firmware does not have ...: the app was built with SDK X.Y.Z, newer than this firmware; update the firmware` | ファームウェアに無い関数をアプリが使っている (SDK がファームウェアより新しい)。ファームウェアを更新するか、ファームウェアに合うバージョンの SDK でビルドする。`in another shape than this firmware's` は、シグネチャの変わった関数について同じこと。バージョンの代わりに `built with a newer SDK` と出るのは、`.wasm` がバージョンを持っていないとき (「SDK のバージョン」を参照) |
| `imports <モジュール>.<名前>, but the firmware gives only "fmrb" functions` | WASI や libc の関数を import している (C の `printf` など)。使わずにビルドする |
| `... does not fit the shared wasm pool: N KB of 256 KB free (the module is N bytes with N functions ...)` | wasm のランタイムは、動いている wasm のアプリ全部のモジュールを 256 KB の 1 つのプールに置く。モジュールが使う量はバイト数ではなく関数の数で増える (ESP32-P4 で 1 つ約 120 バイト)。`other wasm apps hold the rest` と出たら、ほかの wasm のアプリを閉じる。出ていなければモジュールが大きすぎるので、小さくする (関数を減らす、`-Os`、使わないライブラリを外す) |
| `starts with N pages of memory, more than its limit of M` | モジュールのメモリの初期サイズが上限 (既定 4 ページ) より大きい。`.app.toml` の `wasm_memory_pages` を上げるか、小さく始まるようにビルドする (ビルドの設定のスタックサイズを参照) |
| `wasm_memory_pages ... must be a whole number from 1 to N` / `... is more than this machine's app frame has room for` | `.app.toml` の `wasm_memory_pages` がその端末の範囲を外れている |
| `... did not load: ...` / `... did not start: ...` | WAMR がモジュールを受け付けなかった (wasm でない、WAMR に無い機能、メモリ不足) |
| `wasm apps are not in this build` | その端末には WAMR が入っていない (ESP32-S3、または wasm のアプリに対応する前のネイティブ版・ブラウザ版) |
| ランチャーにアプリが出ない | ランチャーの一覧は前回のスキャンの結果。読み直す (タイトルバーの Reload ボタン、または F5)。パスを指定して起動してもよい |
| 背景が透ける | 色が 0x01 になっている (「Window に描く」を参照) |
| 文字や図形が出ない | `Window.Present()` を呼んでいない |

wasm のエンジンのログは、どれも `wasm:` で始まる。アプリ自身のログの行にはアプリの名前
(`app_screen_name`、無ければファイル名) が付く。sim で `hello` を動かしたときの行:

```
wasm: runtime started (pool 256 KB at ..., 156 boundary functions, ...)     # the first wasm app
wasm: [TinyGo hello] loaded /app/mine/hello.app.wasm (7538 bytes, memory 2 pages, up to N, shared pool used N) on_create on_update on_event
TinyGo hello: hello: started                                                 # the app's own LogInfo
wasm: [TinyGo hello] ended (memory 2 pages)
wasm: runtime ended (pool high mark N of 261608 bytes)                       # the last wasm app
```

**SDK のバージョン。** SDK のライブラリは、どの言語でも自分のバージョンを `.wasm` の custom section
`fmrb.sdk` に入れる (中身は `0.1.0` のようなバージョンの文字列)。TinyGo のパッケージ、
Rust の `app!` マクロ、Zig のモジュールは自動で入れ、C のアプリは `FMRB_SDK_VERSION_SECTION();` で入れる。
ファームウェアは番号を比べない。ファームウェアに無い関数を import するアプリを起動できないときに、
エラーのメッセージに表示する。中身は `wasm-objdump -s -j fmrb.sdk hello.app.wasm` (wabt) か、SDK の checkout で
`ruby tools/check_bindings.rb hello.app.wasm` (import のチェックもする) で見られる。

**メモリ。** アプリのリニアメモリは 64 KB のページ単位。TinyGo のアプリは 2 ページで始まり、確保に応じて
増える。上限は `loaded` の行の `up to N` で、どの端末でも 4 ページ (256 KB)。`.app.toml` の `wasm_memory_pages`
で変えられ、アプリのメモリプールの空きから 64 KB を引いた分 (ESP32-P4 で 14 ページ) まで上げられる。
`large_memory = 1` を書くと、端末にあれば大きいプールを使う。大きい `FileRead` や大きなスライスもここから
取る。足りなくなると Go のランタイムが panic する (上のトラップになる)。

## 9. 今の制約

- `tinygo/fmrb/raw` は境界の全部を持つ (生成物)。`fmrb` パッケージはそのうちよく使う部分を Go らしい形に
  ラップしている (描画、文字とフォント、画像、アプリの情報、時計、音、ファイル全体の FmrbFile、UART、ログ)。ほかは
  `raw` を直接呼ぶ。
- フックとレコードの形は暫定で、ファームウェアに合わせて変わることがある。
- Rust と Zig: 手書きの層がラップするのは TinyGo と同じよく使う部分。どちらもアロケータを使わない (文字列は固定の
  バッファで受け取る)。Rust の crate は crates.io にまだ出しておらず、リリースのタグもまだ無い。Go・Cargo・Zig は
  git のリポジトリの既定のブランチから SDK を取ってくる ([maintaining.ja.md](maintaining.ja.md) の「配布」)。
- wasm のアプリは ESP32-S3 のボードでは動かない (1 章)。
- 開発用ビルドのリモート操作には認証が無い。リリースビルドは、登録した PC からのリクエストだけを受け付ける (7 章の b)。
