package dnd5e

// Class represents a character class like Fighter, Wizard, etc.
type Class struct {
	Index                 string                   `json:"index"`
	Name                  string                   `json:"name"`
	HitDie                int                      `json:"hit_die"`
	ProficiencyChoices    []Choice                 `json:"proficiency_choices"`
	Proficiencies         []APIReference           `json:"proficiencies"`
	SavingThrows          []APIReference           `json:"saving_throws"`
	StartingEquipment     []StartingEquipment      `json:"starting_equipment"`
	StartingEquipmentOptions []Choice              `json:"starting_equipment_options"`
	ClassLevels           string                   `json:"class_levels"`
	MultiClassing         *MultiClassing           `json:"multi_classing,omitempty"`
	Subclasses            []APIReference           `json:"subclasses"`
	Spells                string                   `json:"spells,omitempty"`
	URL                   string                   `json:"url"`
}

// StartingEquipment represents equipment a character starts with.
type StartingEquipment struct {
	Equipment APIReference `json:"equipment"`
	Quantity  int          `json:"quantity"`
}

// MultiClassing represents multiclassing prerequisites and proficiencies.
type MultiClassing struct {
	Prerequisites []MultiClassPrereq `json:"prerequisites,omitempty"`
	Proficiencies []APIReference     `json:"proficiencies,omitempty"`
	ProficiencyChoices []Choice       `json:"proficiency_choices,omitempty"`
}

// MultiClassPrereq represents an ability score prerequisite for multiclassing.
type MultiClassPrereq struct {
	AbilityScore APIReference `json:"ability_score"`
	MinimumScore int          `json:"minimum_score"`
}

// Level represents a class level with features.
type Level struct {
	Index           string         `json:"index"`
	Level           int            `json:"level"`
	Name            string         `json:"name"`
	URL             string         `json:"url"`
	FeatureChoices  []APIReference `json:"feature_choices,omitempty"`
	Features        []APIReference `json:"features,omitempty"`
	Class           APIReference   `json:"class,omitempty"`
	Subclass        APIReference   `json:"subclass,omitempty"`
	ProfBonus       int            `json:"prof_bonus,omitempty"`
	AbilityScoreBonuses int         `json:"ability_score_bonuses,omitempty"`
}

// Subclass represents a character subclass (e.g., Berserker, Evoker).
type Subclass struct {
	Index            string         `json:"index"`
	Name             string         `json:"name"`
	Desc             []string       `json:"desc,omitempty"`
	Class            APIReference   `json:"class"`
	SubclassFlavor   string         `json:"subclass_flavor,omitempty"`
	SubclassLevels   string         `json:"subclass_levels,omitempty"`
	Spells           []SubclassSpell `json:"spells,omitempty"`
	URL              string         `json:"url"`
}

// SubclassSpell represents a spell granted by a subclass.
type SubclassSpell struct {
	Prerequisites []SubclassPrereq `json:"prerequisites,omitempty"`
	Spell         APIReference     `json:"spell"`
}

// SubclassPrereq represents a prerequisite for a subclass spell.
type SubclassPrereq struct {
	Index string `json:"index"`
	Type  string `json:"type"`
	Name  string `json:"name"`
	URL   string `json:"url"`
}

// Feature represents a class or racial feature.
type Feature struct {
	Index           string           `json:"index"`
	Name            string           `json:"name"`
	Level           int              `json:"level"`
	Desc            []string         `json:"desc"`
	Class           APIReference     `json:"class,omitempty"`
	Subclass        APIReference     `json:"subclass,omitempty"`
	Parent          APIReference     `json:"parent,omitempty"`
	Prerequisites   []APIReference   `json:"prerequisites,omitempty"`
	FeatureSpecific *FeatureSpecific `json:"feature_specific,omitempty"`
	URL             string           `json:"url"`
}

// FeatureSpecific contains additional feature-specific data.
type FeatureSpecific struct {
	SubfeatureOptions *Choice      `json:"subfeature_options,omitempty"`
	ExpertiseOptions  *Choice      `json:"expertise_options,omitempty"`
	Invocations       []APIReference `json:"invocations,omitempty"`
}

// Race represents a character race (2014 SRD).
type Race struct {
	Index           string                `json:"index"`
	Name            string                `json:"name"`
	Speed           int                   `json:"speed"`
	AbilityBonuses  []AbilityBonus        `json:"ability_bonuses"`
	Alignment       string                `json:"alignment,omitempty"`
	Age             string                `json:"age,omitempty"`
	Size            string                `json:"size"`
	SizeDescription string                `json:"size_description"`
	Languages       []APIReference        `json:"languages"`
	LanguageDesc    string                `json:"language_desc,omitempty"`
	Traits          []APIReference        `json:"traits"`
	Subraces        []APIReference        `json:"subraces"`
	StartingProficiencies []APIReference  `json:"starting_proficiencies,omitempty"`
	StartingProficiencyOptions []Choice   `json:"starting_proficiency_options,omitempty"`
	URL             string                `json:"url"`
}

// Species represents a character species (2024 SRD naming).
type Species struct {
	Index           string                `json:"index"`
	Name            string                `json:"name"`
	Speed           int                   `json:"speed"`
	AbilityBonuses  []AbilityBonus        `json:"ability_bonuses"`
	Alignment       string                `json:"alignment,omitempty"`
	Age             string                `json:"age,omitempty"`
	Size            string                `json:"size"`
	SizeDescription string                `json:"size_description,omitempty"`
	Languages       []APIReference        `json:"languages"`
	LanguageDesc    string                `json:"language_desc,omitempty"`
	Traits          []APIReference        `json:"traits"`
	Subspecies      []APIReference        `json:"subspecies,omitempty"`
	StartingProficiencies []APIReference  `json:"starting_proficiencies,omitempty"`
	StartingProficiencyOptions []Choice   `json:"starting_proficiency_options,omitempty"`
	URL             string                `json:"url"`
}

// AbilityBonus represents an ability score bonus from race/species.
type AbilityBonus struct {
	AbilityScore APIReference `json:"ability_score"`
	Bonus        int          `json:"bonus"`
}

// Subrace represents a racial subrace (e.g., Hill Dwarf).
type Subrace struct {
	Index            string         `json:"index"`
	Name             string         `json:"name"`
	Race             APIReference   `json:"race"`
	Desc             string         `json:"desc,omitempty"`
	AbilityBonuses   []AbilityBonus `json:"ability_bonuses"`
	Traits           []APIReference `json:"traits"`
	StartingProficiencies []APIReference `json:"starting_proficiencies,omitempty"`
	StartingProficiencyOptions []Choice `json:"starting_proficiency_options,omitempty"`
	Languages        []APIReference `json:"languages,omitempty"`
	LanguageOptions  *Choice        `json:"language_options,omitempty"`
	URL              string         `json:"url"`
}

// Trait represents a racial or species trait.
type Trait struct {
	Index              string         `json:"index"`
	Name               string         `json:"name"`
	Races              []APIReference `json:"races,omitempty"`
	Race               APIReference   `json:"race,omitempty"`
	Subraces           []APIReference `json:"subraces,omitempty"`
	Subspecies         any            `json:"subspecies,omitempty"` // 2024: can be []APIReference or object
	Species            any            `json:"species,omitempty"`    // 2024: can be []APIReference or object
	Desc               []string       `json:"desc,omitempty"`
	Description        string         `json:"description,omitempty"` // 2024 format
	Proficiencies      []APIReference `json:"proficiencies,omitempty"`
	ProficiencyChoices any            `json:"proficiency_choices,omitempty"` // Can be *Choice or []Choice
	LanguageOptions    *Choice        `json:"language_options,omitempty"`
	Parent             APIReference   `json:"parent,omitempty"`
	URL                string         `json:"url"`
}

// Background represents a character background.
type Background struct {
	Index           string         `json:"index"`
	Name            string         `json:"name"`
	Desc            string         `json:"desc,omitempty"`
	SkillProficiencies []APIReference `json:"skill_proficiencies,omitempty"`
	Languages       []APIReference `json:"languages,omitempty"`
	StartingEquipment []StartingEquipment `json:"starting_equipment,omitempty"`
	StartingEquipmentOptions []Choice `json:"starting_equipment_options,omitempty"`
	Feature         *BackgroundFeature `json:"feature,omitempty"`
	URL             string         `json:"url"`
}

// BackgroundFeature represents a background's feature.
type BackgroundFeature struct {
	Name string   `json:"name"`
	Desc []string `json:"desc"`
}

// Feat represents a character feat.
type Feat struct {
	Index               string       `json:"index"`
	Name                string       `json:"name"`
	Desc                []string     `json:"desc,omitempty"`
	Description         string       `json:"description,omitempty"`          // 2024 format
	Type                string       `json:"type,omitempty"`                 // 2024: origin, general
	Prerequisites       any          `json:"prerequisites,omitempty"`        // Can be []FeatPrereq or object
	Prerequisite        any          `json:"prerequisite,omitempty"`         // 2024: can be object
	PrerequisiteOptions *Choice      `json:"prerequisite_options,omitempty"` // 2024
	Effects             []FeatEffect `json:"effects,omitempty"`
	Repeatable          string       `json:"repeatable,omitempty"` // 2024
	URL                 string       `json:"url"`
}

// FeatPrereq represents a feat prerequisite (2014 format array).
type FeatPrereq struct {
	AbilityScore APIReference `json:"ability_score,omitempty"`
	MinimumScore int          `json:"minimum_score,omitempty"`
	Score        int          `json:"score,omitempty"`
}

// FeatEffect represents an effect granted by a feat.
type FeatEffect struct {
	EffectType   string        `json:"effect_type"`
	Proficiency  APIReference  `json:"proficiency,omitempty"`
	AbilityBonus *AbilityBonus `json:"ability_bonus,omitempty"`
}
