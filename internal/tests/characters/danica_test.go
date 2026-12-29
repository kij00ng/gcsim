package characters

import (
	"errors"
	"slices"
	"strings"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/danica"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The gaps in these tests are measured on recordings of the released character, hit to hit.

type danicaRun struct {
	*testing.T
	c    *core.Core
	hits []int // frames of Danica's Normal Attack, Scouring Anchor and Will to Purge hits
}

func newDanicaRun(t *testing.T) *danicaRun {
	t.Helper()
	c, trg := makeCore(1)
	c.Flags.EnableHitlag, c.Combat.EnableHitlag = true, true
	c.Flags.DefHalt, c.Combat.DefHalt = true, true
	for _, k := range []keys.Char{keys.Danica, keys.Diona} {
		if _, err := c.AddChar(testhelper.DefaultProfile(k, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	r := &danicaRun{T: t, c: c}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ai := args[1].(*info.AttackEvent).Info
		if ai.ActorIndex != 0 {
			return
		}
		for _, s := range []string{"Normal", "Scouring Anchor", "Will to Purge"} {
			if strings.Contains(ai.Abil, s) {
				r.hits = append(r.hits, c.F)
			}
		}
	}, "danica-test")
	c.Player.ByIndex(0).AddEnergy("test", 100)
	advanceCoreFrame(c)
	return r
}

// do runs an action as soon as it is possible and returns the frame it started on.
func (r *danicaRun) do(k keys.Char, a action.Action) int {
	r.Helper()
	for range 3000 {
		err := error(player.ErrActionNotReady)
		if r.c.Player.CanQueueNextAction() {
			err = r.c.Player.ReadyCheck(a, k, nil)
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) {
			advanceCoreFrame(r.c)
			continue
		}
		if err == nil {
			err = r.c.Player.Exec(a, k, nil)
		}
		if err != nil {
			r.Fatalf("%v %v: %v", k, a, err)
		}
		start := r.c.F
		for a == action.ActionSwap && r.c.Player.ActiveChar().Base.Key != k {
			advanceCoreFrame(r.c)
		}
		return start
	}
	r.Fatalf("%v never became possible", a)
	return 0
}

// fight uses Will to Purge whenever it is ready and Normal Attacks otherwise.
func (r *danicaRun) fight(actions int) {
	r.Helper()
	for range actions {
		// the Will is only known once the last hit has landed
		for !r.c.Player.CanQueueNextAction() {
			advanceCoreFrame(r.c)
		}
		if v, _ := r.c.Player.ByIndex(0).Condition([]string{"purge"}); v == true {
			r.do(keys.Danica, action.ActionSkill)
		} else {
			r.do(keys.Danica, action.ActionAttack)
		}
	}
}

func (r *danicaRun) checkGaps(want ...int) {
	r.Helper()
	for range 60 {
		advanceCoreFrame(r.c)
	}
	var got []int
	for i := 1; i < len(r.hits); i++ {
		got = append(got, r.hits[i]-r.hits[i-1])
	}
	if !slices.Equal(got, want) {
		r.Errorf("hit gaps %v, want %v", got, want)
	}
}

func TestDanicaNormalGaps(t *testing.T) {
	r := newDanicaRun(t)
	for range 6 {
		r.do(keys.Danica, action.ActionAttack)
	}
	// N1 N2 N3a N3b N4 N1 N2
	r.checkGaps(37, 47, 18, 56, 61, 37)
}

func TestDanicaPurgeGaps(t *testing.T) {
	r := newDanicaRun(t)
	r.do(keys.Danica, action.ActionSkill)
	r.fight(16)
	r.checkGaps(
		36, 37, 47, 18, 56, // E N1 N2 N3a N3b N4
		50, 60, 41, // 1st purge, N2 N3a (cancelled)
		50, 58, 14, 44, // 2nd purge, N3a N3b N4 at +40%
		50, 61, // 3rd purge, N4 at +60%
		49, 61, // 4th purge, N4
		49, 61, // 5th purge (breaks the Anchor), N1
	)
}

func TestDanicaPurgeCancels(t *testing.T) {
	for next, want := range map[action.Action]int{
		action.ActionSkill: 59, // the Rite fills the Will at once
		action.ActionDash:  80,
		action.ActionJump:  80,
		action.ActionSwap:  74,
	} {
		r := newDanicaRun(t)
		r.do(keys.Diona, action.ActionSwap)
		r.do(keys.Diona, action.ActionSkill) // Cryo for the Radiance
		r.do(keys.Danica, action.ActionSwap)
		r.do(keys.Danica, action.ActionSkill)
		r.do(keys.Danica, action.ActionAttack)
		r.do(keys.Danica, action.ActionAttack)
		r.do(keys.Danica, action.ActionBurst)
		r.fight(3)
		k := keys.Danica
		if next == action.ActionSwap {
			k = keys.Diona
		}
		purge := r.c.F
		if got := r.do(k, next) - purge; got != want {
			t.Errorf("Will to Purge to %v: %vf, want %vf", next, got, want)
		}
	}
}
