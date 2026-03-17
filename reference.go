// Package dnd5e provides D&D 5th Edition SRD data and game mechanics helpers.
// Data is sourced from the 5e-bits project (MIT License) and includes both
// the 2014 and 2024 SRD versions.
package dnd5e

// APIReference is a common pattern used throughout the 5e API for cross-references.
type APIReference struct {
	Index string `json:"index"`
	Name  string `json:"name"`
	URL   string `json:"url"`
}

// NamedAPIReference is an API reference that may only have a name (for inline definitions).
type NamedAPIReference struct {
	Index string `json:"index,omitempty"`
	Name  string `json:"name"`
	URL   string `json:"url,omitempty"`
}

// Choice represents a choice the player must make (e.g., skill proficiencies).
type Choice struct {
	Desc   string      `json:"desc,omitempty"`
	Choose int         `json:"choose"`
	Type   string      `json:"type"`
	From   OptionSet   `json:"from,omitempty"`
}

// OptionSet represents the source of options for a choice.
type OptionSet struct {
	OptionSetType      string       `json:"option_set_type,omitempty"`
	Options            []Option     `json:"options,omitempty"`
	EquipmentCategory  APIReference `json:"equipment_category,omitempty"`
	Reference          APIReference `json:"reference,omitempty"`
}

// Option represents a single option in an option set.
type Option struct {
	OptionType       string       `json:"option_type"`
	Item             APIReference `json:"item,omitempty"`
	Of               APIReference `json:"of,omitempty"`
	Count            int          `json:"count,omitempty"`
	Choice           *Choice      `json:"choice,omitempty"`
	String           string       `json:"string,omitempty"`
}

// Cost represents the monetary cost of equipment.
type Cost struct {
	Quantity int    `json:"quantity"`
	Unit     string `json:"unit"` // gp, sp, cp, etc.
}

// Damage represents damage dealt by weapons, spells, or abilities.
type Damage struct {
	DamageDice  string       `json:"damage_dice,omitempty"`
	DamageType  APIReference `json:"damage_type,omitempty"`
}

// DC represents a difficulty class for saving throws.
type DC struct {
	DCType      APIReference `json:"dc_type"`
	DCValue     int          `json:"dc_value"`
	SuccessType string       `json:"success_type,omitempty"` // "none", "half", etc.
}

// AreaOfEffect represents the area affected by a spell or ability.
type AreaOfEffect struct {
	Type string `json:"type"` // sphere, cylinder, cone, line, cube
	Size int    `json:"size"` // radius, length, etc. in feet
}

// Speed represents a creature's movement speeds.
type Speed struct {
	Walk       string `json:"walk,omitempty"`
	Swim       string `json:"swim,omitempty"`
	Fly        string `json:"fly,omitempty"`
	Burrow     string `json:"burrow,omitempty"`
	Climb      string `json:"climb,omitempty"`
	Hover      bool   `json:"hover,omitempty"`
}

// Version represents an SRD version (2014 or 2024).
type Version string

const (
	Version2014 Version = "2014"
	Version2024 Version = "2024"
)
