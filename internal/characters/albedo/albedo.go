package albedo

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	lastConstruct int
	bloomSnapshot info.Snapshot
	// tracking skill information
	skillActive     bool
	skillArea       info.AttackPattern
	skillAttackInfo info.AttackInfo
	skillSnapshot   info.Snapshot
	// c2 tracking
	c2stacks int

	// Hexerei: Secret Rite
	lastSkillF int
	silvers    []int // Silver Isotoma expiry frames (max 2)
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 40
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5
	c.lastSkillF = -9999

	// Witch's Homework: Beyond the Lesson (Hexerei). On by default, hexerei=0 turns it off.
	hex, ok := p.Params["hexerei"]
	if !ok {
		hex = 1
	}
	c.IsHexerei = hex != 0

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.skillHook()
	c.a1()
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "elevator":
		return c.skillActive, nil
	case "c2stacks":
		return c.c2stacks, nil
	case "silver":
		return c.silverCount(), nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 9
	}
	return c.Character.AnimationStartDelay(k)
}
