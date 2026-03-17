package dnd5e

// Spell represents a D&D spell.
type Spell struct {
	Index           string                  `json:"index"`
	Name            string                  `json:"name"`
	Desc            []string                `json:"desc"`
	HigherLevel     []string                `json:"higher_level,omitempty"`
	Range           string                  `json:"range"`
	Components      []string                `json:"components"` // V, S, M
	Material        string                  `json:"material,omitempty"`
	Ritual          bool                    `json:"ritual"`
	Duration        string                  `json:"duration"`
	Concentration   bool                    `json:"concentration"`
	CastingTime     string                  `json:"casting_time"`
	Level           int                     `json:"level"`
	AttackType      string                  `json:"attack_type,omitempty"` // melee, ranged, none
	Damage          *SpellDamage            `json:"damage,omitempty"`
	DC              *SpellDC                `json:"dc,omitempty"`
	AreaOfEffect    *AreaOfEffect           `json:"area_of_effect,omitempty"`
	School          APIReference            `json:"school"`
	Classes         []APIReference          `json:"classes"`
	Subclasses      []APIReference          `json:"subclasses,omitempty"`
	URL             string                  `json:"url"`
}

// SpellDamage represents damage dealt by a spell at different slot levels.
type SpellDamage struct {
	DamageType      APIReference         `json:"damage_type,omitempty"`
	DamageAtSlotLevel map[string]string  `json:"damage_at_slot_level,omitempty"`
	DamageAtCharacterLevel map[string]string `json:"damage_at_character_level,omitempty"`
}

// SpellDC represents the difficulty class for a spell save.
type SpellDC struct {
	DCType     APIReference `json:"dc_type"`
	DCSuccess  string       `json:"dc_success,omitempty"` // "half", "none", etc.
}

// MagicSchool represents a school of magic (Evocation, Necromancy, etc.).
type MagicSchool struct {
	Index string   `json:"index"`
	Name  string   `json:"name"`
	Desc  string   `json:"desc,omitempty"`
	URL   string   `json:"url"`
}

// SpellLevel constants.
const (
	SpellCantrip  = 0
	SpellLevel1   = 1
	SpellLevel2   = 2
	SpellLevel3   = 3
	SpellLevel4   = 4
	SpellLevel5   = 5
	SpellLevel6   = 6
	SpellLevel7   = 7
	SpellLevel8   = 8
	SpellLevel9   = 9
)

// SpellComponent constants.
const (
	ComponentVerbal    = "V"
	ComponentSomatic   = "S"
	ComponentMaterial  = "M"
)
