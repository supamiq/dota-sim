package main

import (
	"fmt"
	"math"
)

type Damage float64
type Armor float64
type MagicResistance float64
type HP float64
type DamageType int

const (
	Physical DamageType = iota
	Magical
	Pure
)

func armorReduction(armor Armor) float64 {
	return (0.06 * float64(armor)) / (1 + 0.06*math.Abs(float64(armor)))
}

func dealPureDamage(raw Damage) Damage {
	return raw
}

func dealPhysicalDamage(raw Damage, armor Armor) Damage {
	reduction := armorReduction(armor)
	return Damage(float64(raw) * (1 - reduction))
}

func magicResistTotal(base MagicResistance, extras ...MagicResistance) MagicResistance {
	damageMultiplier := 1 - float64(base)

	for _, resistance := range extras {
		damageMultiplier *= 1 - float64(resistance)
	}
	return MagicResistance(1 - damageMultiplier)
}

func dealMagicalDamage(raw Damage, magicResist MagicResistance) Damage {
	return Damage(float64(raw) * (1 - float64(magicResist)))
}

func makeNuke(raw Damage, dmgType DamageType) func(Armor, MagicResistance) Damage {
	return func(armor Armor, magicResist MagicResistance) Damage {
		switch dmgType {
		case Physical:
			return dealPhysicalDamage(raw, armor)
		case Magical:
			return dealMagicalDamage(raw, magicResist)
		case Pure:
			return dealPureDamage(raw)
		default:
			return 0
		}
	}
}

func safeCast(targetHP HP, dmgType DamageType, armor Armor, raw Damage, magicResist MagicResistance) (Damage, bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("safeCast: перехвачена паника: %v\n", r)
		}
	}()

	if targetHP <= 0 {
		panic("каст по мёртвой цели")
	}

	nuke := makeNuke(raw, dmgType)
	return nuke(armor, magicResist), true
}

func withBattleLog(name string, cast func() Damage) Damage {
	damage := cast()

	defer fmt.Printf("\nЗавершение каста: %s", name)
	fmt.Printf("\nНачало каста: %s\n", name)

	defer func() {
		fmt.Printf("%s, %.2f", name, damage)
	}()

	return damage
}

func Dota(armor Armor, magicResist MagicResistance) {
	fingerOfDeath := makeNuke(500, Magical)
	meatHook := makeNuke(90, Pure)

	withBattleLog("Meat Hook", func() Damage {
		withBattleLog("Finger Of Death", func() Damage {
			return fingerOfDeath(armor, magicResist)
		})
		return meatHook(armor, magicResist)
	})
}

func bladeFuryTotal(seconds int, magicResist MagicResistance) Damage {
	if seconds <= 0 {
		return 0
	}

	bladeFury := makeNuke(85, Magical)
	return bladeFury(0, magicResist) + bladeFuryTotal(seconds-1, magicResist)
}

func bladeFuryTotal2(seconds int, magicResist MagicResistance) Damage {
	return dealMagicalDamage(85, magicResist) * Damage(seconds)
}

func main() {
	Dota(0, 0.25)

	k10 := dealMagicalDamage(85, 0.25)
	fmt.Printf("k10: %.2f\n", k10)

	k11 := dealMagicalDamage(85, 0.25) * 5
	fmt.Printf("k11: %.2f\n", k11)

	k12 := dealMagicalDamage(85, 0.85) * 5
	fmt.Printf("k12: %.2f\n", k12)
}
