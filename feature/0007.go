package main

func (h *Hero) TakeDamage(d Damage) {
	h.HP -= HP(d)
}

func (h *Hero) Execute() {
	h.HP = HP(0)
}

func (h *Hero) SetTemporaryMagicResist(extra MagicResistance) {
	h.MagicResistance = magicResistTotal(h.BaseMagicResistance, extra)
}

func (h *Hero) ResetMagicResist() {
	h.MagicResistance = h.BaseMagicResistance
}

func (h *Hero) CastAt(target *Hero) Damage {
	if target.HP <= 0 {
		return 0
	}
	if target.HP < h.Ability.ExecuteThreshold {
		damage := Damage(target.HP)
		target.Execute()
		return damage
	}
	damage := h.Ability.Compute(target.Armor, target.MagicResistance)
	target.TakeDamage(damage)
	return damage
}
