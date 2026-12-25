package characters

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/anastasya"
	_ "github.com/genshinsim/gcsim/internal/characters/beidou"
	_ "github.com/genshinsim/gcsim/internal/characters/diona"
	_ "github.com/genshinsim/gcsim/internal/characters/sucrose"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// The numbers in these tests are counted on 60 fps recordings of the released character.

type anastasyaRun struct {
	*testing.T
	c     *core.Core
	crown []int // frame of the first hit of every Palestar Crown attack
	extra []int // frame of every hit added by To the New World
}

func newAnastasyaRun(t *testing.T, cons int) *anastasyaRun {
	t.Helper()
	c, trg := makeCore(1)
	for i, k := range []keys.Char{keys.Anastasya, keys.Beidou, keys.Diona, keys.Sucrose} {
		prof := testhelper.DefaultProfile(k, testhelper.TestWeaponKey)
		if i == 0 {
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
	r := &anastasyaRun{T: t, c: c}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		switch abil := args[1].(*info.AttackEvent).Info.Abil; {
		case strings.HasPrefix(abil, "Palestar Crown (New World)"):
			r.extra = append(r.extra, c.F)
		case strings.HasPrefix(abil, "Palestar Crown"):
			if n := len(r.crown); n == 0 || c.F-r.crown[n-1] > 10 { // the second hit follows 6 frames later
				r.crown = append(r.crown, c.F)
			}
		}
	}, "anastasya-test")
	c.Player.ByIndex(0).AddEnergy("test", 100)
	r.wait(1)
	return r
}

func (r *anastasyaRun) wait(frames int) {
	for range frames {
		advanceCoreFrame(r.c)
	}
}

// do runs an action as soon as it is possible and returns the frame it started on.
func (r *anastasyaRun) do(k keys.Char, a action.Action, p map[string]int) int {
	r.Helper()
	for range 3000 {
		if !r.c.Player.CanQueueNextAction() {
			advanceCoreFrame(r.c)
			continue
		}
		err := r.c.Player.ReadyCheck(a, k, p)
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
		return r.c.F
	}
	r.Fatalf("%v never became possible", a)
	return 0
}

func (r *anastasyaRun) cond(name string) any {
	r.Helper()
	v, err := r.c.Player.ByIndex(0).Condition([]string{name})
	if err != nil {
		r.Fatalf("condition %v: %v", name, err)
	}
	return v
}

func (r *anastasyaRun) sealed() int {
	n := 0
	for _, x := range r.c.Player.Chars() {
		if x.Sealed {
			n++
		}
	}
	return n
}

func (r *anastasyaRun) critDMG(i int) float64 { return r.c.Player.ByIndex(i).Stat(attributes.CD) }

// The Radiant Reign of Night: every member gets +12% CRIT DMG for 20s after E; Sealed members hand theirs over.
func TestAnastasyaAccolades(t *testing.T) {
	r := newAnastasyaRun(t, 0)
	base := make([]float64, 4)
	for i := range base {
		base[i] = r.critDMG(i)
	}
	check := func(when string, want ...float64) {
		t.Helper()
		for i, w := range want {
			if got := r.critDMG(i) - base[i]; math.Abs(got-w) > 1e-9 {
				t.Errorf("%v: member %v has %+.3f CRIT DMG, want %+.3f", when, i, got, w)
			}
		}
	}
	check("before E", 0, 0, 0, 0)
	r.do(keys.Anastasya, action.ActionSkill, map[string]int{"hold": 1})
	r.wait(20)
	check("after E", 0.12, 0.12, 0.12, 0.12)
	r.do(keys.Anastasya, action.ActionBurst, nil)
	r.wait(105)
	check("members Sealed", 0.48, 0, 0, 0)
}

// honorSeal casts Hold E and the Burst and returns the frame the members were Sealed on.
func (r *anastasyaRun) honorSeal() int {
	r.Helper()
	r.do(keys.Anastasya, action.ActionSkill, map[string]int{"hold": 1})
	r.do(keys.Anastasya, action.ActionBurst, nil)
	for i := 0; r.sealed() == 0; i++ {
		if i > 200 {
			r.Fatal("the members were never Sealed")
		}
		r.wait(1)
	}
	if n := r.sealed(); n != 3 {
		r.Errorf("%v characters Sealed, want 3", n)
	}
	return r.c.F
}

func (r *anastasyaRun) untilUnsealed() int {
	r.Helper()
	for i := 0; r.sealed() > 0; i++ {
		if i > 3000 {
			r.Fatal("the Seal never ended")
		}
		r.wait(1)
	}
	return r.c.F
}

// The Evernight Yields to Dawn lasts 14s: without Normal Attacks the Seal ends with it and there is no Doom.
func TestAnastasyaHonorSealTimeout(t *testing.T) {
	r := newAnastasyaRun(t, 0)
	start := r.honorSeal()
	if got := r.untilUnsealed() - start; got != 14*60 {
		t.Errorf("Sealed for %v frames, want %v", got, 14*60)
	}
	if got := r.cond("doom"); got != 0 {
		t.Errorf("%v Dooms after a Seal that ran out, want 0", got)
	}
	if got := r.cond("honor"); got != true {
		t.Error("the Blessing of Honor must outlast the Burst: its timer was paused")
	}
}

// Normal Attacks break the Seal early, which allows one Doom per member.
func TestAnastasyaHonorSealBroken(t *testing.T) {
	r := newAnastasyaRun(t, 0)
	start := r.honorSeal()
	for range 5 {
		r.do(keys.Anastasya, action.ActionAttack, nil)
	}
	if got := r.untilUnsealed() - start; got > 4*60 {
		t.Errorf("five Normal Attacks took %v frames to break the Seal", got)
	}
	if got := r.cond("doom"); got != 3 {
		t.Errorf("%v Dooms, want 3", got)
	}
}

// Without a Doom, E only ends the Blessing of Honor and the Seal: no DMG, no new Blessing, and the cooldown keeps running.
func TestAnastasyaHonorSkillEndsBlessing(t *testing.T) {
	r := newAnastasyaRun(t, 0)
	r.honorSeal()
	cd := r.c.Player.ByIndex(0).Cooldown(action.ActionSkill)
	if cd == 0 {
		t.Fatal("E must still be on cooldown while the others are Sealed")
	}
	hits := 0
	r.c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		abil := args[1].(*info.AttackEvent).Info.Abil
		if !strings.HasPrefix(abil, "The Evernight Yields to Dawn") { // the Burst lands right after the Seal starts
			hits++
		}
	}, "anastasya-test-hits")
	pressed := r.c.F
	if waited := r.do(keys.Anastasya, action.ActionSkill, nil) - pressed; waited > 10 {
		t.Errorf("E waited %v frames for its cooldown", waited)
	}
	if n := r.sealed(); n != 0 {
		t.Errorf("%v characters still Sealed after E", n)
	}
	for name, want := range map[string]any{"honor": false, "love": false, "crown": false, "doom": 0} {
		if got := r.cond(name); got != want {
			t.Errorf("%v is %v after E, want %v", name, got, want)
		}
	}
	if got, want := r.c.Player.ByIndex(0).Cooldown(action.ActionSkill), cd-(r.c.F-pressed); got != want {
		t.Errorf("cooldown is %v after E, want %v", got, want)
	}
	r.wait(60)
	if hits != 0 {
		t.Errorf("E dealt DMG %v times, want 0", hits)
	}

	r.c.Player.ByIndex(0).ResetActionCooldown(action.ActionSkill)
	r.do(keys.Anastasya, action.ActionSkill, nil)
	if got := r.cond("love"); got != true {
		t.Error("the next E must give the Blessing of Love")
	}
}

// A held E starts a new Blessing of Honor: nothing is left of the old Seal.
func TestAnastasyaHonorHoldAgain(t *testing.T) {
	r := newAnastasyaRun(t, 0)
	r.honorSeal()
	r.c.Player.ByIndex(0).ResetActionCooldown(action.ActionSkill)
	r.do(keys.Anastasya, action.ActionSkill, map[string]int{"hold": 1})
	if n := r.sealed(); n != 0 {
		t.Errorf("%v characters still Sealed after a new Hold E", n)
	}
	r.wait(20)
	if got := r.cond("honor"); got != true {
		t.Error("a Hold E must give the Blessing of Honor")
	}
	if got := r.cond("doom"); got != 0 {
		t.Errorf("%v Dooms after a new Hold E, want 0", got)
	}
}

// Blessed Spear: frames between the first hits of the five attacks, the shortest ones in the recordings.
func TestAnastasyaSpearTiming(t *testing.T) {
	r := newAnastasyaRun(t, 0)
	r.c.Combat.EnableHitlag = true
	first := make(map[string]int)
	r.c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		abil := args[1].(*info.AttackEvent).Info.Abil
		if _, ok := first[abil]; !ok {
			first[abil] = r.c.F
		}
	}, "anastasya-test-spear")
	r.do(keys.Anastasya, action.ActionSkill, map[string]int{"hold": 1})
	for range 5 {
		r.do(keys.Anastasya, action.ActionAttack, nil)
	}
	r.wait(60)
	for i, want := range []int{14, 40, 30, 67} {
		from, to := fmt.Sprintf("Blessed Spear %v", i), fmt.Sprintf("Blessed Spear %v", i+1)
		if got := first[to] - first[from]; got != want {
			t.Errorf("N%v to N%v takes %v frames, want %v", i+1, i+2, got, want)
		}
	}
}

// The Crown lasts 20s: ten attacks.
func TestAnastasyaCrown(t *testing.T) {
	r := newAnastasyaRun(t, 0)
	r.do(keys.Anastasya, action.ActionSkill, nil)
	r.wait(25 * 60)
	if len(r.crown) != 10 || len(r.extra) != 0 {
		t.Errorf("%v attacks, %v with the added hit, want 10 and 0", len(r.crown), len(r.extra))
	}
}

// To the New World pauses it for longer than its own 20s, because the pause starts with the cast.
func TestAnastasyaCrownNewWorld(t *testing.T) {
	r := newAnastasyaRun(t, 0)
	r.do(keys.Anastasya, action.ActionSkill, nil)
	r.do(keys.Anastasya, action.ActionBurst, nil)
	r.wait(48 * 60)
	if len(r.crown) != 21 || len(r.extra) != 11 {
		t.Errorf("%v attacks, %v with the added hit, want 21 and 11", len(r.crown), len(r.extra))
	}
}

// A new E starts a new Crown. An attack of the old one that would land 0.5s later still does, one 1.1s later does not.
func TestAnastasyaCrownRecast(t *testing.T) {
	for _, x := range []struct{ recast, old int }{{1072, 9}, {1042, 8}} {
		r := newAnastasyaRun(t, 0)
		start := r.do(keys.Anastasya, action.ActionSkill, nil)
		r.wait(x.recast - (r.c.F - start))
		r.c.Player.ByIndex(0).ResetActionCooldown(action.ActionSkill)
		again := r.do(keys.Anastasya, action.ActionSkill, nil)
		if again != start+x.recast {
			t.Fatalf("second E after %v frames, want %v", again-start, x.recast)
		}
		r.wait(25 * 60)
		if got := len(r.crown); got != x.old+10 {
			t.Errorf("E again after %v frames: %v attacks, want %v and 10", x.recast, got, x.old)
		}
	}
}

// C1: a Cryo member's Accolades give ATK, the others' Elemental Mastery, whoever they are shared with, and the Sealed
// members keep their own. Anastasya's count three times when she is the one who is Sealed.
func TestAnastasyaAccoladesC1(t *testing.T) {
	type bonus struct{ cd, atk, em float64 }
	read := func(r *anastasyaRun) []bonus {
		out := make([]bonus, 4)
		for i := range out {
			x := r.c.Player.ByIndex(i)
			out[i] = bonus{x.Stat(attributes.CD), x.Stat(attributes.ATKP), x.Stat(attributes.EM)}
		}
		return out
	}
	check := func(when string, r *anastasyaRun, base, want []bonus) {
		t.Helper()
		for i, x := range read(r) {
			got := bonus{x.cd - base[i].cd, x.atk - base[i].atk, x.em - base[i].em}
			w := want[i]
			if math.Abs(got.cd-w.cd) > 1e-9 || math.Abs(got.atk-w.atk) > 1e-9 || math.Abs(got.em-w.em) > 1e-9 {
				t.Errorf("%v: member %v has %+.2f CRIT DMG, %+.2f ATK, %+.0f EM, want %+.2f, %+.2f, %+.0f",
					when, i, got.cd, got.atk, got.em, w.cd, w.atk, w.em)
			}
		}
	}
	// Anastasya (Cryo), Beidou (Electro), Diona (Cryo), Sucrose (Anemo)
	r := newAnastasyaRun(t, 1)
	base := read(r)
	r.honorSeal()
	check("members Sealed", r, base, []bonus{{0.48, 0.3, 120}, {0.12, 0, 60}, {0.12, 0.15, 0}, {0.12, 0, 60}})

	r = newAnastasyaRun(t, 1)
	base = read(r)
	r.do(keys.Anastasya, action.ActionSkill, nil)
	r.do(keys.Anastasya, action.ActionBurst, nil)
	r.do(keys.Beidou, action.ActionSwap, nil)
	r.wait(1)
	check("Anastasya Sealed", r, base, []bonus{{0.12, 0.15, 0}, {0.24, 0.15, 60}, {0.24, 0.3, 0}, {0.24, 0.15, 60}})
}

// Triumph is possible until 26s after To the New World starts, however early the Seal ends.
func TestAnastasyaTriumphWindow(t *testing.T) {
	for _, x := range []struct {
		after int // from the start of To the New World
		want  bool
	}{{25 * 60, true}, {27 * 60, false}} {
		r := newAnastasyaRun(t, 0)
		triumphs := 0
		r.c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			if strings.HasPrefix(args[1].(*info.AttackEvent).Info.Abil, "Palestar Edict: Triumph") {
				triumphs++
			}
		}, "anastasya-triumph-test")
		r.do(keys.Anastasya, action.ActionSkill, nil)
		start := r.do(keys.Anastasya, action.ActionBurst, nil) + 100
		r.do(keys.Beidou, action.ActionSwap, nil)
		r.wait(1)
		if n := r.sealed(); n != 1 {
			t.Fatalf("%v characters Sealed after Anastasya left, want 1", n)
		}
		r.untilUnsealed()
		r.wait(start + x.after - r.c.F)
		r.do(keys.Anastasya, action.ActionSwap, nil)
		r.wait(60)
		if got := triumphs > 0; got != x.want {
			t.Errorf("back %v frames after To the New World started: Triumph %v, want %v", x.after, got, x.want)
		}
	}
}
