package widgets

import (
	"strings"
	"testing"

	"github.com/bradhannah/UltimaVRedux/internal/references"
	"github.com/stretchr/testify/require"
)

// While a confirm window is open over a shop, the shop behind it prints no
// instructions about that window: the window carries its own keys.
func TestShopsBehindConfirmWindowPrintNoInstructions(t *testing.T) {
	keyboard := newWidgetTestKeyboard(0)

	arms := newTestArmsShopDialog(keyboard, testArmsShopState())
	arms.phase = ArmsShopAwaitingTrade
	arms.syncPresentation()

	guild := newTestGuildShopDialog(keyboard, testGuildShopState())
	guild.phase = GuildShopAwaitingQuantity
	guild.syncPresentation()

	reagent := newTestReagentShopDialog(keyboard, testReagentShopState())
	reagent.phase = ReagentShopAwaitingQuantity
	reagent.syncPresentation()

	horse := newTestHorseShopDialog(keyboard, testHorseShopState())
	horse.phase = HorseShopAwaitingApproval
	horse.syncPresentation()

	inn := newTestInnShopDialog(keyboard, testInnShopState())
	inn.phase = InnShopAwaitingApproval
	inn.syncPresentation()

	tavern := newTestTavernShopDialog(keyboard, testTavernState(references.TavernMenuMuttonAleRations), nil)
	tavern.phase = TavernShopAwaitingApproval
	tavern.syncPresentation()

	ship := newTestShipShopDialog(keyboard, testShipShopState())
	for _, phase := range []ShipShopDialogPhase{ShipShopAwaitingPurchaseApproval, ShipShopAwaitingTravelApproval} {
		ship.phase = phase
		ship.syncPresentation()
		require.Empty(t, ship.GetShell().GetFooterView().Guidance, "ship phase %d", phase)
	}

	shops := map[string]struct {
		footer string
		body   string
	}{
		"arms":    {arms.GetShell().GetFooterView().Guidance, arms.GetDetailText()},
		"guild":   {guild.GetShell().GetFooterView().Guidance, guild.GetStatusText()},
		"reagent": {reagent.GetShell().GetFooterView().Guidance, reagent.GetDetailText()},
		"horse":   {horse.GetShell().GetFooterView().Guidance, horse.GetStatusText()},
		"inn":     {inn.GetShell().GetFooterView().Guidance, inn.GetDetailText()},
		"tavern":  {tavern.GetShell().GetFooterView().Guidance, tavern.GetWorkspaceText()},
	}
	for name, shop := range shops {
		require.Empty(t, shop.footer, name)
		lower := strings.ToLower(shop.body)
		require.NotContains(t, lower, "confirm or cancel", name)
		require.NotContains(t, lower, "approval", name)
	}
}
