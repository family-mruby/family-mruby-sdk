// Package fmrb is the TinyGo SDK of Family mruby: the app's side of the
// boundary between a wasm app and the firmware.
//
// An app sets itself with SetApp (from an init function) and implements the
// hooks it wants: OnCreate, OnUpdate, OnEvent, OnDestroy, OnSuspend,
// OnResume, OnResize, OnQuitRequest. The firmware owns the window, its
// frame and the loop, and calls the hooks; Window draws in the area inside
// the frame, whose (0, 0) is its top-left.
//
// This package is the hand-written layer: the hooks and Go shapes for the
// common functions. Under it, package raw (fmrb/raw) is generated from the
// boundary (tools/gen_bindings.rb) and has every function, record and choice;
// call it directly for what is not wrapped here.
//
// Build with: tinygo build -target=wasm-unknown -gc=conservative -opt=z -no-debug
// (tinygo/build.rb does it).
package fmrb

import (
	"unsafe"

	"github.com/family-mruby/family-mruby-sdk/tinygo/fmrb/raw"
)

// Results of the boundary functions.
const (
	ErrFailed = raw.ErrFailed
	ErrArg    = raw.ErrArg
	None      = raw.None // nil in Ruby
)

// SDKVersion is this SDK's version.
const SDKVersion = raw.SDKVersion

func strPtr(s string) (unsafe.Pointer, int32) {
	if len(s) == 0 {
		return nil, 0
	}
	return unsafe.Pointer(unsafe.StringData(s)), int32(len(s))
}

// ---- the app's hooks

// Event types: FmrbApp::event's choices (a Symbol in Ruby).
const (
	KeyDown     = raw.AppEventTypeKeyDown
	KeyUp       = raw.AppEventTypeKeyUp
	MouseDown   = raw.AppEventTypeMouseDown
	MouseUp     = raw.AppEventTypeMouseUp
	MouseMove   = raw.AppEventTypeMouseMove
	MouseWheel  = raw.AppEventTypeMouseWheel
	GamepadDown = raw.AppEventTypeGamepadDown
	GamepadUp   = raw.AppEventTypeGamepadUp
	GamepadAxis = raw.AppEventTypeGamepadAxis
	KanaMode    = raw.AppEventTypeKanaMode
)

// Event is one input event: FmrbApp::event (raw.AppEventRecord, the firmware's
// record; it passes a pointer to it). Which fields mean something depends on
// Type, as in Ruby's event Hash: keys have Keycode, Scancode, Modifier and
// Character; mouse events X and Y (in the app's area), WX and WY (in the
// window) and, pressed or released, Button; the wheel also Delta; gamepad
// buttons GamepadID and Button; an axis GamepadID, Axis and Value; the kana
// mode Mode. The others are 0.
type Event = raw.AppEventRecord

type creator interface{ OnCreate() }

// An updater's OnUpdate returns the ms until its next call (negative: the
// firmware's default, 330 ms).
type updater interface{ OnUpdate() int32 }
type eventHandler interface{ OnEvent(ev Event) }
type destroyer interface{ OnDestroy() }
type suspender interface{ OnSuspend() }
type resumer interface{ OnResume() }
type resizer interface{ OnResize(w, h int32) }
type quitRequester interface{ OnQuitRequest() }

var theApp any

// SetApp sets the value whose hooks the firmware calls. Call it from init.
func SetApp(a any) { theApp = a }

//export on_create
func onCreate() {
	if a, ok := theApp.(creator); ok {
		a.OnCreate()
	}
}

//export on_update
func onUpdate() int32 {
	if a, ok := theApp.(updater); ok {
		return a.OnUpdate()
	}
	return -1
}

// eventBuffer is where the firmware writes the event record before it
// calls on_event (raw.EventBufferSize bytes, 8-byte aligned). The
// firmware asks for its address once, through fmrb_event_buffer. Without
// it the firmware would put the record on the app's stack, and a small app
// whose optimiser dropped the stack pointer would be refused.
var eventBuffer [raw.EventBufferSize / 8]uint64

//export fmrb_event_buffer
func fmrbEventBuffer() unsafe.Pointer {
	return unsafe.Pointer(&eventBuffer)
}

// The record is in eventBuffer: copied before the app's hook sees it.
//
//export on_event
func onEvent(ev *Event) {
	if a, ok := theApp.(eventHandler); ok {
		a.OnEvent(*ev)
	}
}

//export on_destroy
func onDestroy() {
	if a, ok := theApp.(destroyer); ok {
		a.OnDestroy()
	}
}

//export on_suspend
func onSuspend() {
	if a, ok := theApp.(suspender); ok {
		a.OnSuspend()
	}
}

//export on_resume
func onResume() {
	if a, ok := theApp.(resumer); ok {
		a.OnResume()
	}
}

//export on_resize
func onResize(w, h int32) {
	if a, ok := theApp.(resizer); ok {
		a.OnResize(w, h)
	}
}

//export on_quit_request
func onQuitRequest() {
	if a, ok := theApp.(quitRequester); ok {
		a.OnQuitRequest()
	}
}

// ---- FmrbApp (the app itself; its window functions work from any hook)

// Platforms (FmrbApp#platform).
const (
	PlatformESP32 = raw.AppPlatformEsp32
	PlatformLinux = raw.AppPlatformLinux
)

// AppT is FmrbApp: the running app and its window.
type AppT struct{}

// App is the running app.
var App AppT

// readString calls a boundary function that writes a String into the
// caller's buffer and returns its full length.
func readString(f func(out unsafe.Pointer, size int32) int32) string {
	var buf [64]byte
	n := f(unsafe.Pointer(&buf[0]), int32(len(buf)))
	if n < 0 {
		return ""
	}
	if int(n) > len(buf) {
		big := make([]byte, n)
		n = f(unsafe.Pointer(&big[0]), n)
		if n < 0 || int(n) > len(big) {
			return ""
		}
		return string(big[:n])
	}
	return string(buf[:n])
}

// (An imported function is not a value in TinyGo: each goes in a closure.)
func (AppT) Name() string {
	return readString(func(out unsafe.Pointer, size int32) int32 { return raw.AppName(out, size) })
}
func (AppT) Language() string {
	return readString(func(out unsafe.Pointer, size int32) int32 { return raw.AppLanguage(out, size) })
}
func (AppT) Pid() int32            { return raw.AppPid() }

// CreateCanvas makes another canvas of the app's own (z_offset is added to
// the window's z; transparent leaves out the colour key) and returns its
// drawer; false when it cannot (the limit is four on Modern, two on Retro).
// Present it with PresentAt. Meant for fullscreen apps.
func (AppT) CreateCanvas(width, height, zOffset int32, transparent bool, key int32) (Gfx, bool) {
	t := int32(0)
	if transparent {
		t = 1
	}
	d := raw.AppCreateCanvasGfxRaw(width, height, zOffset, t, key)
	return Gfx(d), d >= 0
}

// DeleteCanvas lets go of a canvas of CreateCanvas and its drawer.
func (AppT) DeleteCanvas(g Gfx) { raw.AppDeleteCanvasGfxRaw(int32(g)) }
func (AppT) Platform() int32       { return raw.AppPlatform() }
func (AppT) UserAreaWidth() int32  { return raw.AppUserAreaWidth() }
func (AppT) UserAreaHeight() int32 { return raw.AppUserAreaHeight() }
func (AppT) ThemeBg() int32        { return raw.AppThemeBg() }
func (AppT) ThemeFg() int32        { return raw.AppThemeFg() }
func (AppT) ThemeAccent() int32    { return raw.AppThemeAccent() }

// ScriptPath is the file the app was started from (its .app.wasm).
func (AppT) ScriptPath() string {
	return readString(func(out unsafe.Pointer, size int32) int32 { return raw.AppScriptPath(out, size) })
}

// Clock is the date and time now (FmrbApp.wallclock); ok is false when the
// device does not know it yet.
type Clock struct {
	Year                             int32
	Month, Day, Hour, Minute, Second int32
}

func Wallclock() (c Clock, ok bool) {
	var r raw.AppWallclockRecord
	if raw.AppWallclock(unsafe.Pointer(&r)) != 1 {
		return c, false
	}
	return Clock{int32(r.Year()), int32(r.Month()), int32(r.Day()), int32(r.Hour()),
		int32(r.Minute()), int32(r.Second())}, true
}

// MemoryFree is the free bytes of the whole machine's memory pool.
func MemoryFree() uint32 {
	var r raw.AppSysPoolInfoRecord
	if raw.AppSysPoolInfo(unsafe.Pointer(&r)) != 1 {
		return 0
	}
	return r.Free
}

// Clipboard is the text on the clipboard (one for every app; "" when
// empty), at most limit bytes (0: all of it) and never cut inside a
// character.
func Clipboard(limit int32) string {
	return readString(func(out unsafe.Pointer, size int32) int32 { return raw.AppClipboardRaw(limit, out, size) })
}

// SetClipboard puts text on the clipboard (false over 64 KB).
func SetClipboard(text string) bool { p, n := strPtr(text); return raw.AppSetClipboard(p, n) == 1 }

// ClipboardGen counts the clipboard's changes (to see one without reading it).
func ClipboardGen() int32 { return raw.AppClipboardGen() }

// WasmAppStats is how a wasm app (by pid) is doing: its memory in 64 KB
// pages, its .wasm's size, its hook calls and how long they took; ok is
// false when pid is not a wasm app.
func WasmAppStats(pid int32) (s raw.AppWasmAppStatsRecord, ok bool) {
	ok = raw.AppWasmAppStats(pid, unsafe.Pointer(&s)) == 1
	return s, ok
}

// WasmStats is the wasm runtime as a whole (apps running, its memory pool).
func WasmStats() (s raw.AppWasmStatsRecord, ok bool) {
	ok = raw.AppWasmStats(unsafe.Pointer(&s)) == 1
	return s, ok
}

// GfxStats is the tally of drawing commands and frames sent.
func GfxStats() (s raw.AppGfxStatsRecord, ok bool) {
	ok = raw.AppGfxStats(unsafe.Pointer(&s)) == 1
	return s, ok
}

// Stop ends the app after the hook it is called from returns.
func (AppT) Stop() { raw.AppStop() }

// UptimeUs is the microseconds since power-on.
func UptimeUs() int64 { return raw.AppUptimeUs() }

// UptimeMs is the milliseconds since power-on.
func UptimeMs() int64 { return raw.AppUptimeMs() }

// ---- FmrbAudio

// Audio is an FmrbAudio receiver: the app's sound.
type Audio int32

// NewAudio is FmrbAudio.new: the app's sound (receiver 0 for now).
func NewAudio() Audio { return 0 }

// NoteOn sounds a note on a channel with Ruby's defaults (volume 10, duty
// 2, no sweep).
func (a Audio) NoteOn(channel, freq int32) { raw.AudioNoteOnRaw(int32(a), channel, freq, 10, 2, 0) }

// NoteOnRaw is note_on with nothing left out.
func (a Audio) NoteOnRaw(channel, freq, volume, duty, sweep int32) {
	raw.AudioNoteOnRaw(int32(a), channel, freq, volume, duty, sweep)
}

func (a Audio) NoteOff(channel int32) { raw.AudioNoteOff(int32(a), channel) }

// The two APU instances that play a tune (play_slot's instance): a long
// tune on MAIN and short effects on SUB, so an effect never cuts the tune.
const (
	AudioMain int32 = 0
	AudioSub  int32 = 1
)

// LoadFmsqFile reads an FMSQ tune file into a slot; the path is on the
// graphics side (send it there with Window.SyncFile first).
func (a Audio) LoadFmsqFile(slot int32, path string) bool {
	p, n := strPtr(path)
	return raw.AudioLoadFmsqFile(int32(a), slot, p, n) >= 0
}

// PlaySlot plays the tune in a slot on an instance (AudioMain or AudioSub).
func (a Audio) PlaySlot(slot, instance int32) { raw.AudioPlaySlotRaw(int32(a), slot, instance) }

// Stop stops the tune (an NSF or an FMSQ), whichever is playing.
func (a Audio) Stop() { raw.AudioStop(int32(a)) }

// SetMainVolume sets the volume of the tune on MAIN only, 0-100 (%).
func (a Audio) SetMainVolume(percent int32) { raw.AudioSetMainVolume(int32(a), percent) }

// PlayWav plays a WAV file (mono, 16-bit PCM or IMA-ADPCM) over the APU: 1
// when it plays, 0 where it cannot (Retro), below 0 on an error.
func (a Audio) PlayWav(path string) int32 {
	p, n := strPtr(path)
	return raw.AudioPlayWav(int32(a), p, n)
}

// StopWav stops the WAV that is playing.
func (a Audio) StopWav() { raw.AudioStopWav(int32(a)) }

// ---- FmrbFile (by path; the places a Ruby app's File may read and write)

// FileRead reads a whole file; ok is false when there is none.
func FileRead(path string) (data []byte, ok bool) {
	p, n := strPtr(path)
	size := raw.FileRead(p, n, nil, 0)
	if size < 0 {
		return nil, false
	}
	if size == 0 {
		return []byte{}, true
	}
	data = make([]byte, size)
	got := raw.FileRead(p, n, unsafe.Pointer(&data[0]), size)
	if got < 0 {
		return nil, false
	}
	if got < size {
		data = data[:got]
	}
	return data, true
}

// FileWrite writes a whole file, replacing it.
func FileWrite(path string, data []byte) bool {
	p, n := strPtr(path)
	var d unsafe.Pointer
	if len(data) > 0 {
		d = unsafe.Pointer(&data[0])
	}
	return raw.FileWrite(p, n, d, int32(len(data))) == 1
}

func FileExist(path string) bool { p, n := strPtr(path); return raw.FileExist(p, n) == 1 }

// FileSize is the size in bytes; ok is false when there is no such file.
func FileSize(path string) (size int64, ok bool) {
	p, n := strPtr(path)
	size = raw.FileSize(p, n)
	return size, size >= 0
}

// FileDelete deletes a file or an empty directory.
func FileDelete(path string) bool { p, n := strPtr(path); return raw.FileDelete(p, n) == 1 }

// FileAppend adds data at the end of a file (making it when there is none).
func FileAppend(path string, data []byte) bool {
	p, n := strPtr(path)
	var d unsafe.Pointer
	if len(data) > 0 {
		d = unsafe.Pointer(&data[0])
	}
	return raw.FileAppend(p, n, d, int32(len(data))) == 1
}

// FileMkdir makes a directory.
func FileMkdir(path string) bool { p, n := strPtr(path); return raw.FileMkdir(p, n) == 1 }

// FileFreeBytes is the free space of the file system path is on; ok is
// false when it cannot be told.
func FileFreeBytes(path string) (n int64, ok bool) {
	p, pn := strPtr(path)
	n = raw.FileFreeBytes(p, pn)
	return n, n >= 0
}

// FileList is the names in a directory (a directory's with a "/" after it);
// ok is false when it cannot be read.
func FileList(dir string) (names []string, ok bool) {
	p, n := strPtr(dir)
	s := readString(func(out unsafe.Pointer, size int32) int32 { return raw.FileListRaw(p, n, out, size) })
	if raw.FileListRaw(p, n, nil, 0) < 0 {
		return nil, false
	}
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == '\n' {
			if i > start {
				names = append(names, s[start:i])
			}
			start = i + 1
		}
	}
	return names, true
}

// ---- FmrbGfx

// Gfx is a drawer: a canvas, a drawing origin and an area.
type Gfx int32

// Window is the app window's drawer, opened by the firmware before OnCreate.
const Window Gfx = 0

// Transparent as a text background leaves what is under the text.
const Transparent int32 = -1

// RGB turns 0-255 components into the firmware's 8-bit color (RGB332).
func RGB(r, g, b int32) int32 { return raw.GfxRgbTo332(r, g, b) }

func (g Gfx) AreaWidth() int32           { return raw.GfxAreaWidth(int32(g)) }
func (g Gfx) AreaHeight() int32          { return raw.GfxAreaHeight(int32(g)) }
func (g Gfx) Clear(color int32)          { raw.GfxClear(int32(g), color) }
func (g Gfx) SetPixel(x, y, color int32) { raw.GfxSetPixel(int32(g), x, y, color) }
func (g Gfx) DrawLine(x0, y0, x1, y1, color int32) {
	raw.GfxDrawLine(int32(g), x0, y0, x1, y1, color)
}
func (g Gfx) DrawRect(x, y, w, h, color int32) { raw.GfxDrawRect(int32(g), x, y, w, h, color) }
func (g Gfx) FillRect(x, y, w, h, color int32) { raw.GfxFillRect(int32(g), x, y, w, h, color) }
func (g Gfx) DrawRoundRect(x, y, w, h, r, color int32) {
	raw.GfxDrawRoundRect(int32(g), x, y, w, h, r, color)
}
func (g Gfx) FillRoundRect(x, y, w, h, r, color int32) {
	raw.GfxFillRoundRect(int32(g), x, y, w, h, r, color)
}
func (g Gfx) DrawCircle(x, y, r, color int32) { raw.GfxDrawCircle(int32(g), x, y, r, color) }
func (g Gfx) FillCircle(x, y, r, color int32) { raw.GfxFillCircle(int32(g), x, y, r, color) }
func (g Gfx) FillTriangle(x0, y0, x1, y1, x2, y2, color int32) {
	raw.GfxFillTriangle(int32(g), x0, y0, x1, y1, x2, y2, color)
}

// DrawText draws text with a transparent background.
func (g Gfx) DrawText(x, y int32, text string, color int32) {
	p, n := strPtr(text)
	raw.GfxDrawTextRaw(int32(g), x, y, p, n, color, Transparent, 0)
}

// DrawTextBg draws text on a background color (Transparent for none).
func (g Gfx) DrawTextBg(x, y int32, text string, color, bg int32) {
	p, n := strPtr(text)
	raw.GfxDrawTextRaw(int32(g), x, y, p, n, color, bg, 0)
}

// DrawTextMixed draws text that mixes ASCII (the default font) and Japanese
// (the ja font) on one line.
func (g Gfx) DrawTextMixed(x, y int32, text string, color, bg int32) {
	p, n := strPtr(text)
	raw.GfxDrawTextRaw(int32(g), x, y, p, n, color, bg, 1)
}

func (g Gfx) SetTextSize(size int32) { raw.GfxSetTextSizeRaw(int32(g), size) }

// Fonts (FmrbGfx#set_font's family).
const (
	FontDefault = raw.GfxSetFontRawFamilyDefault
	FontJa      = raw.GfxSetFontRawFamilyJa
	FontJaBold  = raw.GfxSetFontRawFamilyJaBold
)

// SetFont picks the font; size is the ja font's height (12 or 16; 0: its default).
func (g Gfx) SetFont(family, size int32) { raw.GfxSetFontRaw(int32(g), family, size) }

func (g Gfx) DrawEllipse(x, y, rx, ry, color int32) {
	raw.GfxDrawEllipse(int32(g), x, y, rx, ry, color)
}
func (g Gfx) FillEllipse(x, y, rx, ry, color int32) {
	raw.GfxFillEllipse(int32(g), x, y, rx, ry, color)
}
func (g Gfx) DrawTriangle(x0, y0, x1, y1, x2, y2, color int32) {
	raw.GfxDrawTriangle(int32(g), x0, y0, x1, y1, x2, y2, color)
}

// Image is a picture the graphics side decoded (FmrbGfx#create_image).
type Image struct{ ID, Width, Height int32 }

// SyncFile copies a file to where the graphics side reads it (dest, under
// /cache); create_image and the like read from there.
func (g Gfx) SyncFile(path, dest string) bool {
	p, n := strPtr(path)
	d, dn := strPtr(dest)
	return raw.GfxSyncFileRaw(int32(g), p, n, d, dn) == 1
}

// CreateImage decodes a picture file (PNG); ok is false when it cannot.
func (g Gfx) CreateImage(path string) (img Image, ok bool) {
	p, n := strPtr(path)
	var r raw.GfxImageInfoRecord
	if raw.GfxCreateImage(int32(g), p, n, unsafe.Pointer(&r)) != 1 {
		return img, false
	}
	return Image{int32(r.ID), int32(r.Width), int32(r.Height)}, true
}

// DrawImage draws an image at a scale (1.0: its own size).
func (g Gfx) DrawImage(img Image, x, y int32, scale float64) {
	raw.GfxDrawImageRaw(int32(g), img.ID, x, y, scale, 0)
}

func (g Gfx) DeleteImage(img Image) { raw.GfxDeleteImage(int32(g), img.ID) }

// DrawWallclock draws the time now at (x, y), formatted by the firmware;
// false when the device does not know it.
func (g Gfx) DrawWallclock(x, y, color, bg int32) bool {
	return raw.GfxDrawWallclock(int32(g), x, y, color, bg) == 1
}

// ---- sprites (SpriteImage and SpriteInstance in Ruby) and tiles

// SpriteImage is a picture on the graphics side that sprites show and
// tiles are cut from.
type SpriteImage struct{ ID, Width, Height int32 }

// Sprite is a placed sprite: one or more SpriteImages (the frames of a
// flip book) at a position. It is drawn over the canvas at each Present.
type Sprite int32

// NewSpriteImage makes a width x height sprite image; with useKey the
// pixels of key are see-through. ok is false when it cannot be made.
func (g Gfx) NewSpriteImage(width, height, key int32, useKey bool) (img SpriteImage, ok bool) {
	k := int32(0)
	if useKey {
		k = 1
	}
	id := raw.GfxCreateSpriteImage(int32(g), width, height, key, k)
	return SpriteImage{id, width, height}, id > 0
}

// LoadSpriteImage reads a PNG (or an RGB332 BMP) into a sprite image; the
// path is on the graphics side (send it there with SyncFile first).
func (g Gfx) LoadSpriteImage(img SpriteImage, path string) bool {
	p, n := strPtr(path)
	return raw.GfxLoadSpriteImage(int32(g), img.ID, p, n) >= 0
}

// DrawInto makes what is drawn next go into img, in its own coordinates;
// DrawInto with a zero SpriteImage goes back to the canvas.
func (g Gfx) DrawInto(img SpriteImage) { raw.GfxSetSpriteImageTarget(int32(g), img.ID) }

func (g Gfx) DeleteSpriteImage(img SpriteImage) { raw.GfxDeleteSpriteImage(int32(g), img.ID) }

// NewSprite places sprite images (1 to 8 frames) at (x, y) of the area; a
// larger z is nearer. ok is false when it cannot be placed.
func (g Gfx) NewSprite(frames []SpriteImage, x, y, z int32) (s Sprite, ok bool) {
	var ids [8]uint16
	n := len(frames)
	if n == 0 || n > len(ids) {
		return 0, false
	}
	for i, f := range frames {
		ids[i] = uint16(f.ID)
	}
	id := raw.GfxCreateSpriteInstance(int32(g), unsafe.Pointer(&ids[0]), int32(n), x, y, z)
	return Sprite(id), id > 0
}

// MoveSprite moves a placed sprite (shown at the next Present).
func (g Gfx) MoveSprite(s Sprite, x, y int32) { raw.GfxMoveSprite(int32(g), int32(s), x, y) }

func (g Gfx) SetSpriteVisible(s Sprite, visible bool) {
	v := int32(0)
	if visible {
		v = 1
	}
	raw.GfxSetSpriteVisible(int32(g), int32(s), v)
}

// SetSpriteFrame picks which frame a placed sprite shows (0: the first).
func (g Gfx) SetSpriteFrame(s Sprite, frame int32) { raw.GfxSetSpriteFrame(int32(g), int32(s), frame) }

// SetSpriteSource shows only the rect (x, y, w, h) of a placed sprite's
// image, cut to the image, at its position; w or h of 0 shows all of it.
func (g Gfx) SetSpriteSource(s Sprite, x, y, w, h int32) {
	raw.GfxSetSpriteSource(int32(g), int32(s), x, y, w, h)
}

// SetSpriteZ changes a placed sprite's z (a larger z is nearer) from the
// next present on; the order within one z is not defined.
func (g Gfx) SetSpriteZ(s Sprite, z int32) { raw.GfxSetSpriteZ(int32(g), int32(s), z) }

// SetVisible shows or hides an extra canvas (App.CreateCanvas). Hidden, it
// keeps its picture; its presents do not reach the screen until shown again.
// It stays hidden when the app comes back from being suspended.
func (g Gfx) SetVisible(visible bool) {
	v := int32(0)
	if visible {
		v = 1
	}
	raw.GfxSetVisible(int32(g), v)
}

// Visible is what SetVisible chose (true for the app's own canvases).
func (g Gfx) Visible() bool { return raw.GfxVisible(int32(g)) == 1 }

func (g Gfx) DeleteSprite(s Sprite) { raw.GfxDeleteSpriteInstance(int32(g), int32(s)) }

// DeleteAllSprites lets go of every placed sprite and sprite image of the
// drawer's canvas.
func (g Gfx) DeleteAllSprites() { raw.GfxDeleteAllSprites(int32(g)) }

// SetSpriteClip keeps sprites inside a rectangle of the area (a window's
// sprites start clipped to its area).
func (g Gfx) SetSpriteClip(x, y, w, h int32) { raw.GfxSetSpriteClip(int32(g), x, y, w, h) }
func (g Gfx) ClearSpriteClip()               { raw.GfxClearSpriteClip(int32(g)) }

// DrawTile draws the w x h piece of sheet at (sx, sy) to (x, y), into the
// canvas (its see-through pixels leave what is there).
func (g Gfx) DrawTile(sheet SpriteImage, sx, sy, w, h, x, y int32) {
	raw.GfxDrawTileRaw(int32(g), sheet.ID, sx, sy, w, h, x, y)
}

// DrawTileScaled is DrawTile drawn larger or smaller: a scale of 2 to 32
// turns each pixel into a scale x scale block, -2 to -32 draws 1/|scale| of
// the size (1, 0 and -1 are as is).
func (g Gfx) DrawTileScaled(sheet SpriteImage, sx, sy, w, h, x, y, scale int32) {
	raw.GfxDrawTileScaledRaw(int32(g), sheet.ID, sx, sy, w, h, x, y, scale, 0, 0, 0, 0)
}

// DrawTileScaledClip is DrawTileScaled kept inside a rectangle of the area
// (none when clipW or clipH is 0).
func (g Gfx) DrawTileScaledClip(sheet SpriteImage, sx, sy, w, h, x, y, scale, clipX, clipY, clipW, clipH int32) {
	raw.GfxDrawTileScaledRaw(int32(g), sheet.ID, sx, sy, w, h, x, y, scale, clipX, clipY, clipW, clipH)
}

// WriteSpriteImage writes RGB332 pixels (w * h bytes, top row first) into
// img from its (x, y); what falls outside it is dropped. Up to 65,536
// pixels a call. It travels with the drawing commands, so a DrawTile asked
// for earlier still draws the image as it was.
func (g Gfx) WriteSpriteImage(img SpriteImage, x, y, w, h int32, pixels []byte) bool {
	if len(pixels) == 0 {
		return false
	}
	return raw.GfxWriteSpriteImage(int32(g), img.ID, x, y, w, h, unsafe.Pointer(&pixels[0]), int32(len(pixels))) >= 0
}

// PictureInfo is what PictureInfo reads from the head of a picture file.
type PictureInfo struct {
	Width, Height int32
	Format        int32  // PicturePNG or PictureBMP
	Bytes         uint32 // the file's size
	Mtime         uint32 // when it was written (0 on a file system that keeps no time)
}

// Picture file formats (PictureInfo.Format).
const (
	PicturePNG = 1
	PictureBMP = 2 // an 8-bit (RGB332) BMP
)

// PictureInfo reads the size of a PNG or an 8-bit BMP without decoding it;
// the file is the app's own (it need not have been sent with SyncFile). ok
// is false when it is not there or cannot be read.
func (g Gfx) PictureInfo(path string) (info PictureInfo, ok bool) {
	p, n := strPtr(path)
	var r raw.GfxPictureInfoRecord
	if raw.GfxPictureInfo(int32(g), p, n, unsafe.Pointer(&r)) != 1 {
		return info, false
	}
	return PictureInfo{int32(r.Width()), int32(r.Height()), int32(r.Format()), r.Bytes(), r.Mtime()}, true
}

// Present shows what was drawn, at the window's place.
func (g Gfx) Present() { raw.GfxPresentRaw(int32(g), 0, 0, 0) }

// PresentAt puts the canvas at (x, y) on the screen (an extra canvas of
// App.CreateCanvas, which has no window to go to).
func (g Gfx) PresentAt(x, y int32) { raw.GfxPresentRaw(int32(g), x, y, 1) }

// ---- FmrbUart (UART in Ruby: a serial port on the board's pins)

// Uart is an open UART, known by its unit number (UART1 is 1). Reading
// never waits: what has not arrived yet reads as nothing, so read in every
// OnUpdate. Writing waits until the bytes are on their way. The firmware
// closes an app's UARTs when it ends. The units and pins an app may use
// depend on the board; the browser build has no UART.
type Uart int32

// Parity (OpenUartWith's and SetFormat's parity).
const (
	UartParityNone = 0
	UartParityEven = 1
	UartParityOdd  = 2
)

// UartRefusal is why OpenUart did not open: 0 when it did. The low byte is
// the reason, the next one which pin it is about (1 TX, 2 RX, 0 neither).
type UartRefusal int32

// The reasons (UartRefusal's low byte, fmrb_app_uart.h in the firmware).
const (
	UartOpened      = 0
	UartNoUnit      = 1  // no such unit on this board
	UartBadPin      = 2  // no such pin on this board
	UartNoPins      = 3  // neither TX nor RX given
	UartSamePin     = 4  // TX and RX on one pin
	UartBadBaud     = 5  // the rate is out of 300..5000000
	UartBadFormat   = 6  // data bits 5-8, stop bits 1-2, parity 0-2
	UartBadBuffer   = 7  // the receive buffer: a power of two, 16..16384
	UartSystemUnit  = 8  // the system's unit (the console, the link to the graphics side)
	UartUnitInUse   = 9  // another app has the unit open
	UartMidi        = 10 // the MIDI serial output holds the unit or the pin
	UartSystemPin   = 11 // a pin the system uses
	UartInputOnly   = 12 // a line a chip drives, asked for TX
	UartPinInUse    = 13 // held by another app, or for another use (I2C ...)
	UartFailed      = 14 // the driver did not open (or no memory)
	UartUnsupported = 15 // no UART in this environment (the browser build)
)

// UartWriteMax is the most bytes one boundary call sends; Write sends
// longer data in pieces of it.
const UartWriteMax = 4096

// OpenUart opens a unit as 8N1 (8 data bits, no parity, 1 stop bit) with a
// 4 KB receive buffer; -1 for a pin that is not used. The UartRefusal is 0
// when it opened.
func OpenUart(unit, txdPin, rxdPin, baudrate int32) (Uart, UartRefusal) {
	return OpenUartWith(unit, txdPin, rxdPin, baudrate, 8, 1, UartParityNone, 0)
}

// OpenUartWith opens a unit with every setting: data bits 5-8, stop bits 1
// or 2, a UartParity* and the receive buffer (a power of two from 16 to
// 16384; 0 is 4096).
func OpenUartWith(unit, txdPin, rxdPin, baudrate, dataBits, stopBits, parity, rxBufferSize int32) (Uart, UartRefusal) {
	if rxBufferSize == 0 {
		rxBufferSize = 4096
	}
	r := raw.UartOpen(unit, txdPin, rxdPin, baudrate, dataBits, stopBits, parity, rxBufferSize)
	if r != 0 {
		return 0, UartRefusal(r)
	}
	return Uart(unit), 0
}

// UartUnitMask is the units an app may open on this board, one bit each
// (bit 2 set: UART2).
func UartUnitMask() int32 { return raw.UartUnitMask() }

// Reason is the reason (UartNoUnit ...), without the pin.
func (r UartRefusal) Reason() int32 { return int32(r) & 255 }

// Text says why in a few words, as Ruby's exception does.
func (r UartRefusal) Text() string {
	tx := int32(r)>>8 == 1
	pin := func(t, x string) string {
		if tx {
			return t
		}
		return x
	}
	switch r.Reason() {
	case UartOpened:
		return "opened"
	case UartNoUnit:
		return "no such UART on this board"
	case UartBadPin:
		return pin("TX pin does not exist on this board", "RX pin does not exist on this board")
	case UartNoPins:
		return "give a TX pin, an RX pin or both"
	case UartSamePin:
		return "TX and RX are the same pin"
	case UartBadBaud:
		return "baudrate must be from 300 to 5000000"
	case UartBadFormat:
		return "invalid format (data bits 5-8, stop bits 1 or 2, parity 0-2)"
	case UartBadBuffer:
		return "rx buffer size must be a power of two from 16 to 16384"
	case UartSystemUnit:
		return "the UART is used by the system"
	case UartUnitInUse:
		return "the UART is in use by another app"
	case UartMidi:
		if int32(r)>>8 == 0 {
			return "the UART is used by the MIDI serial output"
		}
		return pin("TX pin is used by the MIDI serial output", "RX pin is used by the MIDI serial output")
	case UartSystemPin:
		return pin("TX pin is used by the system", "RX pin is used by the system")
	case UartInputOnly:
		return pin("TX pin is input only", "RX pin is input only")
	case UartPinInUse:
		return pin("TX pin is in use by another app or driver", "RX pin is in use by another app or driver")
	case UartUnsupported:
		return "not available in this environment"
	}
	return "the UART could not be opened"
}

// Read takes what has arrived, up to len(buf) bytes: how many, 0 when
// nothing has, below 0 when the UART is not open.
func (u Uart) Read(buf []byte) int32 {
	if len(buf) == 0 {
		return 0
	}
	return raw.UartRead(int32(u), int32(len(buf)), unsafe.Pointer(&buf[0]), int32(len(buf)))
}

// ReadLine takes one line with its "\n" into buf: its length, ok false
// while no "\n" has arrived. A line longer than buf comes in pieces of
// len(buf) bytes, each without the "\n" at its end.
func (u Uart) ReadLine(buf []byte) (n int32, ok bool) {
	if len(buf) == 0 {
		return 0, false
	}
	p := unsafe.Pointer(&buf[0])
	n = raw.UartReadLine(int32(u), p, int32(len(buf)))
	if n < 0 {
		return 0, false
	}
	if int(n) > len(buf) {
		n = raw.UartRead(int32(u), int32(len(buf)), p, int32(len(buf)))
	}
	return n, n > 0
}

// Write sends data, waiting until it is on its way; false when not all of
// it went.
func (u Uart) Write(data []byte) bool {
	for len(data) > 0 {
		n := len(data)
		if n > UartWriteMax {
			n = UartWriteMax
		}
		if raw.UartWrite(int32(u), unsafe.Pointer(&data[0]), int32(n)) != int32(n) {
			return false
		}
		data = data[n:]
	}
	return true
}

// WriteString sends a string (Ruby's write; add "\n" for puts).
func (u Uart) WriteString(s string) bool {
	return u.Write(unsafe.Slice(unsafe.StringData(s), len(s)))
}

// Available is how many received bytes can be read.
func (u Uart) Available() int32 { return raw.UartBytesAvailable(int32(u)) }

// Unget puts one byte back in front; false when the buffer is full.
func (u Uart) Unget(b byte) bool { return raw.UartUnget(int32(u), int32(b)) == 1 }

// Flush waits until what was sent has gone out (1 s at most).
func (u Uart) Flush() bool { return raw.UartFlush(int32(u)) == 1 }

// ClearRx empties the receive buffer.
func (u Uart) ClearRx() { raw.UartClearRx(int32(u)) }

// SendBreak holds the line low for ms milliseconds (a break).
func (u Uart) SendBreak(ms int32) { raw.UartSendBreak(int32(u), ms) }

// SetBaudrate changes the rate; the rate the hardware really runs at.
func (u Uart) SetBaudrate(baudrate int32) int32 { return raw.UartSetBaudrate(int32(u), baudrate) }

// SetFormat changes data bits, stop bits and parity.
func (u Uart) SetFormat(dataBits, stopBits, parity int32) bool {
	return raw.UartSetFormat(int32(u), dataBits, stopBits, parity) == 1
}

// Dropped is how many received bytes were dropped while the buffer was
// full.
func (u Uart) Dropped() int32 { return raw.UartDropped(int32(u)) }

// Close closes the UART and gives its pins back.
func (u Uart) Close() bool { return raw.UartClose(int32(u)) == 1 }

// ---- Log (the same log as a Ruby app's)

func LogDebug(msg string) { p, n := strPtr(msg); raw.LogDebugRaw(p, n) }
func LogInfo(msg string)  { p, n := strPtr(msg); raw.LogInfoRaw(p, n) }
func LogWarn(msg string)  { p, n := strPtr(msg); raw.LogWarnRaw(p, n) }
func LogError(msg string) { p, n := strPtr(msg); raw.LogErrorRaw(p, n) }

// Itoa formats an integer without strconv (keeps the app small).
func Itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := v < 0
	u := uint64(v)
	if neg {
		u = uint64(-v)
	}
	for u > 0 {
		i--
		b[i] = byte('0' + u%10)
		u /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
