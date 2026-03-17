# dnd5e - D&D 5th Edition SRD Data for Go

A reusable Go package providing D&D 5e SRD data and game mechanics helpers. Data is embedded from the [5e-bits/5e-database](https://github.com/5e-bits/5e-database) project (MIT License).

## Features

- **Both SRD versions**: 2014 and 2024 editions embedded
- **Zero dependencies**: All JSON data embedded in binary
- **Type-safe**: Full Go structs for all data types
- **Fast lookups**: Indexed access by index/name
- **Game logic**: Dice rolling, attack rolls, saving throws, AC calculation, and more

## Installation

```bash
go get github.com/dlukt/dnd5e
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/dlukt/dnd5e"
)

func main() {
    // Load the 2014 SRD
    srd, err := dnd5e.Load(dnd5e.Version2014)
    if err != nil {
        panic(err)
    }

    // Look up a spell
    fireball := srd.GetSpell("fireball")
    fmt.Printf("%s: Level %d spell\n", fireball.Name, fireball.Level)

    // Find a monster
    dragon := srd.FindMonsterByName("Adult Red Dragon")
    fmt.Printf("%s: CR %.0f, %d HP\n", dragon.Name, dragon.ChallengeRating, dragon.HitPoints)

    // Roll dice
    roll, _ := dnd5e.RollString("2d6+5")
    fmt.Printf("Damage roll: %d\n", roll)

    // Attack roll with modifier +7 against AC 15
    result := dnd5e.AttackRoll(nil, 7, 15)
    fmt.Printf("Attack: %d vs AC %d - Hit: %v\n", result.Total, result.TargetAC, result.IsHit)
}
```

## Data Types

### Core Data
- `AbilityScore` - STR, DEX, CON, INT, WIS, CHA
- `Skill` - Athletics, Stealth, Perception, etc.
- `Condition` - Blinded, Paralyzed, etc.
- `DamageType` - Fire, Cold, Slashing, etc.
- `Language` - Common, Elvish, etc.
- `Alignment` - Lawful Good, Chaotic Evil, etc.

### Character Data
- `Class` - Fighter, Wizard, etc.
- `Subclass` - Berserker, Evoker, etc.
- `Race` / `Species` - Dwarf, Elf, etc. (2014/2024 naming)
- `Background` - Acolyte, Criminal, etc.
- `Feat` - Alert, Savage Attacker, etc.
- `Feature` - Class features by level

### Equipment
- `Equipment` - Weapons, armor, gear
- `MagicItem` - Magical items
- `WeaponProperty` - Finesse, Heavy, etc.
- `WeaponMasteryProperty` - 2024 mastery properties

### Combat
- `Monster` - Full stat blocks with actions
- `Spell` - All SRD spells with damage, DC, etc.

## Game Logic Helpers

### Dice Rolling
```go
// Parse and roll dice notation
d, _ := dnd5e.ParseDice("2d6+5")
roll := dnd5e.Roll(d)

// Or directly
roll, _ := dnd5e.RollString("8d6")  // Fireball!

// Advantage/Disadvantage
advRoll := dnd5e.AdvantageRoll(nil)
disRoll := dnd5e.DisadvantageRoll(nil)
```

### Ability Modifiers
```go
mod := dnd5e.Modifier(18)  // Returns +4
mod := dnd5e.Modifier(8)   // Returns -1
```

### Combat
```go
// Attack roll
result := dnd5e.AttackRoll(roller, attackMod, targetAC)
if result.IsCritHit {
    // Critical hit!
}

// Saving throw
save := dnd5e.SavingThrow(roller, abilityMod, profBonus, isProficient, dc)

// Skill check
check := dnd5e.SkillCheck(roller, abilityMod, profBonus, isProficient, dc)
```

### Armor Class
```go
ac := dnd5e.CalculateAC(dnd5e.ACOptions{
    DexMod:      3,
    BaseAC:      14,    // Chain shirt
    MaxDexBonus: 2,     // Medium armor
    HasShield:   true,
})
```

### Encounter Balance
```go
easy, medium, hard, deadly := dnd5e.EncounterXPThresholds(5)
xp := dnd5e.XPForCR(10)  // 5900 XP for CR 10
```

## SRD Version Differences

| Feature | 2014 | 2024 |
|---------|------|------|
| Classes | 12 | - |
| Spells | 319 | - |
| Monsters | 334 | - |
| Races | 9 | - |
| Species | - | 9 |
| Weapon Mastery | - | 8 |
| Full Rules | Yes | - |

The 2024 SRD is newer and has different terminology (Species instead of Race) and some new mechanics (Weapon Mastery).

## License

- Code: MIT
- Data: [MIT License (5e-bits)](https://github.com/5e-bits/5e-database/blob/master/LICENSE.md)
- D&D 5e SRD: Open Game License (OGL) - contains only OGL-licensed content
