package main

import (
	"fmt"
	"math"
)

func armorReduction(armor float64) float64 {
	return (0.06 * armor) / (1 + 0.06*math.Abs(armor))
}

func dealPureDamage(raw float64) float64 {
	return raw
}

func dealPhysicalDamage(raw, armor float64) float64 {
	reduction := armorReduction(armor)
	return raw * (1 - reduction)
}

func magicResistTotal(base float64, extras ...float64) float64 {
	damageMultiplier := 1 - base

	for _, resistance := range extras {
		damageMultiplier *= 1 - resistance
	}
	return 1 - damageMultiplier
}

func dealMagicalDamage(raw, magicResist float64) float64 {
	return raw * (1 - magicResist)
}

func makeNuke(raw float64, dmgType string) func(armor, magicResist float64) float64 {
	return func(armor, magicResist float64) float64 {
		switch dmgType {
		case "physical":
			return dealPhysicalDamage(raw, armor)
		case "magical":
			return dealMagicalDamage(raw, magicResist)
		case "pure":
			return dealPureDamage(raw)
		default:
			return 0
		}
	}
}

func safeCast(targetHP float64, dmgType string, armor, raw, magicResist float64) (float64, bool) {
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

func withBattleLog(name string, cast func() float64) float64 {
	damage := cast()

	defer fmt.Printf("\nЗавершение каста: %s", name)
	fmt.Printf("\nНачало каста: %s\n", name)

	defer func() { fmt.Printf("%s, %.2f", name, damage) }()

	return damage
}

func Dota(armor, magicResist float64) {
	fingerOfDeath := makeNuke(500, "magical")
	meatHook := makeNuke(90, "pure")

	withBattleLog("Meat Hook", func() float64 {
		withBattleLog("Finger Of Death", func() float64 {
			return fingerOfDeath(armor, magicResist)
		})
		return meatHook(armor, magicResist)
	})
}

func bladeFuryTotal(seconds int, magicResist float64) float64 {
	if seconds <= 0 {
		return 0
	}
	bladeFury := makeNuke(85, "magical")
	return bladeFury(0, magicResist) + bladeFuryTotal(seconds-1, magicResist)
}
func bladeFuryTotal2(seconds int, magicResist float64) float64 {
	return dealMagicalDamage(85, magicResist) * float64(seconds)
}
func main() {
	Dota(0.0, 0.25)
	k10 := dealMagicalDamage(85, 0.25)
	fmt.Printf("k10: %.2f\n", k10)

	k11 := dealMagicalDamage(85, 0.25) * 5
	fmt.Printf("k11: %.2f\n", k11)

	k12 := dealMagicalDamage(85, 0.85) * 5
	fmt.Printf("k12: %.2f\n", k12)
}
