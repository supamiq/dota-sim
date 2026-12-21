package main

import "fmt"

func applyDamage(hp *float64, dmg float64) {
	*hp = *hp - dmg
	if *hp < 0 {
		*hp = 0
	}
}

func executeIfBelow(hp *float64, threshold float64) bool {
	if threshold > *hp {
		*hp = 0
		return true
	} else {
		return false
	}
}

func recordDamage(meter map[string]float64, hero string, dmg float64) {
	meter[hero] = meter[hero] + dmg
}

func main() {
	pudgeHP := 475.0
	lionHP := 400.0
	fingerDmg := 450.0
	hookDmg := 90.0
	furyDmg := 318.75

	meter := make(map[string]float64)

	applyDamage(&pudgeHP, fingerDmg)
	applyDamage(&lionHP, hookDmg)
	applyDamage(&lionHP, furyDmg)
	recordDamage(meter, "Lion", fingerDmg)
	recordDamage(meter, "Pudge", hookDmg)
	recordDamage(meter, "Juggernaut", furyDmg)

	fmt.Printf("Lion HP: %.2f, Pudge HP: %.2f\n", lionHP, pudgeHP)
	fmt.Printf("Lion damage: %.2f\n", meter["Lion"])
	fmt.Printf("Pudge damage: %.2f\n", meter["Pudge"])
	fmt.Printf("Juggernaut damage: %.2f\n", meter["Juggernaut"])
}
