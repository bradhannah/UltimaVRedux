package save_snapshot

// validateEquipmentHeldV29 checks that the held kinds are equipment identities,
// unique and ascending.
func validateEquipmentHeldV29(snapshot SaveSnapshot, add func(path, code, message string)) {
	for index, kind := range snapshot.EquipmentHeld {
		if kind < 0 || kind >= EquipmentCount {
			add("equipmentHeld", "out_of_range", "held equipment kind must be from 0 to 47")

			continue
		}
		if index > 0 && snapshot.EquipmentHeld[index-1] >= kind {
			add("equipmentHeld", "invalid", "held equipment kinds must be unique and ascending")
		}
	}
}
