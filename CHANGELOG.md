# Changelog

Versions follow `docs/maintaining.md` ("Versions"): before 1.0.0, a change
that breaks an app is MINOR and an addition is PATCH. No version is tagged
yet; Go, Cargo and Zig take the SDK from the default branch.

## 0.1.2 (2026-12-14)

The boundary of fmruby-core after 3.5.3 (158 functions, ABI hash
`f340f801`). Additions only: no function, record or hook was removed or
changed. An app that calls either function needs a firmware that has it;
the firmware names the missing function when it refuses the app.

- `gfx_set_sprite_image_transparent`: change an image's colour key after it
  is made.
- `gfx_set_sprite_source`: a sprite instance shows one rectangle of its
  image (a character sheet in one image); `w` or `h` of 0 shows the whole
  image again.
- The tours' Sprites and Tiles pages use the Flappy pictures
  (`/usr/share/sprites/flappy/`) that every firmware image carries.

## 0.1.1 (2026-11-30)

The boundary of fmruby-core 3.1 (156 functions, ABI hash `42fa87aa`).
Additions only: no function, record or hook was removed or changed.

- **UART**: the 15 `uart_*` functions (open, close, read, read_line,
  write, bytes_available, unget, flush, clear_rx, clear_tx, send_break,
  set_baudrate, set_format, dropped, unit_mask) in every language's raw
  bindings, and a thin layer of the same shape in each: TinyGo `Uart`,
  `OpenUart` / `OpenUartWith` and `UartRefusal`; Rust `Uart::open` /
  `open_with` (a `Result` with `UartRefusal`); Zig `Uart.open` /
  `openWith` (a union of the UART and the `UartRefusal`); C
  `fmrb_uart_write_s` and `fmrb_uart_refusal_s` in `fmrb.h`. Reading never
  waits; the refusal says why a unit did not open in the same words as
  Ruby's exception.
- **Drawing**: `gfx_draw_tile_scaled_raw` (a tile drawn larger or
  smaller, optionally clipped), `gfx_picture_info` (a PNG's or a BMP's
  size without decoding it, the new record `fmrb_gfx_picture_info_t`) and
  `gfx_write_sprite_image` (RGB332 pixels into a sprite image), with
  `DrawTileScaled` / `DrawTileScaledClip`, `PictureInfo` and
  `WriteSpriteImage` (and the same in Rust and Zig; C
  `fmrb_picture_info_s`).
- **tour**: the Image page shows the picture file's size (`picture_info`),
  the Tiles page a tile at scale 2, and System+ the UART units and `U`,
  which opens UART2, sends a line and reads it back, or shows why it did
  not open.
- Docs: a UART section in the guide; functions fmruby-core keeps for Ruby
  apps only (`%a{fmrb.ruby}`) do not come to the SDK; this changelog.

## 0.1.0 (2026-11-16)

The first version: the boundary of fmruby-core's develop branch of
2026-11-16 (138 functions, ABI hash `84e75e43`) for TinyGo, Rust, Zig
and C, generated from `boundary/boundary.json`, with a hand-written thin layer per language
(the hooks, the window's drawer with sprites and tiles, the app's
information, the clipboard and stats, sound with FMSQ tunes and WAV,
whole-file access, the log), the C helper header `fmrb.h`, and the
`hello` and ten-page `tour` samples in every language.
