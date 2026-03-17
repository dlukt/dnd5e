package dnd5e

// Rule represents a game rule.
type Rule struct {
	Index       string         `json:"index"`
	Name        string         `json:"name"`
	Level       int            `json:"level,omitempty"`
	Desc        string         `json:"desc"`
	Subsections []APIReference `json:"subsections,omitempty"`
	URL         string         `json:"url"`
}

// RuleSection represents a section of the rules.
type RuleSection struct {
	Index   string   `json:"index"`
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Parent  APIReference `json:"parent,omitempty"`
	URL     string   `json:"url"`
}

// Language represents a language spoken in the game world.
type Language struct {
	Index     string       `json:"index"`
	Name      string       `json:"name"`
	Type      string       `json:"type"` // Standard, Exotic, etc.
	Script    string       `json:"script,omitempty"`
	TypicalSpeakers []string `json:"typical_speakers,omitempty"`
	Desc      string       `json:"desc,omitempty"`
	URL       string       `json:"url"`
}

// Proficiency represents a character proficiency (weapon, armor, skill, save).
type Proficiency struct {
	Index       string       `json:"index"`
	Name        string       `json:"name"`
	Type        string       `json:"type"` // Armor, Weapons, Skills, Saving Throws
	Classes     []APIReference `json:"classes,omitempty"`
	Races       []APIReference `json:"races,omitempty"`
	References  []APIReference `json:"references,omitempty"`
	URL         string       `json:"url"`
}

// ProficiencyType constants.
const (
	ProficiencyTypeArmor        = "Armor"
	ProficiencyTypeWeapons      = "Weapons"
	ProficiencyTypeSkills       = "Skills"
	ProficiencyTypeSavingThrows = "Saving Throws"
	ProficiencyTypeTools        = "Tools"
	ProficiencyTypeOther        = "Other"
)
