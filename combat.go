package dnd5e

// Monster represents a creature that can be encountered in the game.
type Monster struct {
	Index                string                    `json:"index"`
	Name                 string                    `json:"name"`
	Size                 string                    `json:"size"`                 // Tiny, Small, Medium, Large, Huge, Gargantuan
	Type                 string                    `json:"type"`                 // aberration, beast, celestial, etc.
	Alignment            string                    `json:"alignment"`            // lawful good, chaotic evil, unaligned, etc.
	ArmorClass           []MonsterArmorClass       `json:"armor_class"`
	HitPoints            int                       `json:"hit_points"`
	HitDice              string                    `json:"hit_dice,omitempty"`
	HitPointsRoll        string                    `json:"hit_points_roll,omitempty"`
	Speed                Speed                     `json:"speed"`
	Strength             int                       `json:"strength"`
	Dexterity            int                       `json:"dexterity"`
	Constitution         int                       `json:"constitution"`
	Intelligence         int                       `json:"intelligence"`
	Wisdom               int                       `json:"wisdom"`
	Charisma             int                       `json:"charisma"`
	Proficiencies        []MonsterProficiency      `json:"proficiencies"`
	DamageVulnerabilities []string                 `json:"damage_vulnerabilities"`
	DamageResistances    []string                  `json:"damage_resistances"`
	DamageImmunities     []string                  `json:"damage_immunities"`
	ConditionImmunities  []APIReference            `json:"condition_immunities"`
	Senses               MonsterSenses             `json:"senses"`
	Languages            string                    `json:"languages"`
	ChallengeRating      float64                   `json:"challenge_rating"`
	ProficiencyBonus     int                       `json:"proficiency_bonus"`
	XP                   int                       `json:"xp"`
	SpecialAbilities     []MonsterAction           `json:"special_abilities,omitempty"`
	Actions              []MonsterAction           `json:"actions,omitempty"`
	LegendaryActions     []MonsterAction           `json:"legendary_actions,omitempty"`
	Reactions            []MonsterAction           `json:"reactions,omitempty"`
	Image                string                    `json:"image,omitempty"`
	Forms                []APIReference            `json:"forms,omitempty"`
	URL                  string                    `json:"url"`
}

// MonsterArmorClass represents a creature's armor class.
type MonsterArmorClass struct {
	Type  string         `json:"type"`  // dex, natural, armor, spell, etc.
	Value int            `json:"value"`
	Desc  string         `json:"desc,omitempty"`
	Armor []APIReference `json:"armor,omitempty"` // Can be empty or have equipment references
}

// MonsterProficiency represents a creature's proficiency bonus for a skill or save.
type MonsterProficiency struct {
	Value       int          `json:"value"`
	Proficiency APIReference `json:"proficiency"`
}

// MonsterSenses represents a creature's sensory capabilities.
type MonsterSenses struct {
	Darkvision         string `json:"darkvision,omitempty"`
	Blindsight         string `json:"blindsight,omitempty"`
	Tremorsense        string `json:"tremorsense,omitempty"`
	Truesight          string `json:"truesight,omitempty"`
	PassivePerception  int    `json:"passive_perception,omitempty"`
}

// MonsterAction represents a monster action, special ability, or legendary action.
type MonsterAction struct {
	Name            string           `json:"name"`
	Desc            string           `json:"desc"`
	AttackBonus     int              `json:"attack_bonus,omitempty"`
	Damage          []Damage         `json:"damage,omitempty"`
	DC              *DC              `json:"dc,omitempty"`
	Usage           *MonsterUsage    `json:"usage,omitempty"`
	Actions         []MonsterSubAction `json:"actions,omitempty"`
	MultiattackType string           `json:"multiattack_type,omitempty"`
}

// MonsterUsage represents limited usage (e.g., "3/day").
type MonsterUsage struct {
	Type  string `json:"type"`  // per day, recharge, etc.
	Times int    `json:"times,omitempty"`
	Dice  string `json:"dice,omitempty"` // for recharge (e.g., "5-6")
}

// MonsterSubAction represents actions within a multiattack.
type MonsterSubAction struct {
	ActionName string `json:"action_name"`
	Count      any    `json:"count"` // Can be int or string (e.g., "Number of Heads", "1d4")
	Type       string `json:"type"`  // melee, ranged, etc.
}

// Condition represents a condition like Blinded, Paralyzed, etc.
type Condition struct {
	Index string   `json:"index"`
	Name  string   `json:"name"`
	Desc  []string `json:"desc"`
	URL   string   `json:"url"`
}

// DamageType represents a type of damage (fire, cold, slashing, etc.).
type DamageType struct {
	Index string       `json:"index"`
	Name  string       `json:"name"`
	Desc  []string     `json:"desc,omitempty"`
	URL   string       `json:"url"`
}

// Alignment represents a creature's moral and ethical tendencies.
type Alignment struct {
	Index string   `json:"index"`
	Name  string   `json:"name"`
	Abbreviation string `json:"abbreviation,omitempty"`
	Desc  string   `json:"desc,omitempty"`
	URL   string   `json:"url"`
}

// Environment represents a type of terrain (2014 only).
type Environment struct {
	Index string   `json:"index"`
	Name  string   `json:"name"`
	Desc  []string `json:"desc,omitempty"`
	URL   string   `json:"url"`
}

// CreatureType represents a category of creatures (aberration, beast, etc.).
type CreatureType string

const (
	CreatureTypeAberration CreatureType = "aberration"
	CreatureTypeBeast      CreatureType = "beast"
	CreatureTypeCelestial  CreatureType = "celestial"
	CreatureTypeConstruct  CreatureType = "construct"
	CreatureTypeDragon     CreatureType = "dragon"
	CreatureTypeElemental  CreatureType = "elemental"
	CreatureTypeFey        CreatureType = "fey"
	CreatureTypeFiend      CreatureType = "fiend"
	CreatureTypeGiant      CreatureType = "giant"
	CreatureTypeHumanoid   CreatureType = "humanoid"
	CreatureTypeMonstrosity CreatureType = "monstrosity"
	CreatureTypeOoze       CreatureType = "ooze"
	CreatureTypePlant      CreatureType = "plant"
	CreatureTypeUndead     CreatureType = "undead"
)

// SizeCategory represents a creature's size category.
type SizeCategory string

const (
	SizeTiny       SizeCategory = "Tiny"
	SizeSmall      SizeCategory = "Small"
	SizeMedium     SizeCategory = "Medium"
	SizeLarge      SizeCategory = "Large"
	SizeHuge       SizeCategory = "Huge"
	SizeGargantuan SizeCategory = "Gargantuan"
)
