package text

const (
	whatsNewKeysHeading     = "KEYS"
	whatsNewSettingsHeading = "IN CONFIGURE, GAMEPLAY"
)

// WhatsNewRow is one line of a card's right-hand column: Lead names a key or a
// setting and Text says what it does. Stacked puts Text on its own line.
type WhatsNewRow struct {
	Lead    string
	Text    string
	Stacked bool
}

// WhatsNewCard is one subject of the title menu's What's New tour: a tab name,
// the name of its stored picture, a few sentences and the keys or settings that
// reach it. A card says what a thing is, why it helps and how to open it; it
// never names a person, a place or an answer the player should find alone.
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
		newWhatsNewCard("journal", "Journal", "A Journal that keeps what you learn",
			"It fills in as you play: what happened and when, how each virtue's quest stands, and your last "+
				"conversation. My Notes is your own page: write a note, mark it done, find it again.",
			whatsNewKeysHeading, "Only want your own notes? Configure, Gameplay, Simple Notes Mode.",
			whatsNewKey("[F5] or [Shift+J]", "Journal"),
			whatsNewKey("[N]", "New note, in My Notes"),
			whatsNewKey("[/]", "Search")),
		newWhatsNewCard("map", "Map", "The Traveller's Map",
			"A map of Britannia that names the places you have seen. Carry a sextant and at night it shows "+
				"where you stand; Ctrl+N pins a note to the spot. Time stops while it is open.",
			whatsNewKeysHeading, "By day as well? Configure, Gameplay, Flexible Sextant Use.",
			whatsNewKey("[F6] or [Shift+M]", "Map"),
			whatsNewKey("[Ctrl+N]", "Note where you stand"),
			whatsNewKey("[Tab]", "Kind of place")),
		newWhatsNewCard("spells", "Spells", "The spell book is in the game",
			"Mix knows every spell in the Book of Lore: its words, what it does and what it needs. It says "+
				"before you commit whether you have the reagents. Cast puts what you can cast now first, and "+
				"tells why not for the rest.",
			whatsNewKeysHeading, "Spells you learn on your travels join the list as you learn them.",
			whatsNewKey("[M]", "Mix reagents"),
			whatsNewKey("[C]", "Cast"),
			whatsNewKey("[Letters]", "Find a spell by initials")),
		newWhatsNewCard("battle", "Battle", "Battles you can read",
			"Turn Order shows who acts next. The Battle Report keeps what just happened. Tab does the plain "+
				"thing: step toward a foe, or strike one in reach. Hold it to keep going.",
			whatsNewKeysHeading,
			"Long fights? Raise Combat Speed. Fewer panels? Combat Panels. Both in Configure, Gameplay.",
			whatsNewKey("[Tab]", "Advance or attack"),
			whatsNewKey("[F2]", "Combat details"),
			whatsNewKey("[PgUp]", "Battle history")),
		newWhatsNewCard("experience", "Experience", "Experience without the grind",
			"The great deeds of the quest now pay experience to the whole party, once each. A party that "+
				"follows the story keeps pace without hunting. Study, once you find a teacher, lets a member "+
				"cast one Circle higher.",
			whatsNewSettingsHeading, "",
			whatsNewSetting("Deed Experience", "None, Lean or Fuller"),
			whatsNewSetting("Share Kill Experience", "Split each kill evenly"),
			whatsNewSetting("Battle Experience", "Show each member's share")),
	}
}

func whatsNewLaterCards() []WhatsNewCard {
	return []WhatsNewCard{
		newWhatsNewCard("small", "Small things", "Small things that save time",
			"Doors open when you walk into them. Use says what an item does, Ready what your gear would "+
				"change, and shops add up the cost as you buy. Not sure of a key? Help shows the ones that "+
				"work where you stand.",
			whatsNewKeysHeading, "",
			whatsNewKey("[F1]", "Help"),
			whatsNewKey("[Ctrl+G]", "Take a whole pile"),
			whatsNewKey("[Space] twice", "Sleep through camp"),
			whatsNewKey("[F4]", "Last battle recap"),
			whatsNewKey("[F7]", "Rune chart")),
		newWhatsNewCard("rules", "Your rules", "Your game, your rules",
			"Redux bends a few of the original's rules to be kinder, and offers some of its own. Most are "+
				"switches. Configure explains each one and, where a rule was changed, which way the original went.",
			whatsNewSettingsHeading, "",
			whatsNewSetting("Flexible Sextant Use", "By day as well as night"),
			whatsNewSetting("Show Subdued Unlit Dungeons", "Dim walls without a light"),
			whatsNewSetting("Combat Speed", "Up to Ludicrous")),
		newWhatsNewCard("saves", "Saves", "Eight saves, and a quick one",
			"Keep up to eight saved games, each with a line of your own to tell them apart. Q saves to the "+
				"slot you last used, and Ctrl+Q loads it back. A game from the original can be brought in "+
				"from the title menu.",
			whatsNewKeysHeading, "Close the window in mid-game and it offers to save first.",
			whatsNewKey("[Q]", "Quick save"),
			whatsNewKey("[Ctrl+Q]", "Quick load"),
			whatsNewKey("[Esc]", "Game menu: Save, Load")),
		newWhatsNewCard("rest", "The rest", "The rest is yours to discover",
			"These pages do not tell all. Redux holds more than they show: some of it small, some of it well "+
				"hidden, none of it spoiled here. Britannia waits.",
			whatsNewKeysHeading, "What's New stays on the title menu if you want it again.",
			whatsNewKey("[Esc]", "Back to the title menu"),
			whatsNewKey("[F1]", "Help, if you lose your way")),
	}
}
