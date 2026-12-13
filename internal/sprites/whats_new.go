package sprites

import (
	"bytes"
	"embed"
	"fmt"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/whatsnew/*.png
var whatsNewFiles embed.FS

// WhatsNewPictureWidths lists the stored widths of every What's New picture,
// smallest first. Each is a strip cut from the game's own screen at that width.
func WhatsNewPictureWidths() []int {
	return []int{1280, 1920}
}

// WhatsNewPictures decodes the embedded What's New pictures on first use and
// keeps them until Dispose.
type WhatsNewPictures struct {
	images map[string]*ebiten.Image
}

// NewWhatsNewPictures starts with nothing decoded.
func NewWhatsNewPictures() *WhatsNewPictures {
	return &WhatsNewPictures{images: map[string]*ebiten.Image{}}
}

// Image returns the named picture at one of WhatsNewPictureWidths. The files
// are compiled in, so a missing or damaged one is a build mistake.
func (p *WhatsNewPictures) Image(name string, width int) *ebiten.Image {
	path := fmt.Sprintf("assets/whatsnew/%s-%d.png", name, width)
	if cached, ok := p.images[path]; ok {
		return cached
	}
	data, err := whatsNewFiles.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("embedded What's New picture %s: %v", path, err))
	}
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(fmt.Sprintf("decoding What's New picture %s: %v", path, err))
	}
	p.images[path] = ebiten.NewImageFromImage(decoded)

	return p.images[path]
}

// Dispose frees every decoded picture.
func (p *WhatsNewPictures) Dispose() {
	for path, picture := range p.images {
		picture.Deallocate()
		delete(p.images, path)
	}
}
