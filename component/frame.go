// Copyright 2026 Unstable Build, LLC.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package component

import (
	"math"

	"github.com/unstablebuild/rune-go-sdk/term"
	"github.com/unstablebuild/rune-go-sdk/tui"
)

// FrameCharSet is a struct used to store the set of characters used to
// draw a frame.
//
// Example characters (ASCII 9472-9580):
//
//	'─', '━', '│', '┃', '┄', '┅', '┆', '┇', '┈', '┉', '┊', '┋', '┌', '┍',
//
//	'┎', '┏', '┐', '┑', '┒', '┓', '└', '┕', '┖', '┗', '┘', '┙', '┚', '┛',
//
//	'├', '┝', '┞', '┟', '┠', '┡', '┢', '┣', '┤', '┥', '┦', '┧', '┨', '┩',
//
//	'┪', '┫', '┬', '┭', '┮', '┯', '┰', '┱', '┲', '┳', '┴', '┵', '┶', '┷',
//
//	'┸', '┹', '┺', '┻', '┼', '┽', '┾', '┿', '╀', '╁', '╂', '╃', '╄', '╅',
//
//	'╆', '╇', '╈', '╉', '╊', '╋', '╌', '╍', '╎', '╏', '═', '║', '╒', '╓',
//
//	'╔', '╕', '╖', '╗', '╘', '╙', '╚', '╛', '╜', '╝', '╞', '╟', '╠', '╡',
//
//	'╢', '╣', '╤', '╥', '╦', '╧', '╨', '╩'
type FrameCharSet struct {
	TopLeft, TopRight               rune
	BottomLeft, BottomRight         rune
	HorizontalTop, VerticalLeft     rune
	HorizontalBottom, VerticalRight rune

	// Graphics names an image for each slot. Frame and DrawFrame never
	// draw these images: whatever draws the frame may draw them over the
	// border cells. The runes stay what writers that cannot draw images
	// show.
	Graphics FrameCharSetGraphics

	// Padding is the number of blank cells on each side between the
	// border and the content. Frame honours it, together with its
	// MinPadding; DrawFrame and FrameUnion ignore it and draw only the
	// border. When a frame is too small, its padding is dropped one axis
	// at a time where it would leave less than one content cell on that
	// axis, before the border itself is dropped below 3 cells.
	Padding Padding
}

// Padding is a number of cells on each side of a rectangle.
type Padding struct {
	Top, Right, Bottom, Left int
}

// Horizontal returns the sum of the left and right padding.
func (p Padding) Horizontal() int {
	return p.Left + p.Right
}

// Vertical returns the sum of the top and bottom padding.
func (p Padding) Vertical() int {
	return p.Top + p.Bottom
}

// Max returns the larger of p and o on each side.
func (p Padding) Max(o Padding) Padding {
	return Padding{
		Top:    max(p.Top, o.Top),
		Right:  max(p.Right, o.Right),
		Bottom: max(p.Bottom, o.Bottom),
		Left:   max(p.Left, o.Left),
	}
}

// collapse drops the padding of each axis on which the frame's
// interior, inner width x inner height cells, leaves no content cell.
func (p Padding) collapse(innerWidth, innerHeight int) Padding {
	if innerWidth-p.Horizontal() < 1 {
		p.Left, p.Right = 0, 0
	}
	if innerHeight-p.Vertical() < 1 {
		p.Top, p.Bottom = 0, 0
	}
	return p
}

// FrameCharSetGraphics names an image for each slot of a FrameCharSet.
// An empty URI leaves the slot to its rune.
type FrameCharSetGraphics struct {
	TopLeft, TopRight               string
	BottomLeft, BottomRight         string
	HorizontalTop, VerticalLeft     string
	HorizontalBottom, VerticalRight string

	// CornerWidth and CornerHeight are how many cells each corner's
	// image covers along the frame's top and bottom rows, and along its
	// left and right columns.
	CornerWidth, CornerHeight int

	// Overlay draws each image over its slot's rune, which shows through
	// the image's transparent pixels and keeps whatever color it is
	// drawn or shaded in. Otherwise each image replaces its rune.
	Overlay bool
}

// Empty reports whether g names no image, whatever its corner size and
// Overlay.
func (g FrameCharSetGraphics) Empty() bool {
	g.CornerWidth, g.CornerHeight, g.Overlay = 0, 0, false
	return g == FrameCharSetGraphics{}
}

// ScrollBarCharSet is the set of characters used to draw a frame's
// scroll bar: Top for its first cell and Bottom for its last when it
// spans two cells or more, and Middle for every other cell. A Top or
// Bottom left 0 is Middle, and a Middle left 0 is the frame's
// VerticalRight.
type ScrollBarCharSet struct {
	Top, Middle, Bottom rune

	// Graphics names an image for each slot. Frame never draws these
	// images: whatever draws the frame may draw them over the scroll
	// bar's cells. The runes stay what writers that cannot draw images
	// show.
	Graphics ScrollBarCharSetGraphics
}

// ScrollBarCharSetGraphics names an image for each slot of a
// ScrollBarCharSet. A Top or Bottom left empty is Middle, and an empty
// Middle leaves its cells to their runes.
type ScrollBarCharSetGraphics struct {
	Top, Middle, Bottom string

	// Overlay draws each image over its slot's rune, which shows through
	// the image's transparent pixels. Otherwise each image replaces its
	// rune.
	Overlay bool
}

// At returns the rune and the image URI of the cell i cells down from
// the top of a scroll bar height cells high, either of which may be
// empty.
func (cs ScrollBarCharSet) At(i, height int) (ch rune, uri string) {
	ch, uri = cs.Middle, cs.Graphics.Middle
	var end rune
	var endURI string
	switch {
	case height < 2:
		return
	case i == 0:
		end, endURI = cs.Top, cs.Graphics.Top
	case i == height-1:
		end, endURI = cs.Bottom, cs.Graphics.Bottom
	}
	if end != 0 {
		ch = end
	}
	if endURI != "" {
		uri = endURI
	}
	return
}

// FrameCharSetDefault returns the default FrameCharSet
// used across the library. It produces the following frame:
//
//	┌─┐
//	│ │
//	└─┘
func FrameCharSetDefault() FrameCharSet {
	return FrameCharSet{
		HorizontalTop:    '─',
		HorizontalBottom: '─',
		VerticalRight:    '│',
		VerticalLeft:     '│',
		TopLeft:          '┌',
		TopRight:         '┐',
		BottomLeft:       '└',
		BottomRight:      '┘',
	}
}

// FrameCharSetHighlight returns a charset that produces the following frame:
//
//	┏━┓
//	┃ ┃
//	┗━┛
func FrameCharSetHighlight() FrameCharSet {
	return FrameCharSet{
		HorizontalTop:    '━',
		HorizontalBottom: '━',
		VerticalLeft:     '┃',
		VerticalRight:    '┃',
		TopLeft:          '┏',
		TopRight:         '┓',
		BottomLeft:       '┗',
		BottomRight:      '┛',
	}
}

// FrameCharSetStack returns a charset that produces the following frame:
//
//	├─┤
//	│ │
//	├─┤
func FrameCharSetStack() FrameCharSet {
	return FrameCharSet{
		HorizontalTop:    '─',
		HorizontalBottom: '─',
		VerticalLeft:     '│',
		VerticalRight:    '│',
		TopLeft:          '├',
		TopRight:         '┤',
		BottomLeft:       '├',
		BottomRight:      '┤',
	}
}

// FrameCharSetStackHighlight returns a charset that produces the following frame:
//
//	┢━┪
//	┃ ┃
//	┡━┩
func FrameCharSetStackHighlight() FrameCharSet {
	return FrameCharSet{
		HorizontalTop:    '━',
		HorizontalBottom: '━',
		VerticalLeft:     '┃',
		VerticalRight:    '┃',
		TopLeft:          '┢',
		TopRight:         '┪',
		BottomLeft:       '┡',
		BottomRight:      '┩',
	}
}

// FrameCharSetStackHead returns a charset that produces the following frame:
//
//	┌─┐
//	│ │
//	├─┤
func FrameCharSetStackHead() FrameCharSet {
	return FrameCharSet{
		HorizontalTop:    '─',
		HorizontalBottom: '─',
		VerticalLeft:     '│',
		VerticalRight:    '│',
		TopLeft:          '┌',
		TopRight:         '┐',
		BottomLeft:       '├',
		BottomRight:      '┤',
	}
}

// FrameCharSetStackHeadHighlight returns a charset that produces the following frame:
//
//	┏━┓
//	┃ ┃
//	┡━┩
func FrameCharSetStackHeadHighlight() FrameCharSet {
	return FrameCharSet{
		HorizontalTop:    '━',
		HorizontalBottom: '━',
		VerticalLeft:     '┃',
		VerticalRight:    '┃',
		TopLeft:          '┏',
		TopRight:         '┓',
		BottomLeft:       '┡',
		BottomRight:      '┩',
	}
}

// FrameCharSetStackTail returns a charset that produces the following frame:
//
//	├─┤
//	│ │
//	└─┘
func FrameCharSetStackTail() FrameCharSet {
	return FrameCharSet{
		HorizontalTop:    '─',
		HorizontalBottom: '─',
		VerticalLeft:     '│',
		VerticalRight:    '│',
		TopLeft:          '├',
		TopRight:         '┤',
		BottomLeft:       '└',
		BottomRight:      '┘',
	}
}

// FrameCharSetStackTailHighlight returns a charset that produces the following frame:
//
//	┢━┪
//	┃ ┃
//	┗━┛
func FrameCharSetStackTailHighlight() FrameCharSet {
	return FrameCharSet{
		HorizontalTop:    '━',
		HorizontalBottom: '━',
		VerticalLeft:     '┃',
		VerticalRight:    '┃',
		TopLeft:          '┢',
		TopRight:         '┪',
		BottomLeft:       '┗',
		BottomRight:      '┛',
	}
}

// Frame is a Component that simply draws a border around a nested component.
// By default, uses FrameCharSetDefault() for the border characters.
//
// Note that this component can achieve other effects (highlight, frame)
// by setting the right cell characters and/or attributes.
type Frame struct {
	FrameCharSet
	term.Attributes
	ScrollBarAttributes term.Attributes
	ScrollBarCharSet    ScrollBarCharSet

	// MinPadding is the least padding the owner of the frame wants
	// between the border and the content. The frame lays out the larger
	// of it and FrameCharSet.Padding on each side; see EffectivePadding.
	MinPadding Padding

	// PaddingAttributes are the attributes of the blank padding cells.
	// The zero value keeps whatever background is underneath them.
	PaddingAttributes term.Attributes

	content         Virtual[tui.Component]
	bwidth, bheight int
	width, height   int
	sized           bool
	// laidPadding is the EffectivePadding the last layout used, before
	// it collapsed to fit.
	laidPadding Padding
}

var _ WithAttributes = (*Frame)(nil)
var _ Responsive = (*Frame)(nil)
var _ Floating = (*Frame)(nil)

// NewFrame allocates storage and initializes a new frame with the given
// border attributes and underlying component.
func NewFrame(content tui.Component) (f *Frame) {
	f = new(Frame)
	f.Init(content)
	return
}

// Init initializes this frame with the given Component and border attributes.
func (f *Frame) Init(content tui.Component) {
	f.content.C = content
	f.FrameCharSet = FrameCharSetDefault()
}

// Content returns the underlying Component.
func (f *Frame) Content() tui.Component {
	return f.content.C
}

// Dimensions satisfies Floating. If the underlying component
// is not a Floating component this method panics.
func (f *Frame) Dimensions() (width, height int) {
	width, height = f.content.C.(Floating).Dimensions()
	pad := f.EffectivePadding()
	pad = pad.collapse(width+pad.Horizontal(), height+pad.Vertical())
	width += 2 + pad.Horizontal()
	height += 2 + pad.Vertical()
	return
}

// EffectivePadding returns the padding the frame lays out between its
// border and its content: the larger of FrameCharSet.Padding and
// MinPadding on each side. A frame too small for it drops it as
// described in FrameCharSet.Padding.
func (f *Frame) EffectivePadding() Padding {
	return f.Padding.Max(f.MinPadding)
}

// SetFrameCharSet replaces the frame's charset and lays out the content
// again at once if that changes its effective padding.
func (f *Frame) SetFrameCharSet(cs FrameCharSet) {
	f.FrameCharSet = cs
	f.relayout()
}

// SetMinPadding replaces the frame's MinPadding and lays out the
// content again at once if that changes its effective padding.
func (f *Frame) SetMinPadding(p Padding) {
	f.MinPadding = p
	f.relayout()
}

func (f *Frame) relayout() {
	if f.sized && f.laidPadding != f.EffectivePadding() {
		f.Resize(f.width, f.height)
	}
}

// SetContent updates the underlying component and resizes it
// to conform to this frame's width and height.
func (f *Frame) SetContent(content tui.Component) {
	f.SetContentResize(content, true)
}

// SetContentResize allows clients to control whether content
// is resized during this method call.
func (f *Frame) SetContentResize(content tui.Component, resize bool) {
	f.content.C = content
	if resize {
		f.Resize(f.width, f.height)
	}
}

// SetAttr satisfies WithAttributes. This method only changes
// frame attr if underlying content does not satisfy WithAttributes.
func (f *Frame) SetAttr(attr term.Attributes) (ret term.Attributes) {
	ret = f.Attributes
	f.Attributes = attr
	w, ok := f.content.C.(WithAttributes)
	if ok {
		ret = w.SetAttr(attr)
	}
	return
}

// Resize updates this frame with a new width and height. If width or height
// is smaller than 3 cells, the border will not be drawn.
func (f *Frame) Resize(width, height int) {
	f.width, f.height, f.sized = width, height, true
	f.laidPadding = f.EffectivePadding()

	// deactivate frame if there's not space for content
	if width < 3 || height < 3 {
		f.bwidth, f.bheight = 0, 0
		f.content.Resize(max(0, width), max(0, height))
		f.content.Move(term.Coordinates{})
		return
	}
	f.bwidth, f.bheight = 2, 2

	pad := f.laidPadding.collapse(width-2, height-2)
	f.content.Resize(width-2-pad.Horizontal(), height-2-pad.Vertical())
	f.content.Move(term.Coordinates{X: 1 + pad.Left, Y: 1 + pad.Top})
}

// Height satisfies component.Responsive. It panics if underlying component is
// not component.Responsive.
func (f *Frame) Height(width int) int {
	if width < 3 {
		return f.content.C.(Responsive).Height(width)
	}
	pad := f.EffectivePadding().collapse(width-2, math.MaxInt32)
	ret := f.content.C.(Responsive).Height(width - 2 - pad.Horizontal())
	// Ensure that Height is consistent with Resize
	// behaviour on height or width < 3.
	// This forces return height to at least be >= 3
	if ret == 0 {
		ret = 1
	}
	ret += 2 + pad.Vertical()
	return ret
}

// Draw draws this frame's border and contents to the given Writer.
func (f *Frame) Draw(w term.Writer) {
	f.relayout()
	if f.bwidth == 0 || f.bheight == 0 {
		f.content.Draw(w)
		return
	}
	limitX, limitY := f.width-1, f.height-1
	DrawFrame(w, f.FrameCharSet, f.Attributes, limitX, limitY)
	f.drawPadding(w)
	f.content.Draw(w)

	offset, height, ok := f.ScrollBar()
	if !ok {
		return
	}

	for i := range height {
		ch, _ := f.ScrollBarCharSet.At(i, height)
		if ch == 0 {
			ch = f.VerticalRight
		}
		w.SetCell(term.Coordinates{X: limitX, Y: offset.Y + i},
			term.NewCell(ch, 1, f.ScrollBarAttributes))
	}
}

func (f *Frame) drawPadding(w term.Writer) {
	attrs := f.PaddingAttributes
	if attrs == (term.Attributes{}) {
		attrs.Attrs = term.AttrKeepBackground
	}
	cell := term.NewCell(' ', 1, attrs)
	pos := f.content.Position()
	cw, ch := f.content.Width(), f.content.Height()
	for y := 1; y < f.height-1; y++ {
		inRows := y >= pos.Y && y < pos.Y+ch
		for x := 1; x < f.width-1; x++ {
			if inRows && x >= pos.X && x < pos.X+cw {
				continue
			}
			w.SetCell(term.Coordinates{X: x, Y: y}, cell)
		}
	}
}

// ContentPosition returns the position of the content inside this frame,
// past its border and padding.
func (f *Frame) ContentPosition() term.Coordinates {
	return f.content.Position()
}

// ContentSize returns the size and width of the inner content.
func (f *Frame) ContentSize() (int, int) {
	return f.content.Width(), f.content.Height()
}

// ScrollBar returns the position and height of the scrollbar, if a scroll bar
// is to be drawn, otherwise it returns false.
func (f *Frame) ScrollBar() (pos term.Coordinates, height int, ok bool) {
	scrollable, ok := f.content.C.(Scrollable)
	if !ok {
		return
	}

	maxOffset := scrollable.MaxSeekOffset()
	if maxOffset == 0 {
		return
	}

	offset, height := calculateScrollBar(scrollable.SeekOffset(), maxOffset, f.height)
	return term.Coordinates{Y: offset, X: f.width - 1}, height, true
}

func calculateScrollBar(offset, maxOffset, height int) (
	proportionalOffset, proportionalHeight int,
) {
	effectiveHeight := height - 2
	rows := maxOffset + effectiveHeight
	proportionalOffset = 1 + int(
		math.Floor(float64((offset*effectiveHeight))/float64(rows)))
	proportionalHeight = int(math.Max(1,
		math.Ceil(float64(effectiveHeight*effectiveHeight)/float64(rows))))
	return
}

// DrawFrame draws a frame at 0, 0, limitX, limitY, with the given FrameCharSet.
func DrawFrame(
	w term.Writer, f FrameCharSet, attrs term.Attributes, limitX, limitY int,
) {
	for i := 0; i < limitX; i++ {
		w.SetCell(term.Coordinates{X: i, Y: 0},
			term.NewCell(f.HorizontalTop, 1, attrs))
		w.SetCell(term.Coordinates{X: i, Y: limitY},
			term.NewCell(f.HorizontalBottom, 1, attrs))
	}

	for i := 0; i < limitY; i++ {
		w.SetCell(term.Coordinates{X: 0, Y: i},
			term.NewCell(f.VerticalLeft, 1, attrs))
		w.SetCell(term.Coordinates{X: limitX, Y: i},
			term.NewCell(f.VerticalRight, 1, attrs))
	}

	w.SetCell(term.Coordinates{X: 0, Y: 0},
		term.NewCell(f.TopLeft, 1, attrs))

	w.SetCell(term.Coordinates{X: limitX, Y: 0},
		term.NewCell(f.TopRight, 1, attrs))

	w.SetCell(term.Coordinates{X: 0, Y: limitY},
		term.NewCell(f.BottomLeft, 1, attrs))

	w.SetCell(term.Coordinates{X: limitX, Y: limitY},
		term.NewCell(f.BottomRight, 1, attrs))
}
