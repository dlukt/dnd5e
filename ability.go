package dnd5e

// AbilityScore represents one of the six core abilities (STR, DEX, CON, INT, WIS, CHA).
type AbilityScore struct {
	Index    string         `json:"index"`
	Name     string         `json:"name"`
	FullName string         `json:"full_name"`
	Desc     []string       `json:"desc"`
	Skills   []APIReference `json:"skills"`
	URL      string         `json:"url"`
}

// Skill represents a skill like Athletics, Stealth, Perception, etc.
type Skill struct {
	Index        string       `json:"index"`
	Name         string       `json:"name"`
	Desc         []string     `json:"desc"`
	AbilityScore APIReference `json:"ability_score"`
	URL          string       `json:"url"`
}

// Ability is a convenience type for representing ability values (1-30).
type Ability int

// Ability scores constants.
const (
	AbilityNone Ability = iota
	AbilitySTR
	AbilityDEX
	AbilityCON
	AbilityINT
	AbilityWIS
	AbilityCHA
)

// String returns the short name of the ability.
func (a Ability) String() string {
	switch a {
	case AbilitySTR:
		return "STR"
	case AbilityDEX:
		return "DEX"
	case AbilityCON:
		return "CON"
	case AbilityINT:
		return "INT"
	case AbilityWIS:
		return "WIS"
	case AbilityCHA:
		return "CHA"
	default:
		return ""
	}
}

// FullName returns the full name of the ability.
func (a Ability) FullName() string {
	switch a {
	case AbilitySTR:
		return "Strength"
	case AbilityDEX:
		return "Dexterity"
	case AbilityCON:
		return "Constitution"
	case AbilityINT:
		return "Intelligence"
	case AbilityWIS:
		return "Wisdom"
	case AbilityCHA:
		return "Charisma"
	default:
		return ""
	}
}

// ParseAbility parses an ability from its index or name.
func ParseAbility(s string) Ability {
	switch s {
	case "str", "STR", "strength", "Strength":
		return AbilitySTR
	case "dex", "DEX", "dexterity", "Dexterity":
		return AbilityDEX
	case "con", "CON", "constitution", "Constitution":
		return AbilityCON
	case "int", "INT", "intelligence", "Intelligence":
		return AbilityINT
	case "wis", "WIS", "wisdom", "Wisdom":
		return AbilityWIS
	case "cha", "CHA", "charisma", "Charisma":
		return AbilityCHA
	default:
		return AbilityNone
	}
}

// Modifier returns the ability modifier for a given ability score.
// Formula: floor((score - 10) / 2)
func Modifier(score int) int {
	// Use proper floor division for negative numbers
	diff := score - 10
	if diff >= 0 {
		return diff / 2
	}
	// For negative numbers, adjust for floor division
	return (diff - 1) / 2
}

// ModifierFloat returns the ability modifier using proper floor division.
func ModifierFloat(score float64) int {
	return int((score - 10.0) / 2.0)
}
