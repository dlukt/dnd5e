package dnd5e

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// Dice represents parsed dice notation (e.g., "2d6+5").
type Dice struct {
	Count int
	Sides int
	Bonus int
}

// ParseDice parses dice notation like "2d6", "1d20+5", "8d6".
func ParseDice(s string) (Dice, error) {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)

	// Pattern: [count]d<sides>[+/-bonus]
	re := regexp.MustCompile(`^(\d+)?d(\d+)([+-]\d+)?$`)
	matches := re.FindStringSubmatch(s)
	if matches == nil {
		return Dice{}, fmt.Errorf("invalid dice notation: %s", s)
	}

	d := Dice{Count: 1, Bonus: 0} // defaults

	if matches[1] != "" {
		count, err := strconv.Atoi(matches[1])
		if err != nil {
			return Dice{}, fmt.Errorf("invalid count: %s", matches[1])
		}
		d.Count = count
	}

	sides, err := strconv.Atoi(matches[2])
	if err != nil {
		return Dice{}, fmt.Errorf("invalid sides: %s", matches[2])
	}
	d.Sides = sides

	if matches[3] != "" {
		bonus, err := strconv.Atoi(matches[3])
		if err != nil {
			return Dice{}, fmt.Errorf("invalid bonus: %s", matches[3])
		}
		d.Bonus = bonus
	}

	return d, nil
}

// String returns the dice notation string.
func (d Dice) String() string {
	if d.Count == 0 {
		return "0"
	}
	s := fmt.Sprintf("%dd%d", d.Count, d.Sides)
	if d.Bonus > 0 {
		s += fmt.Sprintf("+%d", d.Bonus)
	} else if d.Bonus < 0 {
		s += fmt.Sprintf("%d", d.Bonus)
	}
	return s
}

// Min returns the minimum possible roll.
func (d Dice) Min() int {
	return d.Count + d.Bonus
}

// Max returns the maximum possible roll.
func (d Dice) Max() int {
	return d.Count*d.Sides + d.Bonus
}

// Average returns the average (expected) roll.
func (d Dice) Average() float64 {
	return float64(d.Count*(d.Sides+1))/2 + float64(d.Bonus)
}

// Roller is an interface for rolling dice.
type Roller interface {
	D(n int) int          // Roll a dN
	D6() int              // Roll a d6
	D20() int             // Roll a d20
	Roll(d Dice) int      // Roll dice notation
	RollString(s string) (int, error) // Parse and roll
}

// CryptoRoller uses crypto/rand for true randomness.
type CryptoRoller struct{}

// D rolls a single dN die.
func (r CryptoRoller) D(n int) int {
	if n <= 0 {
		return 0
	}
	result, _ := rand.Int(rand.Reader, big.NewInt(int64(n)))
	return int(result.Int64()) + 1
}

// D6 rolls a d6.
func (r CryptoRoller) D6() int { return r.D(6) }

// D20 rolls a d20.
func (r CryptoRoller) D20() int { return r.D(20) }

// Roll rolls the given dice.
func (r CryptoRoller) Roll(d Dice) int {
	total := d.Bonus
	for i := 0; i < d.Count; i++ {
		total += r.D(d.Sides)
	}
	return total
}

// RollString parses and rolls dice notation.
func (r CryptoRoller) RollString(s string) (int, error) {
	d, err := ParseDice(s)
	if err != nil {
		return 0, err
	}
	return r.Roll(d), nil
}

// DefaultRoller is the default roller using crypto/rand.
var DefaultRoller Roller = CryptoRoller{}

// Package-level convenience functions

// Roll rolls dice using the default roller.
func Roll(d Dice) int {
	return DefaultRoller.Roll(d)
}

// RollString rolls dice notation using the default roller.
func RollString(s string) (int, error) {
	return DefaultRoller.RollString(s)
}

// D20 rolls a d20 using the default roller.
func D20() int {
	return DefaultRoller.D20()
}

// D rolls a dN using the default roller.
func D(n int) int {
	return DefaultRoller.D(n)
}

// AdvantageRoll rolls 2d20 and returns the higher result.
func AdvantageRoll(r Roller) int {
	if r == nil {
		r = DefaultRoller
	}
	a, b := r.D20(), r.D20()
	if a > b {
		return a
	}
	return b
}

// DisadvantageRoll rolls 2d20 and returns the lower result.
func DisadvantageRoll(r Roller) int {
	if r == nil {
		r = DefaultRoller
	}
	a, b := r.D20(), r.D20()
	if a < b {
		return a
	}
	return b
}
