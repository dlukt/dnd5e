package dnd5e

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"sync"

	"github.com/dlukt/dnd5e/internal/embeddata"
)

// SRD contains all loaded SRD data for a specific version.
type SRD struct {
	Version Version

	// Core data
	AbilityScores []AbilityScore
	Skills        []Skill
	Conditions    []Condition
	DamageTypes   []DamageType
	Languages     []Language
	Alignments    []Alignment
	MagicSchools  []MagicSchool

	// Character data
	Classes      []Class
	Subclasses   []Subclass
	Levels       []Level
	Features     []Feature
	Backgrounds  []Background
	Feats        []Feat
	Proficiencies []Proficiency

	// Race/Species data (2014 uses Races/Subraces, 2024 uses Species/Subspecies)
	Races      []Race
	Subraces   []Subrace
	Traits     []Trait
	Species    []Species // 2024 only

	// Equipment
	Equipment           []Equipment
	EquipmentCategories []EquipmentCategory
	WeaponProperties    []WeaponProperty
	WeaponMasteryProperties []WeaponMasteryProperty // 2024 only
	MagicItems          []MagicItem

	// Magic
	Spells []Spell

	// Monsters
	Monsters []Monster

	// Rules
	Rules        []Rule
	RuleSections []RuleSection

	// Indices for fast lookups
	abilityScoreIndex map[string]*AbilityScore
	skillIndex        map[string]*Skill
	conditionIndex    map[string]*Condition
	spellIndex        map[string]*Spell
	monsterIndex      map[string]*Monster
	classIndex        map[string]*Class
	raceIndex         map[string]*Race
	speciesIndex      map[string]*Species
	itemIndex         map[string]*Equipment
	magicItemIndex    map[string]*MagicItem
	featureIndex      map[string]*Feature
	proficiencyIndex  map[string]*Proficiency
}

// Cache holds loaded SRD data.
var (
	cache   map[Version]*SRD
	cacheMu sync.RWMutex
)

// Load loads the SRD data for the specified version.
// Data is cached after first load.
func Load(version Version) (*SRD, error) {
	cacheMu.RLock()
	if cache != nil {
		if srd, ok := cache[version]; ok {
			cacheMu.RUnlock()
			return srd, nil
		}
	}
	cacheMu.RUnlock()

	cacheMu.Lock()
	defer cacheMu.Unlock()

	// Double-check after acquiring write lock
	if cache == nil {
		cache = make(map[Version]*SRD)
	}
	if srd, ok := cache[version]; ok {
		return srd, nil
	}

	srd, err := loadVersion(version)
	if err != nil {
		return nil, err
	}
	cache[version] = srd
	return srd, nil
}

// LoadAll loads both 2014 and 2024 SRD data.
func LoadAll() (map[Version]*SRD, error) {
	srds := make(map[Version]*SRD)
	var err error
	srds[Version2014], err = Load(Version2014)
	if err != nil {
		return nil, fmt.Errorf("loading 2014 SRD: %w", err)
	}
	srds[Version2024], err = Load(Version2024)
	if err != nil {
		return nil, fmt.Errorf("loading 2024 SRD: %w", err)
	}
	return srds, nil
}

func loadVersion(v Version) (*SRD, error) {
	srd := &SRD{Version: v}

	var fsys fs.FS
	if v == Version2014 {
		fsys = embeddata.Data2014
	} else {
		fsys = embeddata.Data2024
	}

	// Load core data (present in both versions)
	if err := loadJSON(fsys, v, "Ability-Scores", &srd.AbilityScores); err != nil {
		return nil, err
	}
	if err := loadJSON(fsys, v, "Skills", &srd.Skills); err != nil {
		return nil, err
	}
	if err := loadJSON(fsys, v, "Conditions", &srd.Conditions); err != nil {
		return nil, err
	}
	if err := loadJSON(fsys, v, "Damage-Types", &srd.DamageTypes); err != nil {
		return nil, err
	}
	if err := loadJSON(fsys, v, "Languages", &srd.Languages); err != nil {
		return nil, err
	}
	if err := loadJSON(fsys, v, "Alignments", &srd.Alignments); err != nil {
		return nil, err
	}
	if err := loadJSON(fsys, v, "Magic-Schools", &srd.MagicSchools); err != nil {
		return nil, err
	}

	// Load character data
	if err := loadJSONOptional(fsys, v, "Classes", &srd.Classes); err != nil {
		return nil, err
	}
	if err := loadJSONOptional(fsys, v, "Subclasses", &srd.Subclasses); err != nil {
		return nil, err
	}
	if err := loadJSONOptional(fsys, v, "Backgrounds", &srd.Backgrounds); err != nil {
		return nil, err
	}
	if err := loadJSONOptional(fsys, v, "Feats", &srd.Feats); err != nil {
		return nil, err
	}
	if err := loadJSONOptional(fsys, v, "Proficiencies", &srd.Proficiencies); err != nil {
		return nil, err
	}

	// Load race/species data
	if v == Version2014 {
		if err := loadJSON(fsys, v, "Races", &srd.Races); err != nil {
			return nil, err
		}
		if err := loadJSON(fsys, v, "Subraces", &srd.Subraces); err != nil {
			return nil, err
		}
		if err := loadJSON(fsys, v, "Levels", &srd.Levels); err != nil {
			return nil, err
		}
		if err := loadJSON(fsys, v, "Features", &srd.Features); err != nil {
			return nil, err
		}
	} else {
		if err := loadJSON(fsys, v, "Species", &srd.Species); err != nil {
			return nil, err
		}
		// 2024 has Subspecies file - use Subrace type since structure is same
	}
	if err := loadJSON(fsys, v, "Traits", &srd.Traits); err != nil {
		return nil, err
	}

	// Load equipment
	if err := loadJSON(fsys, v, "Equipment", &srd.Equipment); err != nil {
		return nil, err
	}
	if err := loadJSON(fsys, v, "Equipment-Categories", &srd.EquipmentCategories); err != nil {
		return nil, err
	}
	if err := loadJSON(fsys, v, "Weapon-Properties", &srd.WeaponProperties); err != nil {
		return nil, err
	}
	if v == Version2024 {
		if err := loadJSON(fsys, v, "Weapon-Mastery-Properties", &srd.WeaponMasteryProperties); err != nil {
			return nil, err
		}
	}

	// Load magic
	if err := loadJSONOptional(fsys, v, "Spells", &srd.Spells); err != nil {
		return nil, err
	}
	if err := loadJSONOptional(fsys, v, "Magic-Items", &srd.MagicItems); err != nil {
		return nil, err
	}

	// Load monsters (2014 only in current data)
	if v == Version2014 {
		if err := loadJSON(fsys, v, "Monsters", &srd.Monsters); err != nil {
			return nil, err
		}
	}

	// Load rules (2014 only in current data)
	if v == Version2014 {
		if err := loadJSON(fsys, v, "Rules", &srd.Rules); err != nil {
			return nil, err
		}
		if err := loadJSON(fsys, v, "Rule-Sections", &srd.RuleSections); err != nil {
			return nil, err
		}
	}

	// Build indices
	srd.buildIndices()

	return srd, nil
}

func loadJSON[T any](fsys fs.FS, v Version, name string, dest *[]T) error {
	filename := fmt.Sprintf("%s/5e-SRD-%s.json", v, name)
	data, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return fmt.Errorf("reading %s: %w", filename, err)
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("parsing %s: %w", filename, err)
	}
	return nil
}

// loadJSONOptional loads JSON data but returns nil error if file doesn't exist.
func loadJSONOptional[T any](fsys fs.FS, v Version, name string, dest *[]T) error {
	filename := fmt.Sprintf("%s/5e-SRD-%s.json", v, name)
	data, err := fs.ReadFile(fsys, filename)
	if err != nil {
		// File doesn't exist, skip silently
		return nil
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("parsing %s: %w", filename, err)
	}
	return nil
}

func (s *SRD) buildIndices() {
	s.abilityScoreIndex = make(map[string]*AbilityScore)
	for i := range s.AbilityScores {
		s.abilityScoreIndex[s.AbilityScores[i].Index] = &s.AbilityScores[i]
	}

	s.skillIndex = make(map[string]*Skill)
	for i := range s.Skills {
		s.skillIndex[s.Skills[i].Index] = &s.Skills[i]
	}

	s.conditionIndex = make(map[string]*Condition)
	for i := range s.Conditions {
		s.conditionIndex[s.Conditions[i].Index] = &s.Conditions[i]
	}

	s.spellIndex = make(map[string]*Spell)
	for i := range s.Spells {
		s.spellIndex[s.Spells[i].Index] = &s.Spells[i]
	}

	s.monsterIndex = make(map[string]*Monster)
	for i := range s.Monsters {
		s.monsterIndex[s.Monsters[i].Index] = &s.Monsters[i]
	}

	s.classIndex = make(map[string]*Class)
	for i := range s.Classes {
		s.classIndex[s.Classes[i].Index] = &s.Classes[i]
	}

	s.raceIndex = make(map[string]*Race)
	for i := range s.Races {
		s.raceIndex[s.Races[i].Index] = &s.Races[i]
	}

	s.speciesIndex = make(map[string]*Species)
	for i := range s.Species {
		s.speciesIndex[s.Species[i].Index] = &s.Species[i]
	}

	s.itemIndex = make(map[string]*Equipment)
	for i := range s.Equipment {
		s.itemIndex[s.Equipment[i].Index] = &s.Equipment[i]
	}

	s.magicItemIndex = make(map[string]*MagicItem)
	for i := range s.MagicItems {
		s.magicItemIndex[s.MagicItems[i].Index] = &s.MagicItems[i]
	}

	s.featureIndex = make(map[string]*Feature)
	for i := range s.Features {
		s.featureIndex[s.Features[i].Index] = &s.Features[i]
	}

	s.proficiencyIndex = make(map[string]*Proficiency)
	for i := range s.Proficiencies {
		s.proficiencyIndex[s.Proficiencies[i].Index] = &s.Proficiencies[i]
	}
}

// Lookup methods for fast access by index

func (s *SRD) GetAbilityScore(index string) *AbilityScore {
	return s.abilityScoreIndex[index]
}

func (s *SRD) GetSkill(index string) *Skill {
	return s.skillIndex[index]
}

func (s *SRD) GetCondition(index string) *Condition {
	return s.conditionIndex[index]
}

func (s *SRD) GetSpell(index string) *Spell {
	return s.spellIndex[index]
}

func (s *SRD) GetMonster(index string) *Monster {
	return s.monsterIndex[index]
}

func (s *SRD) GetClass(index string) *Class {
	return s.classIndex[index]
}

func (s *SRD) GetRace(index string) *Race {
	return s.raceIndex[index]
}

func (s *SRD) GetSpecies(index string) *Species {
	return s.speciesIndex[index]
}

func (s *SRD) GetEquipment(index string) *Equipment {
	return s.itemIndex[index]
}

func (s *SRD) GetMagicItem(index string) *MagicItem {
	return s.magicItemIndex[index]
}

func (s *SRD) GetFeature(index string) *Feature {
	return s.featureIndex[index]
}

func (s *SRD) GetProficiency(index string) *Proficiency {
	return s.proficiencyIndex[index]
}

// FindSpellByName searches for a spell by name (case-insensitive).
func (s *SRD) FindSpellByName(name string) *Spell {
	for i := range s.Spells {
		if equalFold(s.Spells[i].Name, name) {
			return &s.Spells[i]
		}
	}
	return nil
}

// FindMonsterByName searches for a monster by name (case-insensitive).
func (s *SRD) FindMonsterByName(name string) *Monster {
	for i := range s.Monsters {
		if equalFold(s.Monsters[i].Name, name) {
			return &s.Monsters[i]
		}
	}
	return nil
}

// FindClassByName searches for a class by name (case-insensitive).
func (s *SRD) FindClassByName(name string) *Class {
	for i := range s.Classes {
		if equalFold(s.Classes[i].Name, name) {
			return &s.Classes[i]
		}
	}
	return nil
}

// FindRaceByName searches for a race by name (case-insensitive).
func (s *SRD) FindRaceByName(name string) *Race {
	for i := range s.Races {
		if equalFold(s.Races[i].Name, name) {
			return &s.Races[i]
		}
	}
	return nil
}

// FindEquipmentByName searches for equipment by name (case-insensitive).
func (s *SRD) FindEquipmentByName(name string) *Equipment {
	for i := range s.Equipment {
		if equalFold(s.Equipment[i].Name, name) {
			return &s.Equipment[i]
		}
	}
	return nil
}

// Simple case-insensitive comparison
func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 32
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}
