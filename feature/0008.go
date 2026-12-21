package main

func CastFuryAoE(caster Hero, enemies []Hero) {
	for index, enemy := range enemies {
		damage := caster.Ability.Compute(enemy.Armor, enemy.MagicResistance)
		enemies[index].TakeDamage(damage)
	}
}

func aliveHeroes(team []Hero) []Hero {
	var alive = []Hero{}

	for _, enemy := range team {
		if enemy.HP > 0 {
			alive = append(alive, enemy)
		}
	}

	return alive
}

func lowestHPTarget(enemies []Hero) *Hero {
	var lowHP *Hero

	for index := range enemies {
		if lowHP == nil {
			lowHP = &enemies[index]
		}
		if enemies[index].HP < lowHP.HP {
			lowHP = &enemies[index]
		}
	}
	return lowHP
}
