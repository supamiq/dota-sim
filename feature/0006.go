package main

import "fmt"

type Hero struct {
	Name                string
	PrimaryAttribute    string
	HP                  HP
	Armor               Armor
	MagicResistance     MagicResistance
	Ability             Ability
	BaseMagicResistance MagicResistance
}

func ss() {
	pudge := Hero{
		Name:             "Pudge",
		PrimaryAttribute: "Strength",
		HP:               475,
		Armor:            0,
		MagicResistance:  0.25,
		Ability:          meatHook,
	}

	lion := Hero{
		Name:             "Lion",
		PrimaryAttribute: "Intelligence",
		HP:               400,
		Armor:            1.5,
		MagicResistance:  0.25,
		Ability:          fingerOfDeath,
	}

	juggernaut := Hero{
		Name:                "Juggernaut",
		PrimaryAttribute:    "Agility",
		HP:                  420,
		Armor:               2.3,
		MagicResistance:     0.25,
		BaseMagicResistance: 0.25,
		Ability:             bladeFury,
	}

	axe := Hero{
		Name:             "Axe",
		PrimaryAttribute: "Strength",
		HP:               520,
		Armor:            0,
		MagicResistance:  0.25,
		Ability:          cullingBlade,
	}

	crystalMaiden := Hero{
		Name:             "Crystal Maiden",
		PrimaryAttribute: "Intelligence",
		HP:               380,
		Armor:            0,
		MagicResistance:  0.25,
		Ability:          frostbite,
	}

	riki := Hero{
		Name:             "Riki",
		PrimaryAttribute: "Agility",
		HP:               149,
		Armor:            0,
		MagicResistance:  0.25,
	}

	var team = []Hero{
		pudge,
		lion,
		crystalMaiden,
		axe,
	}
	CastFuryAoE(juggernaut, team)
	fmt.Println(team)

	_ = pudge
	_ = lion
	_ = juggernaut
	_ = axe
	_ = crystalMaiden

	fmt.Println(pudge.IsAlive())

	k5 := lion.Cast(pudge)
	fmt.Printf("k5: %.2f\n", k5)

	k7 := crystalMaiden.Cast(lion)
	fmt.Printf("k7: %.2f\n", k7)

	k9 := pudge.Cast(lion)
	fmt.Printf("k9: %.2f\n", k9)

	k14 := axe.Cast(riki)
	fmt.Printf("k14: %.2f\n", k14)

	fmt.Println(lion.Ability.Describe())

	juggernaut.SetTemporaryMagicResist(0.8)
	fmt.Println(lion.CastAt(&juggernaut))
	juggernaut.ResetMagicResist()
	fmt.Println(juggernaut.MagicResistance)
}

func (a Ability) Describe() string {
	return a.Name
}

func (h Hero) IsAlive() bool {
	return h.HP > 0
}

func (cast Hero) Cast(target Hero) Damage {
	if target.HP <= 0 {
		return 0
	}
	if target.HP < cast.Ability.ExecuteThreshold {
		return Damage(target.HP)
	}
	return cast.Ability.Compute(target.Armor, target.MagicResistance)
}
