package widgets

import "github.com/bradhannah/UltimaVRedux/internal/references"

// readyOtherStrength is the Strength the rest of the loadout would use once the
// item is readied: everything except the item itself.
func readyOtherStrength(item *availableEquipment) int {
	return item.Preview.Resulting.Strength - item.Equipment.GetStrengthRequired()
}

// appendItemStrength says what an item costs, in the same words for a candidate
// and for an equipped item. The Strength total and its breakdown are in the
// title bar and the B window.
func (d *ReadyEquipmentDialog) appendItemStrength(equipment references.Equipment) {
	if equipment.GetStrengthRequired() == 0 {
		d.detailOutput.AppendLine().Text("No Strength required", DialogValueColor).WordWrap().Done()

		return
	}
	d.detailOutput.AppendLine().Text("Uses ", DialogLabelColor).
		Textf("%d", DialogValueColor, equipment.GetStrengthRequired()).
		Text(" Strength", DialogLabelColor).WordWrap().Done()
}
