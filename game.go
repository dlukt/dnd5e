package dnd5e

import "fmt"

// CharacterStats represents a character's ability scores and derived stats.
type CharacterStats struct {
	STR int
	DEX int
	CON int
	INT int
	WIS int
	CHA int
}

// Modifier returns the modifier for an ability score.
func (c CharacterStats) Modifier(ability Ability) int {
	var score int
	switch ability {
	case AbilitySTR:
		score = c.STR
	case AbilityDEX:
		score = c.DEX
	case AbilityCON:
		score = c.CON
	case AbilityINT:
		score = c.INT
	case AbilityWIS:
		score = c.WIS
	case AbilityCHA:
		score = c.CHA
	default:
		return 0
	}
	return Modifier(score)
}

// ProficiencyBonusByLevel returns the proficiency bonus for a character level.
func ProficiencyBonusByLevel(level int) int {
	switch {
	case level >= 17:
		return 6
	case level >= 13:
		return 5
	case level >= 9:
		return 4
	case level >= 5:
		return 3
	default:
		return 2
	}
}

// ProficiencyBonusByCR returns the proficiency bonus for a challenge rating.
func ProficiencyBonusByCR(cr float64) int {
	switch {
	case cr >= 17:
		return 6
	case cr >= 13:
		return 5
	case cr >= 9:
		return 4
	case cr >= 5:
		return 3
	case cr >= 2:
		return 2
	default:
		return 2
	}
}

// AttackResult represents the result of an attack roll.
type AttackResult struct {
	Roll       int       // The d20 roll (before modifiers)
	Total      int       // Total attack roll including modifiers
	Modifier   int       // Attack modifier (ability + proficiency)
	IsCrit     bool      // Natural 20
	IsFumble   bool      // Natural 1
	IsHit      bool      // Hit the target AC
	IsCritHit  bool      // Critical hit (nat 20 and hit)
	TargetAC   int       // The AC being targeted
	Damage     *DamageRoll // If hit, the damage dealt
}

// DamageRoll represents a damage roll.
type DamageRoll struct {
	Total   int
	Dice    string // e.g., "2d6+3"
	Rolled  []int  // Individual die results
	Bonus   int
}

// AttackRoll performs an attack roll against a target AC.
func AttackRoll(r Roller, attackMod, targetAC int) AttackResult {
	if r == nil {
		r = DefaultRoller
	}

	roll := r.D20()
	result := AttackResult{
		Roll:     roll,
		Modifier: attackMod,
		TargetAC: targetAC,
		IsCrit:   roll == 20,
		IsFumble: roll == 1,
	}

	result.Total = roll + attackMod

	// Natural 20 always hits, natural 1 always misses
	if result.IsCrit {
		result.IsHit = true
		result.IsCritHit = true
	} else if result.IsFumble {
		result.IsHit = false
	} else {
		result.IsHit = result.Total >= targetAC
	}

	return result
}

// AttackWithAdvantage performs an attack roll with advantage.
func AttackWithAdvantage(r Roller, attackMod, targetAC int) AttackResult {
	if r == nil {
		r = DefaultRoller
	}
	roll := AdvantageRoll(r)
	return processAttackRoll(roll, attackMod, targetAC)
}

// AttackWithDisadvantage performs an attack roll with disadvantage.
func AttackWithDisadvantage(r Roller, attackMod, targetAC int) AttackResult {
	if r == nil {
		r = DefaultRoller
	}
	roll := DisadvantageRoll(r)
	return processAttackRoll(roll, attackMod, targetAC)
}

func processAttackRoll(roll, attackMod, targetAC int) AttackResult {
	result := AttackResult{
		Roll:     roll,
		Modifier: attackMod,
		TargetAC: targetAC,
		IsCrit:   roll == 20,
		IsFumble: roll == 1,
	}
	result.Total = roll + attackMod
	if result.IsCrit {
		result.IsHit = true
		result.IsCritHit = true
	} else if result.IsFumble {
		result.IsHit = false
	} else {
		result.IsHit = result.Total >= targetAC
	}
	return result
}

// SavingThrowResult represents the result of a saving throw.
type SavingThrowResult struct {
	Roll     int
	Total    int
	Modifier int
	DC       int
	Success  bool
}

// SavingThrow performs a saving throw.
func SavingThrow(r Roller, abilityMod, profBonus int, isProficient bool, dc int) SavingThrowResult {
	if r == nil {
		r = DefaultRoller
	}

	mod := abilityMod
	if isProficient {
		mod += profBonus
	}

	roll := r.D20()
	total := roll + mod

	return SavingThrowResult{
		Roll:     roll,
		Total:    total,
		Modifier: mod,
		DC:       dc,
		Success:  total >= dc,
	}
}

// SkillCheckResult represents the result of a skill check.
type SkillCheckResult struct {
	Roll     int
	Total    int
	Modifier int
	DC       int
	Success  bool
}

// SkillCheck performs a skill check.
func SkillCheck(r Roller, abilityMod, profBonus int, isProficient bool, dc int) SkillCheckResult {
	if r == nil {
		r = DefaultRoller
	}

	mod := abilityMod
	if isProficient {
		mod += profBonus
	}

	roll := r.D20()
	total := roll + mod

	return SkillCheckResult{
		Roll:     roll,
		Total:    total,
		Modifier: mod,
		DC:       dc,
		Success:  total >= dc,
	}
}

// PassiveScore calculates a passive score (like passive Perception).
func PassiveScore(abilityMod, profBonus, isProficient int) int {
	return 10 + abilityMod + profBonus*isProficient
}

// ACOptions represents options for calculating armor class.
type ACOptions struct {
	DexMod        int
	MaxDexBonus   int  // -1 means unlimited
	BaseAC        int  // Base AC from armor (e.g., 14 for chain shirt)
	HasShield     bool
	ShieldBonus   int  // Usually +2
	Unarmored     bool
	UnarmoredBase int  // For monks/barbarians (10 + Dex + Wis/Con)
}

// CalculateAC calculates armor class based on options.
func CalculateAC(opts ACOptions) int {
	ac := 10 // Base unarmored AC

	if opts.Unarmored && opts.UnarmoredBase > 0 {
		ac = opts.UnarmoredBase
	} else if opts.BaseAC > 0 {
		ac = opts.BaseAC
		// Apply Dex bonus (limited by armor)
		dexBonus := opts.DexMod
		if dexBonus < 0 {
			// Always apply negative Dex
			ac += dexBonus
		} else if opts.MaxDexBonus >= 0 && dexBonus > opts.MaxDexBonus {
			ac += opts.MaxDexBonus
		} else {
			ac += dexBonus
		}
	} else {
		// Unarmored without special rules
		ac += opts.DexMod
	}

	// Add shield
	if opts.HasShield {
		if opts.ShieldBonus == 0 {
			ac += 2 // Default shield bonus
		} else {
			ac += opts.ShieldBonus
		}
	}

	return ac
}

// XPForCR returns the XP value for a challenge rating.
func XPForCR(cr float64) int {
	// Standard XP by CR table
	xpTable := map[float64]int{
		0:    10,
		0.125: 25,
		0.25:  50,
		0.5:   100,
		1:     200,
		2:     450,
		3:     700,
		4:     1100,
		5:     1800,
		6:     2300,
		7:     2900,
		8:     3900,
		9:     5000,
		10:    5900,
		11:    7200,
		12:    8400,
		13:    10000,
		14:    11500,
		15:    13000,
		16:    15000,
		17:    18000,
		18:    20000,
		19:    22000,
		20:    25000,
		21:    33000,
		22:    41000,
		23:    50000,
		24:    62000,
		25:    75000,
		26:    90000,
		27:    105000,
		28:    120000,
		29:    135000,
		30:    155000,
	}
	if xp, ok := xpTable[cr]; ok {
		return xp
	}
	return 0
}

// EncounterDifficulty represents the difficulty level of an encounter.
type EncounterDifficulty string

const (
	DifficultyTrivial  EncounterDifficulty = "trivial"
	DifficultyEasy     EncounterDifficulty = "easy"
	DifficultyMedium   EncounterDifficulty = "medium"
	DifficultyHard     EncounterDifficulty = "hard"
	DifficultyDeadly   EncounterDifficulty = "deadly"
)

// EncounterXPThresholds returns the XP thresholds for a character level.
// Returns: easy, medium, hard, deadly
func EncounterXPThresholds(level int) (easy, medium, hard, deadly int) {
	thresholds := [][]int{
		{25, 50, 75, 100},      // Level 1
		{50, 100, 150, 200},    // Level 2
		{75, 150, 225, 400},    // Level 3
		{125, 250, 375, 500},   // Level 4
		{250, 500, 750, 1100},  // Level 5
		{300, 600, 900, 1400},  // Level 6
		{350, 750, 1100, 1700}, // Level 7
		{450, 900, 1400, 2100}, // Level 8
		{550, 1100, 1600, 2400},// Level 9
		{600, 1200, 1900, 2800},// Level 10
		{800, 1600, 2400, 3600},// Level 11
		{1000, 2000, 3000, 4500},// Level 12
		{1100, 2200, 3400, 5100},// Level 13
		{1250, 2500, 3800, 5700},// Level 14
		{1400, 2800, 4300, 6400},// Level 15
		{1600, 3200, 4800, 7200},// Level 16
		{2000, 3900, 5900, 8800},// Level 17
		{2100, 4200, 6300, 9500},// Level 18
		{2400, 4900, 7300, 10900},// Level 19
		{2800, 5700, 8500, 12700},// Level 20
	}

	if level < 1 || level > 20 {
		return 0, 0, 0, 0
	}

	t := thresholds[level-1]
	return t[0], t[1], t[2], t[3]
}

// RollDamage rolls damage dice and returns the result.
func RollDamage(r Roller, diceNotation string) (*DamageRoll, error) {
	d, err := ParseDice(diceNotation)
	if err != nil {
		return nil, err
	}

	if r == nil {
		r = DefaultRoller
	}

	rolled := make([]int, d.Count)
	total := d.Bonus
	for i := 0; i < d.Count; i++ {
		rolled[i] = r.D(d.Sides)
		total += rolled[i]
	}

	return &DamageRoll{
		Total:  total,
		Dice:   diceNotation,
		Rolled: rolled,
		Bonus:  d.Bonus,
	}, nil
}

// RollCriticalDamage rolls damage with doubled dice for a critical hit.
func RollCriticalDamage(r Roller, diceNotation string) (*DamageRoll, error) {
	d, err := ParseDice(diceNotation)
	if err != nil {
		return nil, err
	}

	if r == nil {
		r = DefaultRoller
	}

	// Double the dice count for crit
	doubledCount := d.Count * 2
	rolled := make([]int, doubledCount)
	total := d.Bonus
	for i := 0; i < doubledCount; i++ {
		rolled[i] = r.D(d.Sides)
		total += rolled[i]
	}

	critDice := fmt.Sprintf("%dd%d", doubledCount, d.Sides)
	if d.Bonus != 0 {
		critDice += fmt.Sprintf("%+d", d.Bonus)
	}

	return &DamageRoll{
		Total:  total,
		Dice:   critDice,
		Rolled: rolled,
		Bonus:  d.Bonus,
	}, nil
}
