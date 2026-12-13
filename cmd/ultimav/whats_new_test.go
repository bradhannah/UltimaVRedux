package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"

	"github.com/bradhannah/UltimaVRedux/internal/ui/widgets"
)

func TestWhatsNewRowOpensTheTourAndEscapeReturns(t *testing.T) {
	scene := newIntroInputTestScene()
	require.True(t, scene.introMenuState().Unopened[introChoiceWhatsNew], "the row is marked until opened")
	scene.nCurrentSelection = introChoiceWhatsNew
	scene.keyboard.SimulateKeyPress(ebiten.KeyEnter)
	require.NoError(t, scene.Update(nil))
	_, open := scene.dialogStack.PeekTopModalDialog().(*widgets.WhatsNewDialog)
	require.True(t, open)

	scene.keyboard.SimulateKeyPress(ebiten.KeyEscape)
	require.NoError(t, scene.Update(nil))
	require.Zero(t, scene.dialogStack.Count())
	require.Equal(t, introChoiceWhatsNew, scene.nCurrentSelection)

	scene.config.GameplayConfiguration.WhatsNewSeen = true
	require.False(t, scene.introMenuState().Unopened[introChoiceWhatsNew], "an opened row carries no mark")
}
