package main

import (
	"slices"
	"strconv"

	"github.com/bradhannah/UltimaVRedux/internal/config"
	"github.com/bradhannah/UltimaVRedux/internal/text"
	"github.com/bradhannah/UltimaVRedux/internal/ui/widgets"
)

// Each entry is an Output row with natural wrapping; empty entries are real
// paragraph-spacing rows. Do not embed newlines or unsupported punctuation.
func combatSpeedHelpLines(spec config.NumericSettingSpec) []string {
	lines := []string{
		"Change how quickly combat actions and animations play.", "",
		config.FormatCombatSpeed(spec.Default) + " is normal speed.",
		"Higher values make combat faster.",
	}
	if slices.Contains(spec.Choices(), config.CombatSpeedLudicrous) {
		lines = append(lines, "Ludicrous also skips movement and missile animation.")
	}

	return append(lines, "",
		"Default: "+config.FormatCombatSpeed(spec.Default),
	)
}

// formatCombatKeyRepeat names a Combat Key Repeat choice: Off, Measured, or a
// Fast rate in actions per second.
func formatCombatKeyRepeat(value float64) string {
	switch rate := int(value); rate {
	case 0:
		return gameplaySettingOffLabel
	case config.CombatKeyRepeatMeasured:
		return "Measured"
	default:
		return "Fast " + strconv.Itoa(rate)
	}
}

func combatKeyRepeatHelpLines() []string {
	return []string{
		"Hold a key in combat to repeat it, for every party member in turn.", "",
		"Measured repeats arrows and Tab about 6 times a second.",
		"Fast also repeats A, up to 10, 20 or 30 times a second.", "",
		"Repeats begin after a short hold. Blocked, a prompt or the end of combat stops them.", "",
		"Default: " + formatCombatKeyRepeat(config.CombatKeyRepeatSpec().Default),
	}
}

func deedExperienceHelpLines() []string {
	return []string{
		"Pay the whole party experience for quest deeds.", "",
		"The original pays for kills only.", "",
		"None: no deed experience.",
		"Lean: a steady reward along the quest.",
		"Fuller: double Lean.", "",
		"Each deed pays once. Deeds already done are paid when this is turned on.", "",
		"Default: " + config.FormatDeedExperience(config.DeedExperienceSpec().Default),
	}
}

func combatPanelsHelpLines() []string {
	return []string{
		"Chooses what is drawn left of the battlefield.", "",
		"Order + Report: Turn Order above the Battle Report.",
		"Turn Order only: battle messages go to the message window.",
		"Off: no panels; battle messages go to the message window.", "",
		"Default: " + config.FormatCombatPanels(config.CombatPanelsSpec().Default),
	}
}

func actionPopupsHelpLines(spec config.NumericSettingSpec) []string {
	return []string{
		"Choose how many action messages can appear over the map at once.", "",
		"Off hides these popups.",
		"Messages still appear in the lower-right text area.", "",
		"Default: " + strconv.Itoa(int(spec.Default)),
	}
}

func (setting gameplaySettingDefinition) detailLines() []string {
	if setting.helpLines != nil {
		return setting.helpLines
	}

	return []string{setting.detail, "", setting.defaultLine}
}

// Measurement and drawing populate the same Output, including blank rows and
// wrapping. This avoids estimating paragraph height from concatenated strings.
func populateGameplayDetail(output *text.Output, setting gameplaySettingDefinition) {
	output.Reset()
	for _, line := range setting.detailLines() {
		output.AppendLine().Text(line, widgets.DialogValueColor).WordWrap().Done()
	}
}
