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

type Ability struct {
	Name             string
	DamageType       DamageType
	RawDamage        Damage
	ExecuteThreshold HP
	Compute          func(Armor, MagicResistance) Damage
}

func executeIfBelow(hp *HP, threshold HP) bool {
	if *hp < threshold {
		*hp = 0
		return true
	}
	return false
}

func magicResistTotal(base MagicResistance, extras ...MagicResistance) MagicResistance {
	damageMultiplier := 1 - float64(base)

	for _, resistance := range extras {
		damageMultiplier *= 1 - float64(resistance)
	}
	return MagicResistance(1 - damageMultiplier)
}

func armorReduction(armor Armor) float64 {
	return (0.06 * float64(armor)) / (1 + 0.06*math.Abs(float64(armor)))
}

func dealPhysicalDamage(raw Damage, armor Armor) Damage {
	reduction := armorReduction(armor)
	return Damage(float64(raw) * (1 - reduction))
}

func dealMagicalDamage(raw Damage, magicResist MagicResistance) Damage {
	return Damage(float64(raw) * (1 - float64(magicResist)))
}

func dealPureDamage(raw Damage) Damage {
	return raw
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

var meatHook = Ability{
	Name:             "Meat Hook",
	DamageType:       Pure,
	RawDamage:        90,
	ExecuteThreshold: 0,
	Compute: func(a Armor, mr MagicResistance) Damage {
		return dealPureDamage(90)
	},
}

var fingerOfDeath = Ability{
	Name:             "Finger Of Death",
	DamageType:       Magical,
	RawDamage:        600,
	ExecuteThreshold: 0,
	Compute: func(a Armor, mr MagicResistance) Damage {
		return dealMagicalDamage(600, mr)
	},
}

var bladeFury = Ability{
	Name:             "Blade Fury",
	DamageType:       Magical,
	RawDamage:        425,
	ExecuteThreshold: 0,
	Compute: func(a Armor, mr MagicResistance) Damage {
		return dealMagicalDamage(425, mr)
	},
}

var cullingBlade = Ability{
	Name:             "Culling Blade",
	DamageType:       Pure,
	RawDamage:        150,
	ExecuteThreshold: 150,
	Compute: func(a Armor, mr MagicResistance) Damage {
		return dealPureDamage(150)
	},
}

var frostbite = Ability{
	Name:             "Frostbite",
	DamageType:       Magical,
	RawDamage:        150,
	ExecuteThreshold: 0,
	Compute: func(a Armor, mr MagicResistance) Damage {
		return dealMagicalDamage(150, mr)
	},
}

func main() {
	ss()
	k1 := dealPhysicalDamage(100, 0)
	fmt.Printf("k1: %.2f\n", k1)

	k2 := dealPhysicalDamage(100, 1.5)
	fmt.Printf("k2: %.2f\n", k2)

	k3 := dealPhysicalDamage(100, 2.3)
	fmt.Printf("k3: %.2f\n", k3)

	k4 := magicResistTotal(0.25, 0.80)
	fmt.Printf("k4: %.2f\n", k4)

	k5 := dealMagicalDamage(600, 0.25)
	fmt.Printf("k5: %.2f\n", k5)

	k6 := dealMagicalDamage(600, 0.85)
	fmt.Printf("k6: %.2f\n", k6)

	k7 := dealMagicalDamage(150, 0.25)
	fmt.Printf("k7: %.2f\n", k7)

	k8 := dealMagicalDamage(150, 0.85)
	fmt.Printf("k8: %.2f\n", k8)

	k9 := dealPureDamage(90)
	fmt.Printf("k9: %.2f\n", k9)

	k10 := dealMagicalDamage(85, 0.25)
	fmt.Printf("k10: %.2f\n", k10)

	k11 := dealMagicalDamage(425, 0.25)
	fmt.Printf("k11: %.2f\n", k11)

	k12 := dealMagicalDamage(425, 0.85)
	fmt.Printf("k12: %.2f\n", k12)

	K13 := HP(475)
	if !executeIfBelow(&K13, 150) {
		K13 -= 150
	}
	fmt.Println("k13:", K13)

	K14 := HP(149)
	if !executeIfBelow(&K14, 150) {
		K14 -= 150
	}
	fmt.Println("k14:", K14)

	K15 := HP(150)
	if !executeIfBelow(&K15, 150) {
		K15 -= 150
	}
	fmt.Println("k15:", K15)

	K16 := HP(160)
	if !executeIfBelow(&K16, 150) {
		K16 -= 150
	}
	fmt.Println("k16:", K16)

	fmt.Println(meatHook.Name, meatHook.Compute(0, 0))
	fmt.Println(fingerOfDeath.Name, fingerOfDeath.Compute(0, 0.25))
	fmt.Println(bladeFury.Name, bladeFury.Compute(0, 0.25))
	fmt.Println(cullingBlade.Name, cullingBlade.Compute(0, 0))
	fmt.Println(frostbite.Name, frostbite.Compute(0, 0.25))
}
