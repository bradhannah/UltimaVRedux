package widgets

import (
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/bradhannah/UltimaVRedux/internal/config"
	"github.com/bradhannah/UltimaVRedux/internal/sprites"
	"github.com/bradhannah/UltimaVRedux/internal/text"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
)

func TestWhatsNewTurnsCardsWithinItsEndsAndCloses(t *testing.T) {
	setGuidanceTestResolution(t, 1280, 720)
	keyboard := newWidgetTestKeyboard(0)
	closed := 0
	dialog := NewWhatsNewDialog(text.WhatsNewCards()[:3], keyboard, func() { closed++ })
	press := func(key ebiten.Key) { keyboard.SimulateKeyPress(key); dialog.Update() }

	press(ebiten.KeyLeft)
	require.Zero(t, dialog.card, "the first card has none before it")
	require.Equal(t, "[Right] Next subject   [Esc] Close", dialog.footerGuidance())
	press(ebiten.KeyRight)
	require.Equal(t, "[Left/Right] Change subject   [Esc] Close", dialog.footerGuidance())
	press(ebiten.KeyTab)
	press(ebiten.KeyRight)
	require.Equal(t, 2, dialog.card, "the last card has none after it")
	require.Equal(t, "[Left] Turn back   [Esc] Close", dialog.footerGuidance())
	press(ebiten.KeyEscape)
	require.Equal(t, 1, closed)
}

func TestWhatsNewPictureStaysSharpWhereAWholeMultipleFits(t *testing.T) {
	for _, size := range []struct {
		width, height, stored int
		scale                 float64
		filter                ebiten.Filter
	}{
		{1280, 720, 1280, 1, ebiten.FilterNearest},
		{1366, 768, 1280, 1, ebiten.FilterNearest},
		{1600, 900, 1920, 1600.0 / 1920, ebiten.FilterLinear},
		{1920, 1080, 1920, 1, ebiten.FilterNearest},
		{2560, 1440, 1280, 2, ebiten.FilterNearest},
		{3840, 2160, 1920, 2, ebiten.FilterNearest},
	} {
		setGuidanceTestResolution(t, size.width, size.height)
		dialog := NewWhatsNewDialog(text.WhatsNewCards(), newWidgetTestKeyboard(0), func() {})
		stored, scale, filter := dialog.choosePicture()
		require.Equal(t, size.stored, stored, "window width %d", size.width)
		require.InDelta(t, size.scale, scale, 1e-9, "window width %d", size.width)
		require.Equal(t, size.filter, filter, "window width %d", size.width)
	}
}

// Every card must fit at every supported window size; 1600x900 stands for a
// window dragged to a size between them. ULTIMA5_BATCH_REVIEW_DIR saves each card.
func TestWhatsNewCardsFitEveryWindowSize(t *testing.T) {
	sizes := append(config.SupportedWindowResolutions(), config.ScreenResolution{X: 1600, Y: 900})
	for _, size := range sizes {
		setGuidanceTestResolution(t, size.X, size.Y)
		keyboard := newWidgetTestKeyboard(0)
		dialog := NewWhatsNewDialog(text.WhatsNewCards(), keyboard, func() {})
		screen := ebiten.NewImage(size.X, size.Y)
		cell := dialog.tabRect(0).Dx() - whatsNewHalves*whatsNewPadUnits*dialog.unit
		for index, card := range dialog.cards {
			where := fmt.Sprintf("%s at %dx%d", card.Tab, size.X, size.Y)
			tabWidth, _ := dialog.tabs.Font.MeasureString(card.Tab)
			require.LessOrEqual(t, int(math.Ceil(tabWidth)), cell, where)
			for _, column := range [...]struct {
				output *text.Output
				room   image.Rectangle
			}{{dialog.left, dialog.leftRect()}, {dialog.right, dialog.rightRect()}} {
				require.LessOrEqual(t, column.output.GetPanelContentLineCount(),
					column.output.GetLineCapacity(column.room.Dy()), where)
			}
			dialog.Draw(screen)
			writeBatchWidgetReview(t, screen, fmt.Sprintf("whats-new-card%d", index+1))
			keyboard.SimulateKeyPress(ebiten.KeyRight)
			dialog.Update()
		}
		screen.Deallocate()
		dialog.pictures.Dispose()
	}
}

func TestWhatsNewPicturesAreStoredAtEveryWidth(t *testing.T) {
	pictures := sprites.NewWhatsNewPictures()
	t.Cleanup(pictures.Dispose)
	for _, card := range text.WhatsNewCards() {
		for _, width := range sprites.WhatsNewPictureWidths() {
			bounds := pictures.Image(card.Picture, width).Bounds()
			require.Equal(t, width, bounds.Dx(), card.Picture)
			require.InDelta(t, float64(width)*whatsNewPictureAspect, float64(bounds.Dy()), 0.5, card.Picture)
		}
	}
}
