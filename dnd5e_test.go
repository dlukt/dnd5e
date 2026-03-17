package dnd5e

import (
	"testing"
)

func TestLoad2014(t *testing.T) {
	srd, err := Load(Version2014)
	if err != nil {
		t.Fatalf("Failed to load 2014 SRD: %v", err)
	}

	// Test ability scores
	if len(srd.AbilityScores) != 6 {
		t.Errorf("Expected 6 ability scores, got %d", len(srd.AbilityScores))
	}

	// Test skills
	if len(srd.Skills) != 18 {
		t.Errorf("Expected 18 skills, got %d", len(srd.Skills))
	}

	// Test classes
	if len(srd.Classes) != 12 {
		t.Errorf("Expected 12 classes, got %d", len(srd.Classes))
	}

	// Test spells
	if len(srd.Spells) == 0 {
		t.Error("Expected spells to be loaded")
	}
	t.Logf("Loaded %d spells", len(srd.Spells))

	// Test monsters
	if len(srd.Monsters) == 0 {
		t.Error("Expected monsters to be loaded")
	}
	t.Logf("Loaded %d monsters", len(srd.Monsters))
}

func TestLoad2024(t *testing.T) {
	srd, err := Load(Version2024)
	if err != nil {
		t.Fatalf("Failed to load 2024 SRD: %v", err)
	}

	// Test ability scores
	if len(srd.AbilityScores) != 6 {
		t.Errorf("Expected 6 ability scores, got %d", len(srd.AbilityScores))
	}

	// Test species (2024 naming)
	if len(srd.Species) == 0 {
		t.Error("Expected species to be loaded")
	}
	t.Logf("Loaded %d species", len(srd.Species))

	// Test weapon mastery properties (2024 feature)
	if len(srd.WeaponMasteryProperties) == 0 {
		t.Error("Expected weapon mastery properties to be loaded")
	}
	t.Logf("Loaded %d weapon mastery properties", len(srd.WeaponMasteryProperties))

	// Note: 2024 SRD currently doesn't include classes, spells, or monsters
	// These are expected to be empty
	t.Logf("2024 has %d backgrounds, %d feats, %d equipment",
		len(srd.Backgrounds), len(srd.Feats), len(srd.Equipment))
}

func TestLookup(t *testing.T) {
	srd, err := Load(Version2014)
	if err != nil {
		t.Fatalf("Failed to load SRD: %v", err)
	}

	// Test spell lookup
	fireball := srd.GetSpell("fireball")
	if fireball == nil {
		t.Error("Failed to find fireball spell")
	} else {
		if fireball.Level != 3 {
			t.Errorf("Fireball should be level 3, got %d", fireball.Level)
		}
		t.Logf("Found spell: %s (level %d)", fireball.Name, fireball.Level)
	}

	// Test monster lookup
	aboleth := srd.GetMonster("aboleth")
	if aboleth == nil {
		t.Error("Failed to find aboleth monster")
	} else {
		if aboleth.ChallengeRating != 10 {
			t.Errorf("Aboleth should be CR 10, got %.1f", aboleth.ChallengeRating)
		}
		t.Logf("Found monster: %s (CR %.0f)", aboleth.Name, aboleth.ChallengeRating)
	}

	// Test class lookup
	barbarian := srd.GetClass("barbarian")
	if barbarian == nil {
		t.Error("Failed to find barbarian class")
	} else {
		if barbarian.HitDie != 12 {
			t.Errorf("Barbarian should have d12 hit die, got d%d", barbarian.HitDie)
		}
		t.Logf("Found class: %s (hit die d%d)", barbarian.Name, barbarian.HitDie)
	}
}

func TestFindByName(t *testing.T) {
	srd, err := Load(Version2014)
	if err != nil {
		t.Fatalf("Failed to load SRD: %v", err)
	}

	// Test case-insensitive search
	spell := srd.FindSpellByName("FIREBALL")
	if spell == nil {
		t.Error("Failed to find FIREBALL (case insensitive)")
	}

	monster := srd.FindMonsterByName("ABOLETH")
	if monster == nil {
		t.Error("Failed to find ABOLETH (case insensitive)")
	}
}

func TestModifier(t *testing.T) {
	tests := []struct {
		score    int
		expected int
	}{
		{1, -5},
		{3, -4},
		{8, -1},
		{10, 0},
		{11, 0},
		{12, 1},
		{14, 2},
		{18, 4},
		{20, 5},
		{30, 10},
	}

	for _, tt := range tests {
		mod := Modifier(tt.score)
		if mod != tt.expected {
			t.Errorf("Modifier(%d) = %d, expected %d", tt.score, mod, tt.expected)
		}
	}
}

func TestDiceParsing(t *testing.T) {
	tests := []struct {
		notation string
		count    int
		sides    int
		bonus    int
		wantErr  bool
	}{
		{"d20", 1, 20, 0, false},
		{"1d20", 1, 20, 0, false},
		{"2d6", 2, 6, 0, false},
		{"2d6+5", 2, 6, 5, false},
		{"3d8-2", 3, 8, -2, false},
		{"10d10+10", 10, 10, 10, false},
		{"invalid", 0, 0, 0, true},
	}

	for _, tt := range tests {
		d, err := ParseDice(tt.notation)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseDice(%q) expected error, got none", tt.notation)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseDice(%q) unexpected error: %v", tt.notation, err)
			continue
		}
		if d.Count != tt.count || d.Sides != tt.sides || d.Bonus != tt.bonus {
			t.Errorf("ParseDice(%q) = %dd%d%+d, expected %dd%d%+d",
				tt.notation, d.Count, d.Sides, d.Bonus, tt.count, tt.sides, tt.bonus)
		}
	}
}

func TestDiceMinMax(t *testing.T) {
	d := Dice{Count: 2, Sides: 6, Bonus: 3}
	if d.Min() != 5 { // 2*1 + 3
		t.Errorf("Dice.Min() = %d, expected 5", d.Min())
	}
	if d.Max() != 15 { // 2*6 + 3
		t.Errorf("Dice.Max() = %d, expected 15", d.Max())
	}
}

// TestRoller is a deterministic roller for testing
type TestRoller struct {
	results []int
	index   int
}

func (r *TestRoller) D(n int) int {
	if r.index >= len(r.results) {
		return 1
	}
	result := r.results[r.index]
	r.index++
	return result
}

func (r *TestRoller) D6() int  { return r.D(6) }
func (r *TestRoller) D20() int { return r.D(20) }
func (r *TestRoller) Roll(d Dice) int {
	total := d.Bonus
	for i := 0; i < d.Count; i++ {
		total += r.D(d.Sides)
	}
	return total
}
func (r *TestRoller) RollString(s string) (int, error) {
	d, err := ParseDice(s)
	if err != nil {
		return 0, err
	}
	return r.Roll(d), nil
}

func TestAttackRoll(t *testing.T) {
	roller := &TestRoller{results: []int{15}}

	result := AttackRoll(roller, 5, 18)

	if result.Roll != 15 {
		t.Errorf("Expected roll 15, got %d", result.Roll)
	}
	if result.Total != 20 {
		t.Errorf("Expected total 20 (15+5), got %d", result.Total)
	}
	if !result.IsHit {
		t.Error("Expected hit against AC 18")
	}
	if result.IsCrit {
		t.Error("Should not be a crit on 15")
	}
}

func TestCriticalHit(t *testing.T) {
	roller := &TestRoller{results: []int{20}}

	result := AttackRoll(roller, 5, 30) // Even against impossible AC

	if !result.IsCrit {
		t.Error("Natural 20 should be a crit")
	}
	if !result.IsHit {
		t.Error("Natural 20 should always hit")
	}
	if !result.IsCritHit {
		t.Error("Should be a critical hit")
	}
}

func TestFumble(t *testing.T) {
	roller := &TestRoller{results: []int{1}}

	result := AttackRoll(roller, 20, 5) // Even with huge modifier against low AC

	if !result.IsFumble {
		t.Error("Natural 1 should be a fumble")
	}
	if result.IsHit {
		t.Error("Natural 1 should always miss")
	}
}

func TestSavingThrow(t *testing.T) {
	roller := &TestRoller{results: []int{15}}

	result := SavingThrow(roller, 3, 2, true, 16)

	if result.Roll != 15 {
		t.Errorf("Expected roll 15, got %d", result.Roll)
	}
	if result.Modifier != 5 { // 3 + 2 (proficient)
		t.Errorf("Expected modifier 5, got %d", result.Modifier)
	}
	if result.Total != 20 {
		t.Errorf("Expected total 20, got %d", result.Total)
	}
	if !result.Success {
		t.Error("Should succeed against DC 16")
	}
}

func TestSkillCheck(t *testing.T) {
	roller := &TestRoller{results: []int{10}}

	result := SkillCheck(roller, 2, 3, true, 12)

	if result.Modifier != 5 { // 2 + 3
		t.Errorf("Expected modifier 5, got %d", result.Modifier)
	}
	if result.Total != 15 {
		t.Errorf("Expected total 15, got %d", result.Total)
	}
	if !result.Success {
		t.Error("Should succeed against DC 12")
	}
}

func TestCalculateAC(t *testing.T) {
	tests := []struct {
		name     string
		opts     ACOptions
		expected int
	}{
		{
			name:     "Unarmored with +3 Dex",
			opts:     ACOptions{DexMod: 3},
			expected: 13,
		},
		{
			name:     "Chain mail +0 Dex",
			opts:     ACOptions{DexMod: 0, BaseAC: 16, MaxDexBonus: 0},
			expected: 16,
		},
		{
			name:     "Leather armor +4 Dex (capped)",
			opts:     ACOptions{DexMod: 4, BaseAC: 11, MaxDexBonus: 4},
			expected: 15,
		},
		{
			name:     "Medium armor +4 Dex (capped at 2)",
			opts:     ACOptions{DexMod: 4, BaseAC: 14, MaxDexBonus: 2},
			expected: 16,
		},
		{
			name:     "With shield",
			opts:     ACOptions{DexMod: 3, HasShield: true},
			expected: 15,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ac := CalculateAC(tt.opts)
			if ac != tt.expected {
				t.Errorf("CalculateAC() = %d, expected %d", ac, tt.expected)
			}
		})
	}
}

func TestProficiencyBonus(t *testing.T) {
	tests := []struct {
		level    int
		expected int
	}{
		{1, 2},
		{4, 2},
		{5, 3},
		{8, 3},
		{9, 4},
		{12, 4},
		{13, 5},
		{16, 5},
		{17, 6},
		{20, 6},
	}

	for _, tt := range tests {
		pb := ProficiencyBonusByLevel(tt.level)
		if pb != tt.expected {
			t.Errorf("ProficiencyBonusByLevel(%d) = %d, expected %d", tt.level, pb, tt.expected)
		}
	}
}

func TestXPForCR(t *testing.T) {
	tests := []struct {
		cr       float64
		expected int
	}{
		{0, 10},
		{0.25, 50},
		{1, 200},
		{5, 1800},
		{10, 5900},
		{20, 25000},
	}

	for _, tt := range tests {
		xp := XPForCR(tt.cr)
		if xp != tt.expected {
			t.Errorf("XPForCR(%.1f) = %d, expected %d", tt.cr, xp, tt.expected)
		}
	}
}

func TestEncounterThresholds(t *testing.T) {
	easy, medium, hard, deadly := EncounterXPThresholds(5)
	if easy != 250 || medium != 500 || hard != 750 || deadly != 1100 {
		t.Errorf("Level 5 thresholds: easy=%d, medium=%d, hard=%d, deadly=%d", easy, medium, hard, deadly)
	}
}

func TestAbilityString(t *testing.T) {
	if AbilitySTR.String() != "STR" {
		t.Errorf("STR.String() = %s, expected STR", AbilitySTR.String())
	}
	if AbilityDEX.FullName() != "Dexterity" {
		t.Errorf("DEX.FullName() = %s, expected Dexterity", AbilityDEX.FullName())
	}
}

func TestParseAbility(t *testing.T) {
	tests := []struct {
		input    string
		expected Ability
	}{
		{"str", AbilitySTR},
		{"STR", AbilitySTR},
		{"strength", AbilitySTR},
		{"dex", AbilityDEX},
		{"con", AbilityCON},
		{"int", AbilityINT},
		{"wis", AbilityWIS},
		{"cha", AbilityCHA},
		{"invalid", AbilityNone},
	}

	for _, tt := range tests {
		a := ParseAbility(tt.input)
		if a != tt.expected {
			t.Errorf("ParseAbility(%q) = %v, expected %v", tt.input, a, tt.expected)
		}
	}
}
