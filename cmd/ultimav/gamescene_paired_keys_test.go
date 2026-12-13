package main

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"

	"github.com/bradhannah/UltimaVRedux/internal/config"
	"github.com/bradhannah/UltimaVRedux/internal/references"
	"github.com/bradhannah/UltimaVRedux/internal/ui/widgets"
	"github.com/bradhannah/UltimaVRedux/pkg/input"
)

// Each function-key reader has a second key. A Ctrl chord must do the reader's
// job and nothing else: it never falls through to its letter's own command.
func TestSecondKeysReachTheirReadersWithoutSpendingATurn(t *testing.T) {
	for _, test := range []struct {
		name    string
		keys    []ebiten.Key
		reached func(*GameScene) bool
	}{
		{"Ctrl+H is Help, not Hole up", []ebiten.Key{ebiten.KeyControlLeft, ebiten.KeyH}, func(scene *GameScene) bool {
			_, help := scene.dialogStack.PeekTopModalDialog().(*widgets.CommandHelpDialog)

			return help
		}},
		{"Ctrl+B is the last battle, not Board", []ebiten.Key{ebiten.KeyControlRight, ebiten.KeyB}, func(scene *GameScene) bool {
			said := strings.Join(strings.Fields(scene.output.GetOutputStr(false)), " ")

			return said == "No completed battle to review."
		}},
		{"F9 is quick save", []ebiten.Key{ebiten.KeyF9}, func(scene *GameScene) bool {
			return scene.secondaryKeyState == SurfaceQuitInput && scene.saveQuestionDialog != nil
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			scene, held, update, callbacks := newRunicReferenceTestScene(t, references.Britain)
			scene.output.Clear()
			date := scene.gameState.DateTime
			callbacks.Reset()
			for _, key := range test.keys {
				held[key] = true
			}
			for range 3 {
				update()
			}
			require.True(t, test.reached(scene))
			require.Equal(t, date, scene.gameState.DateTime)
			require.Empty(t, callbacks.TimeAdvanced())
		})
	}
}

func TestCtrlDSwitchesCombatDetailsAndBareDDoesNot(t *testing.T) {
	held := map[ebiten.Key]bool{}
	scene := &GameScene{
		combatHUD: newCombatHUD(),
		keyboard:  input.NewKeyboardWithKeyStateSource(-1, func(key ebiten.Key) bool { return held[key] }),
		// No settings file stands behind this: the choice is kept for the scene only.
		gameConfig: &config.UltimaVConfiguration{DebugConfiguration: &config.DebugConfiguration{}},
	}
	require.False(t, scene.handleCombatHUDInput(scene.firstKeyFor(ebiten.KeyD)), "bare D stays the original's unused key")
	require.False(t, scene.combatHUD.detail)
	held[ebiten.KeyControlLeft] = true
	require.True(t, scene.handleCombatHUDInput(scene.firstKeyFor(ebiten.KeyD)))
	require.True(t, scene.combatHUD.detail)
}
