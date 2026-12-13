package widgets

import (
	"image"
	"math"

	"github.com/bradhannah/UltimaVRedux/internal/display"
	"github.com/bradhannah/UltimaVRedux/internal/sprites"
	"github.com/bradhannah/UltimaVRedux/internal/text"
	ucolor "github.com/bradhannah/UltimaVRedux/pkg/color"
	"github.com/bradhannah/UltimaVRedux/pkg/input"
	"github.com/hajimehoshi/ebiten/v2"
	etext "github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	whatsNewTitle      = "WHAT'S NEW IN REDUX"
	whatsNewTabColumns = 5
	whatsNewSpacing    = 1.25
	whatsNewPadUnits   = 3
	// whatsNewTabGapUnits is the air between the two tab rows and around them,
	// so the open tab's plate touches neither its neighbours nor the rule.
	whatsNewTabGapUnits = 2
	whatsNewTextRows    = 24
	whatsNewInitialChar = 80
	// The words sit in two columns under the picture: body on the left, keys or
	// settings on the right.
	whatsNewLeftStart  = 0.0375
	whatsNewLeftEnd    = 0.4875
	whatsNewRightStart = 0.52
	whatsNewRightEnd   = 0.9625
	// A stored picture drawn at a whole multiple of its size stays sharp. One that
	// would leave more than this share of the width empty is stretched to fit instead.
	whatsNewPictureMinCover = 0.9
	// whatsNewPictureAspect is the stored strips' height over their width.
	whatsNewPictureAspect = 348.0 / 1280.0
	whatsNewHalves        = 2
)

// WhatsNewDialog is the title menu's keyboard-only tour of what Redux adds. It
// fills the screen and shows one card at a time under two rows of tabs.
type WhatsNewDialog struct {
	navigation
	cards    []text.WhatsNewCard
	pictures *sprites.WhatsNewPictures
	keyboard *input.Keyboard
	onClose  func()
	card     int
	width    int
	height   int
	unit     int
	title    *text.Output
	tabs     *text.Output
	left     *text.Output
	right    *text.Output
	footer   *text.Output
}

// NewWhatsNewDialog opens on the first card. It decodes each stored picture
// when first drawn and frees them all as it closes.
func NewWhatsNewDialog(cards []text.WhatsNewCard, keyboard *input.Keyboard, onClose func()) *WhatsNewDialog {
	if len(cards) == 0 || keyboard == nil || onClose == nil {
		panic("what's new requires cards, a keyboard and a close callback")
	}
	dialog := &WhatsNewDialog{
		navigation: newNavigation(keyboard.IsKeyHeld), cards: cards, pictures: sprites.NewWhatsNewPictures(),
		keyboard: keyboard, onClose: onClose,
		card: 0, width: 0, height: 0, unit: 1, title: nil, tabs: nil, left: nil, right: nil, footer: nil,
	}
	dialog.ensureLayout()
	keyboard.PrepareForTransition(KeyboardTransitionDelayMs)

	return dialog
}

func (d *WhatsNewDialog) ensureLayout() {
	width, height := display.GetManager().GetCurrentSize()
	if d.title != nil && width == d.width && height == d.height {
		return
	}
	d.width, d.height = width, height
	d.unit = getClassicUIPixelUnit(width, height)
	body := FontConfig{
		Size: FontSizeBody, MaxLines: whatsNewTextRows, MaxChars: whatsNewInitialChar,
		LineSpacingMultiplier: whatsNewSpacing,
	}
	_, d.title = GetScaledFontWithOutput(FontConfig{
		Size: FontSizeTitle, MaxLines: 1, MaxChars: whatsNewInitialChar, LineSpacingMultiplier: whatsNewSpacing,
	})
	d.title.AppendLine().WithAlignment(etext.AlignCenter).Text(whatsNewTitle, DialogHeaderColor).Done()
	_, d.tabs = GetScaledFontWithOutput(body)
	_, d.left = GetScaledFontWithOutput(body)
	_, d.right = GetScaledFontWithOutput(body)
	_, d.footer = GetScaledFontWithOutput(body)
	d.populate()
}

func (d *WhatsNewDialog) pad() int { return whatsNewPadUnits * d.unit }

func (d *WhatsNewDialog) ruleThickness() int { return max(1, d.unit/whatsNewHalves) }

// tabsTop is where the first tab row starts, under the title.
func (d *WhatsNewDialog) tabsTop() int {
	return d.pad() + int(math.Ceil(d.title.GetTotalHeightForLines(1))) + whatsNewTabGapUnits*d.unit
}

func (d *WhatsNewDialog) tabRect(index int) image.Rectangle {
	rowHeight := int(math.Ceil(d.tabs.GetFontHeight()))
	cell := (d.width - whatsNewHalves*d.pad()) / whatsNewTabColumns
	left := d.pad() + index%whatsNewTabColumns*cell
	top := d.tabsTop() + index/whatsNewTabColumns*(rowHeight+whatsNewTabGapUnits*d.unit)

	return image.Rect(left, top, left+cell, top+rowHeight)
}

// pictureRect is the band the picture is drawn in, between the two rules.
func (d *WhatsNewDialog) pictureRect() image.Rectangle {
	top := d.tabRect(len(d.cards)-1).Max.Y + whatsNewTabGapUnits*d.unit + d.ruleThickness()

	return image.Rect(0, top, d.width, top+int(math.Round(float64(d.width)*whatsNewPictureAspect)))
}

func (d *WhatsNewDialog) footerTop() int {
	return d.height - d.pad() - int(math.Ceil(d.footer.GetTotalHeightForLines(1)))
}

// textRect is the room a column of words has under the picture.
func (d *WhatsNewDialog) textRect(start, end float64) image.Rectangle {
	top := d.pictureRect().Max.Y + d.ruleThickness() + whatsNewHalves*d.pad()

	return image.Rect(int(float64(d.width)*start), top, int(float64(d.width)*end), d.footerTop()-d.pad())
}

func (d *WhatsNewDialog) leftRect() image.Rectangle {
	return d.textRect(whatsNewLeftStart, whatsNewLeftEnd)
}

func (d *WhatsNewDialog) rightRect() image.Rectangle {
	return d.textRect(whatsNewRightStart, whatsNewRightEnd)
}

func (d *WhatsNewDialog) populate() {
	card := d.cards[d.card]
	d.left.Reset()
	d.left.SetMaxCharsPerLine(max(1, d.left.Font.CharsForWidth(d.leftRect().Dx())))
	d.left.AppendLine().Text(card.Title, DialogLabelColor).WordWrap().Done()
	d.left.AppendLine().Text("", DialogValueColor).Done()
	d.left.AppendLine().Text(card.Body, DialogValueColor).WordWrap().Done()

	d.right.Reset()
	d.right.SetMaxCharsPerLine(max(1, d.right.Font.CharsForWidth(d.rightRect().Dx())))
	d.right.AppendLine().Text(card.Heading, DialogLabelColor).Done()
	for _, row := range card.Rows {
		if row.Stacked {
			d.right.AppendLine().Text(row.Lead, DialogControlKeyColor).Done()
			d.right.AppendLine().Text(" "+row.Text, DialogControlHintColor).WordWrap().Done()

			continue
		}
		d.right.AppendLine().Text(row.Lead, DialogControlKeyColor).
			Text(" "+row.Text, DialogControlHintColor).WordWrap().Done()
	}
	if card.Note != "" {
		d.right.AppendLine().Text("", DialogControlHintColor).Done()
		d.right.AppendLine().Text(card.Note, DialogControlHintColor).WordWrap().Done()
	}

	d.footer.Reset()
	AppendControlHints(d.footer.AppendLine().WithAlignment(etext.AlignCenter), d.footerGuidance()).Done()
}

// footerGuidance names only the turns this card has: the first has no card
// before it and the last none after.
func (d *WhatsNewDialog) footerGuidance() string {
	turn := "[Left/Right] Change subject"
	switch d.card {
	case 0:
		turn = "[Right] Next subject"
	case len(d.cards) - 1:
		turn = "[Left] Turn back"
	}

	return turn + "   [" + hintKeyEsc + "] " + hintActionClose
}

// Update turns the cards and closes on Escape. Tab and Shift+Tab turn them too,
// as they do the tabs of other windows.
func (d *WhatsNewDialog) Update() {
	d.ensureLayout()
	if d.keyboard.IsKeyPressedAndRegister(ebiten.KeyEscape) {
		d.keyboard.PrepareForTransition(KeyboardTransitionDelayMs)
		d.pictures.Dispose()
		d.onClose()

		return
	}
	step := 0
	if d.keyboard.IsKeyPressedAndRegister(ebiten.KeyTab) {
		step = 1
		if d.keyboard.IsModifierPressed(input.ModifierShift) {
			step = -1
		}
	} else if key, _ := d.Poll(d.keyboard, ebiten.KeyLeft, ebiten.KeyRight); key != nil {
		step = 1
		if *key == ebiten.KeyLeft {
			step = -1
		}
	}
	if next := min(max(d.card+step, 0), len(d.cards)-1); next != d.card {
		d.card = next
		d.populate()
	}
}

// choosePicture picks the stored width to draw in this window and how far to
// scale it. A whole multiple that nearly fills the window is drawn sharp;
// otherwise the smallest width that covers the window is fitted to it.
func (d *WhatsNewDialog) choosePicture() (int, float64, ebiten.Filter) {
	widths := sprites.WhatsNewPictureWidths()
	best, covered := widths[0], 0
	for _, width := range widths {
		if fills := d.width / width * width; fills >= covered {
			best, covered = width, fills
		}
	}
	if float64(covered) >= float64(d.width)*whatsNewPictureMinCover {
		return best, float64(covered / best), ebiten.FilterNearest
	}
	best = widths[len(widths)-1]
	for index := len(widths) - 1; index >= 0; index-- {
		if widths[index] >= d.width {
			best = widths[index]
		}
	}

	return best, float64(d.width) / float64(best), ebiten.FilterLinear
}

// Draw paints the whole screen: title, tabs, picture, words and footer.
func (d *WhatsNewDialog) Draw(screen *ebiten.Image) {
	d.ensureLayout()
	screen.Fill(ucolor.Black)
	d.title.DrawPanelContent(screen, image.Pt(0, d.pad()), d.width, etext.AlignCenter)
	d.drawTabs(screen)
	band := d.pictureRect()
	d.drawRule(screen, band.Min.Y-d.ruleThickness())
	d.drawPicture(screen, band)
	d.drawRule(screen, band.Max.Y)
	left, right := d.leftRect(), d.rightRect()
	d.left.DrawPanelContent(screen, left.Min, left.Dx(), etext.AlignStart)
	d.right.DrawPanelContent(screen, right.Min, right.Dx(), etext.AlignStart)
	d.footer.DrawPanelContent(screen, image.Pt(0, d.footerTop()), d.width, etext.AlignCenter)
}

func (d *WhatsNewDialog) drawRule(screen *ebiten.Image, top int) {
	vector.FillRect(screen, 0, float32(top), float32(d.width), float32(d.ruleThickness()), DialogRuleColor, false)
}

func (d *WhatsNewDialog) drawTabs(screen *ebiten.Image) {
	fontHeight := int(math.Ceil(d.tabs.GetFontHeight()))
	for index, card := range d.cards {
		rect := d.tabRect(index)
		colour := DialogTabColor
		if index == d.card {
			colour = DialogActiveTabText
			width, _ := d.tabs.Font.MeasureString(card.Tab)
			DrawActiveTabPlate(screen, rect, width, rect.Min.Y, fontHeight, d.unit)
		}
		d.tabs.Reset()
		d.tabs.AppendLine().WithAlignment(etext.AlignCenter).Text(card.Tab, colour).Done()
		d.tabs.DrawPanelContent(screen, rect.Min, rect.Dx(), etext.AlignCenter)
	}
}

func (d *WhatsNewDialog) drawPicture(screen *ebiten.Image, band image.Rectangle) {
	width, scale, filter := d.choosePicture()
	art := d.pictures.Image(d.cards[d.card].Picture, width)
	options := &ebiten.DrawImageOptions{Filter: filter}
	options.GeoM.Scale(scale, scale)
	options.GeoM.Translate(
		math.Round((float64(d.width)-float64(art.Bounds().Dx())*scale)/whatsNewHalves),
		float64(band.Min.Y)+math.Round((float64(band.Dy())-float64(art.Bounds().Dy())*scale)/whatsNewHalves),
	)
	screen.DrawImage(art, options)
}
