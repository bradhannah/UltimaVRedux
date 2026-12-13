package config

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/spf13/viper"

	"github.com/bradhannah/UltimaVRedux/internal/logging"
)

var (
	// ErrGameplayPreference reports a malformed numeric preference or specification.
	ErrGameplayPreference = errors.New("invalid gameplay preference")
	// ErrConfigurationEditing rejects an immediate write over a staged player transaction.
	ErrConfigurationEditing = errors.New("close Configuration with Apply or Cancel before changing persistent preferences")
)

const (
	gameplayCombatSpeedKey           = "Gameplay.Combat.SpeedFactor"
	gameplayCombatKeyRepeatKey       = "Gameplay.Combat.KeyRepeat"
	gameplayCombatPanelsKey          = "Gameplay.Combat.Panels"
	gameplayConfirmQuickSaveKey      = "Gameplay.Saves.ConfirmQuickSave"
	gameplayShowCombatHPBarsKey      = "Gameplay.Combat.ShowHealthBars"
	gameplayShowCombatBattleFrameKey = "Gameplay.Combat.BattleFrame"
	gameplayMaxActionPopupsKey       = "Gameplay.Presentation.MaxVisibleActionPopups"
	gameplaySimpleNotesModeKey       = "Gameplay.Presentation.SimpleNotesMode"
	gameplayHelpHintSeenKey          = "Gameplay.Presentation.HelpHintSeen"
	gameplayWhatsNewSeenKey          = "Gameplay.Presentation.WhatsNewSeen"
	gameplayDeedExperienceKey        = "Gameplay.Progression.DeedExperience"
	gameplayShareKillExperienceKey   = "Gameplay.Progression.ShareKillExperience"
	gameplayShowBattleExperienceKey  = "Gameplay.Presentation.BattleExperience"
	legacyCombatSpeedKey             = "Debug.CombatMovementSpeedFactor"
	numericGridTolerance             = 1e-9 // In step-index units; half-steps remain exactly representable.
)

// NumericSettingSpec defines a bounded discrete preference. Values are derived
// from integer step indices rather than repeated floating-point addition. A
// nonempty Values list narrows the grid to those ascending choices.
type NumericSettingSpec struct {
	Min, Max, Step, Default float64
	Values                  []float64
}

const (
	// CombatSpeedFastestAnimated is the fastest Combat Speed that still animates
	// movement and missile flight.
	CombatSpeedFastestAnimated = 20.0
	// CombatSpeedLudicrous is the stored value of the Ludicrous choice. It skips
	// movement glides, missile flight and enemy pauses; every other combat
	// presentation plays at CombatSpeedFastestAnimated.
	CombatSpeedLudicrous      = 100.0
	combatSpeedLudicrousLabel = "Ludicrous"
)

// CombatSpeedSpec returns the single specification used by persistence and UI.
// Every choice lies on the half-step grid, so percent transport stays exact.
func CombatSpeedSpec() NumericSettingSpec {
	return NumericSettingSpec{
		Min: 0.5, Max: CombatSpeedLudicrous, Step: 0.5, Default: 1, //nolint:mnd // Approved player preference domain.
		Values: []float64{0.5, 1, 1.5, 2, 3, 4, 6, 8, 12, 16, CombatSpeedFastestAnimated, CombatSpeedLudicrous},
	}
}

// FormatCombatSpeed names a Combat Speed choice for players and the Workbench.
// It omits a trailing .0, so whole speeds read 1x and 20x.
func FormatCombatSpeed(value float64) string {
	if value == CombatSpeedLudicrous {
		return combatSpeedLudicrousLabel
	}

	return strconv.FormatFloat(value, 'f', -1, 64) + "x"
}

const (
	// CombatKeyRepeatMeasured repeats held arrows and Tab at about six actions a
	// second, the pace of walking outside combat.
	CombatKeyRepeatMeasured = 6
	combatKeyRepeatFast10   = 10
	combatKeyRepeatFast20   = 20
	combatKeyRepeatFastest  = 30
)

// CombatKeyRepeatSpec returns the Combat Key Repeat choices in actions per
// second. Zero is Off, Measured (the default) repeats arrows and Tab, and Fast
// choices add A.
func CombatKeyRepeatSpec() NumericSettingSpec {
	return NumericSettingSpec{
		Min: 0, Max: combatKeyRepeatFastest, Step: 1, Default: CombatKeyRepeatMeasured,
		Values: []float64{0, CombatKeyRepeatMeasured, combatKeyRepeatFast10, combatKeyRepeatFast20, combatKeyRepeatFastest},
	}
}

// Combat Panels choices: what is drawn beside the battlefield.
const (
	// CombatPanelsOrderAndReport shows Turn Order above the Battle Report (the default).
	CombatPanelsOrderAndReport = iota
	// CombatPanelsTurnOrderOnly shows a full-height Turn Order; battle messages
	// go to the message window.
	CombatPanelsTurnOrderOnly
	// CombatPanelsOff shows no panels; battle messages go to the message window.
	CombatPanelsOff
)

// CombatPanelsSpec returns the Combat Panels choices.
func CombatPanelsSpec() NumericSettingSpec {
	return NumericSettingSpec{
		Min: CombatPanelsOrderAndReport, Max: CombatPanelsOff, Step: 1, Default: CombatPanelsOrderAndReport, Values: nil,
	}
}

// FormatCombatPanels names a Combat Panels choice for players.
func FormatCombatPanels(value float64) string {
	switch int(value) {
	case CombatPanelsTurnOrderOnly:
		return "Turn Order only"
	case CombatPanelsOff:
		return "Off"
	default:
		return "Order + Report"
	}
}

// Deed Experience choices: how much experience quest deeds pay each party member.
const (
	// DeedExperienceNone pays nothing, as in the original.
	DeedExperienceNone = iota
	// DeedExperienceLean pays the base amounts (the default).
	DeedExperienceLean
	// DeedExperienceFuller pays double the base amounts.
	DeedExperienceFuller
)

// DeedExperienceSpec returns the Deed Experience choices.
func DeedExperienceSpec() NumericSettingSpec {
	return NumericSettingSpec{
		Min: DeedExperienceNone, Max: DeedExperienceFuller, Step: 1, Default: DeedExperienceLean, Values: nil,
	}
}

// FormatDeedExperience names a Deed Experience choice for players.
func FormatDeedExperience(value float64) string {
	switch int(value) {
	case DeedExperienceLean:
		return "Lean"
	case DeedExperienceFuller:
		return "Fuller"
	default:
		return "None"
	}
}

// ActionPopupsSpec returns the integer popup preference domain; zero means Off.
func ActionPopupsSpec() NumericSettingSpec {
	return NumericSettingSpec{
		Min: 0, Max: 3, Step: 1, Default: 3, Values: nil, //nolint:mnd // Approved player preference domain.
	}
}

// Validate checks specification invariants and finite membership in Choices.
func (s NumericSettingSpec) Validate(value float64) error {
	if err := s.ValidateGrid(value); err != nil {
		return err
	}
	if len(s.Values) > 0 && !slices.Contains(s.Values, value) {
		return fmt.Errorf("%w: %g must be one of %v", ErrGameplayPreference, value, s.Values)
	}

	return nil
}

// ValidateGrid checks specification invariants and finite, bounded grid
// membership without requiring a listed value. Loading uses it to accept a
// former grid choice before moving it to the nearest current choice.
func (s NumericSettingSpec) ValidateGrid(value float64) error {
	for _, number := range []float64{s.Min, s.Max, s.Step, s.Default, value} {
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return fmt.Errorf("%w: numbers must be finite", ErrGameplayPreference)
		}
	}
	if s.Step <= 0 || s.Max < s.Min || !s.onGrid(s.Max) || !s.onGrid(s.Default) || !s.validValues() {
		return fmt.Errorf("%w: invalid numeric specification", ErrGameplayPreference)
	}
	if !s.onGrid(value) {
		return fmt.Errorf("%w: %g must be %g..%g in steps of %g", ErrGameplayPreference, value, s.Min, s.Max, s.Step)
	}

	return nil
}

func (s NumericSettingSpec) onGrid(value float64) bool {
	index := (value - s.Min) / s.Step

	return value >= s.Min && value <= s.Max && math.Abs(index-math.Round(index)) <= numericGridTolerance
}

// validValues accepts no list, or ascending grid values spanning Min..Max
// that include Default.
func (s NumericSettingSpec) validValues() bool {
	if len(s.Values) == 0 {
		return true
	}
	if s.Values[0] != s.Min || s.Values[len(s.Values)-1] != s.Max || !slices.Contains(s.Values, s.Default) {
		return false
	}
	for index, value := range s.Values {
		if !s.onGrid(value) || (index > 0 && value <= s.Values[index-1]) {
			return false
		}
	}

	return true
}

// Choices returns every allowed value in ascending order.
func (s NumericSettingSpec) Choices() []float64 {
	if len(s.Values) > 0 {
		return slices.Clone(s.Values)
	}
	last := int(math.Round((s.Max - s.Min) / s.Step))
	choices := make([]float64, 0, last+1)
	for index := range last + 1 {
		choices = append(choices, s.Min+float64(index)*s.Step)
	}

	return choices
}

// Nearest returns the allowed value closest to a finite value, clamping to the
// range; an exact midpoint between two choices resolves upward.
func (s NumericSettingSpec) Nearest(value float64) float64 {
	choices := s.Choices()
	nearest := choices[0]
	for _, choice := range choices[1:] {
		if math.Abs(value-choice) <= math.Abs(value-nearest) {
			nearest = choice
		}
	}

	return nearest
}

// Advance moves by whole choices, clamping at either boundary.
func (s NumericSettingSpec) Advance(value float64, steps int) float64 {
	if err := s.Validate(value); err != nil {
		panic(err) // Definitions and staged models are validated before use.
	}
	choices := s.Choices()
	index := int(math.Round((value - s.Min) / s.Step))
	if len(s.Values) > 0 {
		index = slices.Index(choices, value)
	}
	index = max(0, min(len(choices)-1, index+steps))

	return choices[index]
}

// ValidateGameplayConfiguration rejects invalid explicit numeric settings.
func ValidateGameplayConfiguration(settings GameplayConfiguration) error {
	if err := CombatSpeedSpec().Validate(settings.CombatSpeedFactor); err != nil {
		return fmt.Errorf("%s: %w", gameplayCombatSpeedKey, err)
	}
	if err := ActionPopupsSpec().Validate(float64(settings.MaxVisibleActionPopups)); err != nil {
		return fmt.Errorf("%s: %w", gameplayMaxActionPopupsKey, err)
	}
	if err := CombatKeyRepeatSpec().Validate(float64(settings.CombatKeyRepeat)); err != nil {
		return fmt.Errorf("%s: %w", gameplayCombatKeyRepeatKey, err)
	}
	if err := CombatPanelsSpec().Validate(float64(settings.CombatPanels)); err != nil {
		return fmt.Errorf("%s: %w", gameplayCombatPanelsKey, err)
	}
	if err := DeedExperienceSpec().Validate(float64(settings.DeedExperience)); err != nil {
		return fmt.Errorf("%s: %w", gameplayDeedExperienceKey, err)
	}

	return nil
}

// DefaultGameplayConfiguration returns a complete valid model, including numeric
// defaults. These are the only gameplay defaults: loading starts from them and
// applies what the configuration file sets, and detached settings and
// lightweight fixtures use them directly.
func DefaultGameplayConfiguration() *GameplayConfiguration {
	return &GameplayConfiguration{
		BatchMerchantTheft:              true,
		AllowRepeatedMonsterDivision:    false,
		ShowConcealedTurnOrderSlots:     true,
		PersistHiddenDungeonDiscoveries: true,
		ShowSubduedUnlitDungeons:        true,
		SmoothSurfaceMovement:           false,
		FlexibleSextantUse:              false,
		AnkhWandererBonus:               false,
		DeedExperience:                  DeedExperienceLean,
		ShareKillExperience:             false,
		ShowBattleExperience:            true,
		CombatSpeedFactor:               CombatSpeedSpec().Default,
		ConfirmQuickSave:                true,
		ShowCombatHPBars:                true,
		ShowCombatBattleFrame:           true,
		MaxVisibleActionPopups:          int(ActionPopupsSpec().Default),
		CombatKeyRepeat:                 int(CombatKeyRepeatSpec().Default),
		CombatPanels:                    CombatPanelsOrderAndReport,
		HelpHintSeen:                    false,
		WhatsNewSeen:                    false,
		SimpleNotesMode:                 false,
	}
}

// loadGameplayPreferences replaces each default with the configured value, if
// the configuration file sets one.
func (uc *UltimaVConfiguration) loadGameplayPreferences() {
	settings := DefaultGameplayConfiguration()
	uc.GameplayConfiguration = settings
	uc.configuredBoolean(&settings.BatchMerchantTheft, gameplayBatchMerchantTheftKey)
	uc.configuredBoolean(&settings.SmoothSurfaceMovement, gameplaySmoothSurfaceMovementKey)
	uc.configuredBoolean(&settings.FlexibleSextantUse, gameplayFlexibleSextantUseKey)
	uc.configuredBoolean(&settings.AnkhWandererBonus, gameplayAnkhWandererBonusKey)
	uc.configuredBoolean(&settings.ShareKillExperience, gameplayShareKillExperienceKey)
	uc.configuredBoolean(&settings.ShowBattleExperience, gameplayShowBattleExperienceKey)
	uc.configuredBoolean(&settings.AllowRepeatedMonsterDivision, "Gameplay.Combat.AllowRepeatedMonsterDivision")
	uc.configuredBoolean(&settings.ShowConcealedTurnOrderSlots, gameplayShowConcealedTurnOrderSlotsKey)
	uc.configuredBoolean(&settings.PersistHiddenDungeonDiscoveries, gameplayPersistHiddenDungeonDiscoveriesKey)
	uc.configuredBoolean(&settings.ShowSubduedUnlitDungeons, gameplayShowSubduedUnlitDungeonsKey)
	uc.configuredBoolean(&settings.ConfirmQuickSave, gameplayConfirmQuickSaveKey)
	uc.configuredBoolean(&settings.ShowCombatHPBars, gameplayShowCombatHPBarsKey)
	uc.configuredBoolean(&settings.ShowCombatBattleFrame, gameplayShowCombatBattleFrameKey)
	uc.configuredBoolean(&settings.SimpleNotesMode, gameplaySimpleNotesModeKey)
	uc.configuredBoolean(&settings.HelpHintSeen, gameplayHelpHintSeenKey)
	uc.configuredBoolean(&settings.WhatsNewSeen, gameplayWhatsNewSeenKey)
	if uc.source.IsSet(gameplayCombatSpeedKey) {
		settings.CombatSpeedFactor = uc.normalizedCombatSpeed(uc.source.GetFloat64(gameplayCombatSpeedKey), "combat speed")
	} else if uc.source.IsSet(legacyCombatSpeedKey) {
		settings.CombatSpeedFactor = uc.normalizedCombatSpeed(
			uc.source.GetFloat64(legacyCombatSpeedKey), "legacy combat speed")
	}
	if uc.source.IsSet(gameplayMaxActionPopupsKey) {
		settings.MaxVisibleActionPopups = uc.source.GetInt(gameplayMaxActionPopupsKey)
	}
	if uc.source.IsSet(gameplayCombatKeyRepeatKey) {
		settings.CombatKeyRepeat = uc.source.GetInt(gameplayCombatKeyRepeatKey)
	}
	if uc.source.IsSet(gameplayCombatPanelsKey) {
		settings.CombatPanels = uc.source.GetInt(gameplayCombatPanelsKey)
	}
	if uc.source.IsSet(gameplayDeedExperienceKey) {
		settings.DeedExperience = uc.source.GetInt(gameplayDeedExperienceKey)
	}
}

// normalizedCombatSpeed moves a legacy value, or a former canonical grid value
// such as 2.5, to the nearest current choice and records the change.
func (uc *UltimaVConfiguration) normalizedCombatSpeed(value float64, source string) float64 {
	normalized := CombatSpeedSpec().Nearest(value)
	if value != normalized {
		message := fmt.Sprintf("At load, normalized %s %g to %g.", source, value, normalized)
		uc.configurationDiagnostics = append(uc.configurationDiagnostics, message)
		logging.Warnf(logging.CategoryConfig, "%s", message)
	}

	return normalized
}

// GetCombatSpeedFactor returns the canonical master combat presentation speed.
func (uc *UltimaVConfiguration) GetCombatSpeedFactor() float64 {
	if uc == nil || uc.GameplayConfiguration == nil {
		return CombatSpeedSpec().Default
	}

	return uc.GameplayConfiguration.CombatSpeedFactor
}

// GetConfirmQuickSave defaults to confirmation when a fixture has no settings.
func (uc *UltimaVConfiguration) GetConfirmQuickSave() bool {
	return uc == nil || uc.GameplayConfiguration == nil || uc.GameplayConfiguration.ConfirmQuickSave
}

// GetSimpleNotesMode defaults to Off, showing every Journal tab.
func (uc *UltimaVConfiguration) GetSimpleNotesMode() bool {
	return uc != nil && uc.GameplayConfiguration != nil && uc.GameplayConfiguration.SimpleNotesMode
}

// GetDeedExperience returns the Deed Experience choice. A fixture without
// settings pays nothing, as the original does.
func (uc *UltimaVConfiguration) GetDeedExperience() int {
	if uc == nil || uc.GameplayConfiguration == nil {
		return DeedExperienceNone
	}

	return uc.GameplayConfiguration.DeedExperience
}

// GetShareKillExperience defaults to the original killer-takes-all rule.
func (uc *UltimaVConfiguration) GetShareKillExperience() bool {
	return uc != nil && uc.GameplayConfiguration != nil && uc.GameplayConfiguration.ShareKillExperience
}

// GetShowBattleExperience defaults to shown when a fixture has no settings.
func (uc *UltimaVConfiguration) GetShowBattleExperience() bool {
	return uc == nil || uc.GameplayConfiguration == nil || uc.GameplayConfiguration.ShowBattleExperience
}

// GetShowCombatBattleFrame defaults to framed when a fixture has no settings.
func (uc *UltimaVConfiguration) GetShowCombatBattleFrame() bool {
	return uc == nil || uc.GameplayConfiguration == nil || uc.GameplayConfiguration.ShowCombatBattleFrame
}

// GetShowCombatHPBars defaults to visible when a fixture has no settings.
func (uc *UltimaVConfiguration) GetShowCombatHPBars() bool {
	return uc == nil || uc.GameplayConfiguration == nil || uc.GameplayConfiguration.ShowCombatHPBars
}

// GetCombatKeyRepeat returns held-key repeats per second in combat; zero is Off.
func (uc *UltimaVConfiguration) GetCombatKeyRepeat() int {
	if uc == nil || uc.GameplayConfiguration == nil {
		return int(CombatKeyRepeatSpec().Default)
	}

	return uc.GameplayConfiguration.CombatKeyRepeat
}

// GetHelpHintSeen reports that Help has been opened once. A fixture without
// settings counts as seen, so it never receives the hint.
func (uc *UltimaVConfiguration) GetHelpHintSeen() bool {
	return uc == nil || uc.GameplayConfiguration == nil || uc.GameplayConfiguration.HelpHintSeen
}

// SetHelpHintSeen remembers that Help has been opened.
func (uc *UltimaVConfiguration) SetHelpHintSeen() error {
	return uc.saveGameplayPreference(func(settings *GameplayConfiguration) { settings.HelpHintSeen = true })
}

// GetWhatsNewSeen reports that What's New has been opened once. A fixture
// without settings counts as seen, so its title menu carries no mark.
func (uc *UltimaVConfiguration) GetWhatsNewSeen() bool {
	return uc == nil || uc.GameplayConfiguration == nil || uc.GameplayConfiguration.WhatsNewSeen
}

// SetWhatsNewSeen remembers that What's New has been opened.
func (uc *UltimaVConfiguration) SetWhatsNewSeen() error {
	return uc.saveGameplayPreference(func(settings *GameplayConfiguration) { settings.WhatsNewSeen = true })
}

// GetCombatPanels returns the Combat Panels choice; fixtures get the default.
func (uc *UltimaVConfiguration) GetCombatPanels() int {
	if uc == nil || uc.GameplayConfiguration == nil {
		return CombatPanelsOrderAndReport
	}

	return uc.GameplayConfiguration.CombatPanels
}

// GetMaxVisibleActionPopups preserves explicit zero (Off).
func (uc *UltimaVConfiguration) GetMaxVisibleActionPopups() int {
	if uc == nil || uc.GameplayConfiguration == nil {
		return int(ActionPopupsSpec().Default)
	}

	return uc.GameplayConfiguration.MaxVisibleActionPopups
}

// ConfigurationEditing reports a staged player transaction on this model.
func (uc *UltimaVConfiguration) ConfigurationEditing() bool {
	return uc != nil && uc.configurationEditors > 0
}

// BeginConfigurationEditing reserves persistent preference editing until release.
// Dialog owners must call the returned release function exactly once on dismissal.
func (uc *UltimaVConfiguration) BeginConfigurationEditing() func() {
	uc.configurationEditors++
	released := false

	return func() {
		if !released {
			uc.configurationEditors--
			released = true
		}
	}
}

func (uc *UltimaVConfiguration) saveGameplayPreference(update func(*GameplayConfiguration)) error {
	if uc == nil || uc.GameplayConfiguration == nil {
		return ErrGameplayConfigNil
	}
	if uc.ConfigurationEditing() {
		return ErrConfigurationEditing
	}
	staged := *uc.GameplayConfiguration
	update(&staged)
	if err := ValidateGameplayConfiguration(staged); err != nil {
		return err
	}
	if err := uc.saveConfiguration(func(candidate *viper.Viper) {
		setGameplayConfiguration(candidate, staged)
	}); err != nil {
		return fmt.Errorf("saving gameplay preference: %w", err)
	}
	*uc.GameplayConfiguration = staged

	return nil
}

// SetCombatSpeedFactor validates and persists before changing the live model.
func (uc *UltimaVConfiguration) SetCombatSpeedFactor(value float64) error {
	return uc.saveGameplayPreference(func(settings *GameplayConfiguration) { settings.CombatSpeedFactor = value })
}
