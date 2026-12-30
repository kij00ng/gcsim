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
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The gaps in these tests are measured on recordings of the released character, hit to hit. The C2 and Will rules are the
// ones of the 7.3 ability config.

type danicaRun struct {
	*testing.T
	c    *core.Core
	hits []int // frames of Danica's Normal Attack, Scouring Anchor and Will to Purge hits
	mult map[string]float64
	part int // Danica's particles
}

func newDanicaRun(t *testing.T, cons int) *danicaRun {
	t.Helper()
	c, trg := makeCore(1)
	c.Flags.EnableHitlag, c.Combat.EnableHitlag = true, true
	c.Flags.DefHalt, c.Combat.DefHalt = true, true
	for _, k := range []keys.Char{keys.Danica, keys.Diona} {
		prof := testhelper.DefaultProfile(k, testhelper.TestWeaponKey)
		if k == keys.Danica {
			prof.Base.Cons = cons
		}
		if _, err := c.AddChar(prof); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	r := &danicaRun{T: t, c: c, mult: map[string]float64{}}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ai := args[1].(*info.AttackEvent).Info
		if ai.ActorIndex != 0 {
			return
		}
		r.mult[strings.TrimSuffix(ai.Abil, " (Stellar-Conduct)")] = ai.Mult
		for _, s := range []string{"Normal", "Scouring Anchor", "Will to Purge"} {
			if strings.Contains(ai.Abil, s) {
				r.hits = append(r.hits, c.F)
			}
		}
	}, "danica-test")
	c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		if p := args[0].(character.Particle); p.Source == keys.Danica.String() {
			r.part++
		}
	}, "danica-test-particle")
	c.Player.ByIndex(0).AddEnergy("test", 100)
	advanceCoreFrame(c)
	return r
}

// do runs an action as soon as it is possible and returns the frame it started on.
func (r *danicaRun) do(k keys.Char, a action.Action) int { return r.doWith(k, a, nil) }

func (r *danicaRun) doWith(k keys.Char, a action.Action, p map[string]int) int {
	r.Helper()
	for range 3000 {
		err := error(player.ErrActionNotReady)
		if r.c.Player.CanQueueNextAction() {
			err = r.c.Player.ReadyCheck(a, k, p)
		}
		if errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) {
			advanceCoreFrame(r.c)
			continue
		}
		if err == nil {
			err = r.c.Player.Exec(a, k, p)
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

func (r *danicaRun) wait(frames int) {
	for range frames {
		advanceCoreFrame(r.c)
		r.c.Events.Emit(event.OnTick) // the simulation does this after every frame
	}
}

func (r *danicaRun) cond(name string) any {
	r.Helper()
	v, err := r.c.Player.ByIndex(0).Condition([]string{name})
	if err != nil {
		r.Fatalf("condition %v: %v", name, err)
	}
	return v
}

func (r *danicaRun) want(when string, conds map[string]any) {
	r.Helper()
	for name, w := range conds {
		if got := r.cond(name); got != w {
			r.Errorf("%v: %v is %v, want %v", when, name, got, w)
		}
	}
}

// fight uses Will to Purge whenever it is ready and Normal Attacks otherwise.
func (r *danicaRun) fight(actions int) {
	r.Helper()
	for range actions {
		// the Will is only known once the last hit has landed
		for !r.c.Player.CanQueueNextAction() {
			advanceCoreFrame(r.c)
		}
		if r.cond("purge") == true {
			r.do(keys.Danica, action.ActionSkill)
		} else {
			r.do(keys.Danica, action.ActionAttack)
		}
	}
}

func (r *danicaRun) checkGaps(want ...int) {
	r.Helper()
	r.wait(60)
	var got []int
	for i := 1; i < len(r.hits); i++ {
		got = append(got, r.hits[i]-r.hits[i-1])
	}
	if !slices.Equal(got, want) {
		r.Errorf("hit gaps %v, want %v", got, want)
	}
}

func TestDanicaNormalGaps(t *testing.T) {
	r := newDanicaRun(t, 0)
	for range 6 {
		r.do(keys.Danica, action.ActionAttack)
	}
	// N1 N2 N3a N3b N4 N1 N2
	r.checkGaps(37, 47, 18, 56, 61, 37)
}

func TestDanicaPurgeGaps(t *testing.T) {
	r := newDanicaRun(t, 0)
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
		r := newDanicaRun(t, 0)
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

// C2: the first swap-in uses Will to Protect without Will or Anchor, and only once per combat.
func TestDanicaC2Entry(t *testing.T) {
	for _, cons := range []int{0, 2} {
		r := newDanicaRun(t, cons)
		r.do(keys.Diona, action.ActionSwap)
		r.do(keys.Danica, action.ActionSwap)
		r.wait(60)
		has := cons >= 2
		r.want("after the swap-in", map[string]any{"anchor": has, "guard": has, "edict": has})
		if _, hit := r.mult["Will to Protect"]; hit != has {
			t.Errorf("C%v: Will to Protect hit %v, want %v", cons, hit, has)
		}
		if !has {
			continue
		}
		r.do(keys.Diona, action.ActionSwap)
		r.want("off-field", map[string]any{"anchor": true, "edict": false})
		r.wait(25 * 60)
		r.want("Anchor over", map[string]any{"anchor": false, "guard": false})
		r.do(keys.Danica, action.ActionSwap)
		r.wait(60)
		r.want("second swap-in", map[string]any{"anchor": false, "guard": false, "edict": false})
	}
}

// C2: the first swap-in also turns a Cleaner into a Royal Guard.
func TestDanicaC2EntryFromCleaner(t *testing.T) {
	r := newDanicaRun(t, 2)
	r.do(keys.Danica, action.ActionSkill)
	r.fight(5)
	r.want("fought", map[string]any{"cleaner": true, "purges": 1})
	r.do(keys.Diona, action.ActionSwap)
	r.wait(60)
	r.do(keys.Danica, action.ActionSwap)
	r.want("back", map[string]any{"cleaner": false, "guard": true, "purges": 0, "edict": true})
}

func TestDanicaCleansingEdict(t *testing.T) {
	r := newDanicaRun(t, 2)
	r.do(keys.Diona, action.ActionSwap)
	r.do(keys.Danica, action.ActionSwap)
	start := r.doWith(keys.Danica, action.ActionSkill, map[string]int{"hold": 1})
	r.wait(60)
	r.want("held", map[string]any{"cleaner": true, "guard": false, "purges": 1, "edict": false})
	if got := r.hits[0] - start; got != 59 { // 15f hold and the usual 44f
		t.Errorf("the held Will to Purge hits after %vf, want 59f", got)
	}
	held := r.mult["Will to Purge"]
	r.do(keys.Danica, action.ActionAttack)
	r.do(keys.Danica, action.ActionAttack)
	r.do(keys.Danica, action.ActionSkill)
	r.wait(60)
	if ratio := held / r.mult["Will to Purge"]; ratio < 1.4999 || ratio > 1.5001 {
		t.Errorf("the held Will to Purge deals %.3fx, want 1.5x", ratio)
	}
	r.want("second", map[string]any{"purges": 2})
}

// Will to Cleanse: the hits of other characters give none in Cleaner form, her own give none in Royal Guard form.
func TestDanicaWillByForm(t *testing.T) {
	r := newDanicaRun(t, 0)
	r.do(keys.Danica, action.ActionSkill)
	r.do(keys.Diona, action.ActionSwap)
	r.do(keys.Diona, action.ActionSkill)
	r.wait(60)
	r.want("no form", map[string]any{"will": 100.0})
	r.do(keys.Danica, action.ActionSwap)
	r.do(keys.Danica, action.ActionAttack)
	r.wait(60)
	r.want("Royal Guard", map[string]any{"guard": true, "will": 0.0})

	r = newDanicaRun(t, 0)
	r.do(keys.Danica, action.ActionSkill)
	r.fight(5)
	r.do(keys.Diona, action.ActionSwap)
	r.do(keys.Diona, action.ActionSkill)
	r.wait(60)
	r.want("Cleaner", map[string]any{"cleaner": true, "will": 0.0})
}

// E and Will to Protect share a 16s particle cooldown.
func TestDanicaParticles(t *testing.T) {
	for wait, want := range map[int]int{14 * 60: 1, 17 * 60: 2} {
		r := newDanicaRun(t, 0)
		r.do(keys.Danica, action.ActionSkill)
		r.do(keys.Diona, action.ActionSwap)
		r.do(keys.Diona, action.ActionSkill)
		r.wait(wait)
		r.do(keys.Danica, action.ActionSwap)
		r.wait(200)
		if r.part != want {
			t.Errorf("Will to Protect after %vf: particles %v times, want %v", wait, r.part, want)
		}
	}
}
