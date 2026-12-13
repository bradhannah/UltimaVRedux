package main

import (
	"github.com/bradhannah/UltimaVRedux/internal/logging"
	"github.com/bradhannah/UltimaVRedux/internal/text"
	"github.com/bradhannah/UltimaVRedux/internal/ui/widgets"
)

// openWhatsNew shows the tour and retires the title row's mark for good.
func (m *IntroMenuScene) openWhatsNew() {
	m.notice = ""
	if !m.config.GetWhatsNewSeen() {
		if err := m.config.SetWhatsNewSeen(); err != nil {
			logging.Warnf(logging.CategoryUI, "What's New could not be remembered as opened: %v", err)
		}
	}
	var dialog *widgets.WhatsNewDialog
	dialog = widgets.NewWhatsNewDialog(text.WhatsNewCards(), m.keyboard, func() {
		m.dialogStack.MustRemoveWidgetInstance(dialog)
		m.keyboard.PrepareForTransition(0)
	})
	m.dialogStack.PushModalDialog(dialog)
}
