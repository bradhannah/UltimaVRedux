package text

const (
	whatsNewKeysHeading     = "KEYS"
	whatsNewSettingsHeading = "IN CONFIGURE, GAMEPLAY"
)

// WhatsNewRow is one line of a card's right-hand column: Lead names a key, a
// setting or a case and Text says what it does. Stacked puts Text on its own line.
type WhatsNewRow struct {
	Lead    string
	Text    string
	Stacked bool
}

// WhatsNewCard is one subject of the title menu's What's New tour: a tab name,
// the name of its stored picture, a few sentences and the keys or settings that
// reach it. The reader knows the original, so a card says in short plain
// sentences what is different; it never names a person, a town or an answer the
// player should find alone, and hints where a thing is better found.
type WhatsNewCard struct {
	Picture string
	Tab     string
	Title   string
	Body    string
	Heading string
	Rows    []WhatsNewRow
	Note    string
}

func whatsNewKey(key, action string) WhatsNewRow {
	return WhatsNewRow{Lead: key, Text: action, Stacked: false}
}

func whatsNewSetting(name, says string) WhatsNewRow {
	return WhatsNewRow{Lead: name, Text: says, Stacked: true}
}

func newWhatsNewCard(picture, tab, title, body, heading, note string, rows ...WhatsNewRow) WhatsNewCard {
	return WhatsNewCard{
		Picture: picture, Tab: tab, Title: title, Body: body, Heading: heading, Rows: rows, Note: note,
	}
}

// WhatsNewCards returns the tour in the order its tabs show it.
func WhatsNewCards() []WhatsNewCard {
	return append(whatsNewFirstCards(), whatsNewLaterCards()...)
}

func whatsNewFirstCards() []WhatsNewCard {
	return []WhatsNewCard{
		newWhatsNewCard("journal", "Journal", "The Journal",
			"The Journal fills in as you play. It records events, tracks each virtue's quest and keeps your "+
				"last conversation. My Notes holds notes you write yourself.",
			whatsNewKeysHeading, "Simple Notes Mode, in Configure, shows only My Notes.",
			whatsNewKey("[F5] or [Shift+J]", "Journal"),
			whatsNewKey("[F8]", "New note"),
			whatsNewKey("[/]", "Search the Journal")),
		newWhatsNewCard("map", "Map", "The Traveller's Map",
			"A map of Britannia. It names each place once you have seen it. At night, a sextant shows where "+
				"you are. Add notes of your own. Time stops while the map is open.",
			whatsNewKeysHeading, "Flexible Sextant Use, in Configure, lets the sextant work by day.",
			whatsNewKey("[F6] or [Shift+M]", "Map"),
			whatsNewKey("[Ctrl+N]", "Note where you stand"),
			whatsNewKey("[Tab]", "Next category of place")),
		newWhatsNewCard("spells", "Spells", "The spell book is in the game",
			"Mix and Cast list every spell in the Book of Lore, with its words, effect and reagents. Mix "+
				"shows whether you have the reagents. Cast lists what you can cast now first, and says why "+
				"you cannot cast the rest.",
			whatsNewKeysHeading, "Spells outside the Book appear once you learn them.",
			whatsNewKey("[M]", "Mix"),
			whatsNewKey("[C]", "Cast"),
			whatsNewKey("[Letters]", "Type a spell's initials")),
		newWhatsNewCard("battle", "Battle", "Faster, clearer battles",
			"Tab will auto attack the closest enemy when possible. If none is in reach, it steps toward "+
				"one. Hold Tab to repeat. Turn Order shows who acts next. The Battle Report records the fight.",
			whatsNewKeysHeading, "In Configure: Combat Speed makes fights faster, Combat Panels hides the panels.",
			whatsNewKey("[Tab]", "Auto attack or advance"),
			whatsNewKey("[F2] or [Ctrl+D]", "Combat details"),
			whatsNewKey("[PgUp]", "Scroll the Battle Report")),
		newWhatsNewCard("light", "Light", "Light and dark",
			"Dusk and dawn fade gradually. Torches, lamps and moongates glow in their own colours. By day, "+
				"sunlight comes in through windows and open doors. You see further in the dark.",
			"AT NIGHT YOU SEE", "Show Subdued Unlit Dungeons, in Configure, shows dim walls with no light.",
			whatsNewKey("No light", "2 tiles (was 1)"),
			whatsNewKey("Torch", "3 tiles (as before)"),
			whatsNewKey("Light spell", "5 tiles (was 4)")),
	}
}

func whatsNewLaterCards() []WhatsNewCard {
	return []WhatsNewCard{
		newWhatsNewCard("experience", "Experience", "Experience for deeds",
			"Quest deeds now give experience to the whole party. Each deed pays once. A kill's experience "+
				"can be shared too. And battle is not the only teacher in Britannia.",
			whatsNewSettingsHeading, "",
			whatsNewSetting("Deed Experience", "None, Lean or Fuller"),
			whatsNewSetting("Share Kill Experience", "The party shares each kill"),
			whatsNewSetting("Battle Experience", "Lists each member's share")),
		newWhatsNewCard("small", "Small things", "Small things",
			"Doors open when you walk into them. Use says what an item does. Ready shows how an item "+
				"changes Attack and Defense. Shops total the cost as you buy. Help lists the keys that "+
				"work where you are.",
			whatsNewKeysHeading, "",
			whatsNewKey("[F1] or [Ctrl+H]", "Help"),
			whatsNewKey("[Ctrl+G]", "Take a whole pile"),
			whatsNewKey("[Space] twice", "Sleep through camp"),
			whatsNewKey("[F4] or [Ctrl+B]", "Last battle"),
			whatsNewKey("[F7] or [Ctrl+R]", "Rune chart")),
		newWhatsNewCard("rules", "Your rules", "Optional rules",
			"Redux changes some of the original's rules. Most changes are optional. Turn each on or off "+
				"in Configure, Gameplay.",
			whatsNewSettingsHeading, "",
			whatsNewSetting("Flexible Sextant Use", "The sextant works by day too"),
			whatsNewSetting("Repeated Monster Division", "Off: slimes divide only once"),
			whatsNewSetting("Remember Hidden Dungeon Discoveries", "Found doors and pits stay found")),
		newWhatsNewCard("saves", "Saves", "Eight saves and quick load",
			"Eight save slots, each with its own description. Q saves to the slot you last used. Ctrl+Q "+
				"loads it back. New Game, on the title menu, can import a saved game from the original.",
			whatsNewKeysHeading, "Closing the window in mid-game offers to save first.",
			whatsNewKey("[Q] or [F9]", "Quick save"),
			whatsNewKey("[Ctrl+Q]", "Quick load"),
			whatsNewKey("[Esc]", "Game menu: Save, Load")),
		newWhatsNewCard("rest", "The rest", "The rest is yours to discover",
			"Redux holds more than these pages show. Find the rest in Britannia.",
			whatsNewKeysHeading, "What's New stays on the title menu.",
			whatsNewKey("[Esc]", "Back to the title menu"),
			whatsNewKey("[F1]", "Help, while you play")),
	}
}
