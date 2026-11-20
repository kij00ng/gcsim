package kachina

import (
	"math"

	"github.com/genshinsim/gcsim/internal/template/crystallize"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	// ESTIMATE: no frame/point data yet for how fast a mounted Turbo Twirly drains Nightsoul points
	// while Kachina is on it. 0.1 point every 6f (1 point/s) until it is measured.
	mountedDrainInterval = 6
	mountedDrainAmount   = 0.1
	// ESTIMATE: C1 shard-absorb radius when mounting/dismounting is not measured.
	c1AbsorbRadius = 5
)

// Turbo Twirly counts as a Geo construct while it exists.
type twirlyConstruct struct {
	src  int
	char *char
	pos  info.Point
	dir  info.Point
}

func (c *char) newTwirlyConstruct(src int) *twirlyConstruct {
	player := c.Core.Combat.Player()
	return &twirlyConstruct{src: src, char: c, pos: player.Pos(), dir: player.Direction()}
}

func (t *twirlyConstruct) OnDestruct() {}
func (t *twirlyConstruct) Key() int    { return t.src }
func (t *twirlyConstruct) Type() construct.GeoConstructType {
	return construct.GeoConstructKachinaTwirly
}

// Twirly ends when its Nightsoul points run out; endTwirly destroys the construct then.
func (t *twirlyConstruct) Expiry() int           { return t.src + 60*60 }
func (t *twirlyConstruct) IsLimited() bool       { return false }
func (t *twirlyConstruct) Count() int            { return 1 }
func (t *twirlyConstruct) Direction() info.Point { return t.dir }
func (t *twirlyConstruct) Pos() info.Point       { return t.pos }

// While mounted, Twirly also drains Nightsoul points over time, not only on hits.
func (c *char) mountedDrainTask(src int) {
	c.QueueCharTask(func() {
		if c.twirlySrc != src || !c.StatusIsActive(twirlyKey) {
			return
		}
		if c.mounted {
			c.consumeTwirlyPoints(mountedDrainAmount)
		}
		c.mountedDrainTask(src)
	}, mountedDrainInterval)
}

// C1 (first part): mounting or dismounting Turbo Twirly absorbs nearby Crystallize shards.
func (c *char) absorbShards() {
	if c.Base.Cons < 1 {
		return
	}
	player := c.Core.Combat.Player()
	area := combat.NewCircleHitOnTarget(player, nil, c1AbsorbRadius)
	for _, g := range c.Core.Combat.Gadgets() {
		cs, ok := g.(*crystallize.Shard)
		if !ok || !cs.IsWithinArea(area) {
			continue
		}
		// pulled in at ~0.4m per frame (same approximation as Navia), never before the shard can be picked up
		travel := int(math.Ceil(cs.Pos().Distance(player.Pos()) / 0.4))
		if wait := cs.EarliestPickup - c.Core.F; wait > travel {
			travel = wait
		}
		c.Core.Tasks.Add(func() { cs.AddShieldKillShard() }, travel)
	}
}
