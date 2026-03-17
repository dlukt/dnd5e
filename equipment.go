package dnd5e

// Equipment represents any item in the game (weapons, armor, gear, etc.).
type Equipment struct {
	Index             string               `json:"index"`
	Name              string               `json:"name"`
	EquipmentCategory APIReference         `json:"equipment_category"`

	// Weapon fields
	WeaponCategory string               `json:"weapon_category,omitempty"`  // Simple, Martial
	WeaponRange    string               `json:"weapon_range,omitempty"`     // Melee, Ranged
	CategoryRange  string               `json:"category_range,omitempty"`   // Simple Melee, Martial Ranged, etc.
	Damage         *WeaponDamage        `json:"damage,omitempty"`
	Range          *WeaponRange         `json:"range,omitempty"`
	Properties     []APIReference       `json:"properties,omitempty"`
	TwoHandedDamage *WeaponDamage       `json:"two_handed_damage,omitempty"`

	// Armor fields
	ArmorCategory     string         `json:"armor_category,omitempty"`    // Light, Medium, Heavy, Shield
	AC                *ArmorClass    `json:"armor_class,omitempty"`
	StrMinimum        int            `json:"str_minimum,omitempty"`
	StealthDisadvantage bool          `json:"stealth_disadvantage,omitempty"`

	// Common fields
	Cost             Cost                  `json:"cost,omitempty"`
	Weight           float64               `json:"weight,omitempty"`
	Desc             []string              `json:"desc,omitempty"`
	Quantity         int                   `json:"quantity,omitempty"` // for gear packs
	Contents         []APIReference        `json:"contents,omitempty"` // for gear packs
	GearCategory     *APIReference         `json:"gear_category,omitempty"`
	VehicleCategory  string                `json:"vehicle_category,omitempty"`
	URL              string                `json:"url"`
}

// WeaponDamage represents damage dealt by a weapon.
type WeaponDamage struct {
	DamageDice string       `json:"damage_dice"`
	DamageType APIReference `json:"damage_type"`
}

// WeaponRange represents a weapon's range.
type WeaponRange struct {
	Normal int `json:"normal"`
	Long   int `json:"long,omitempty"` // for ranged weapons
}

// ArmorClass represents armor class value and Dex bonus rules.
type ArmorClass struct {
	Base     int  `json:"base"`
	DexBonus bool `json:"dex_bonus"`
	MaxBonus int  `json:"max_bonus,omitempty"` // max Dex bonus allowed
}

// EquipmentCategory represents a category of equipment.
type EquipmentCategory struct {
	Index    string         `json:"index"`
	Name     string         `json:"name"`
	Equipment []APIReference `json:"equipment"`
	URL      string         `json:"url"`
}

// WeaponProperty represents a weapon property like Finesse, Heavy, etc.
type WeaponProperty struct {
	Index string   `json:"index"`
	Name  string   `json:"name"`
	Desc  []string `json:"desc"`
	URL   string   `json:"url"`
}

// WeaponMasteryProperty represents 2024 weapon mastery properties.
type WeaponMasteryProperty struct {
	Index string   `json:"index"`
	Name  string   `json:"name"`
	Desc  []string `json:"desc"`
	URL   string   `json:"url"`
}

// MagicItem represents a magical item.
type MagicItem struct {
	Index             string         `json:"index"`
	Name              string         `json:"name"`
	EquipmentCategory APIReference   `json:"equipment_category,omitempty"`
	Rarity            *ItemRarity    `json:"rarity,omitempty"`
	Desc              []string       `json:"desc"`
	Image             string         `json:"image,omitempty"`
	URL               string         `json:"url"`
}

// ItemRarity represents the rarity tier of a magic item.
type ItemRarity struct {
	Name string `json:"name"`
}

// ItemCategory represents a category of items (2024 SRD).
type ItemCategory struct {
	Index    string         `json:"index"`
	Name     string         `json:"name"`
	Item     []APIReference `json:"item,omitempty"`
	URL      string         `json:"url"`
}

// Item represents a generic item (2024 SRD).
type Item struct {
	Index           string         `json:"index"`
	Name            string         `json:"name"`
	Desc            string         `json:"desc,omitempty"`
	Category        APIReference   `json:"category,omitempty"`
	Source          APIReference   `json:"source,omitempty"`
	Rarity          string         `json:"rarity,omitempty"`
	RequiresAttunement bool        `json:"requires_attunement,omitempty"`
	URL             string         `json:"url"`
}
