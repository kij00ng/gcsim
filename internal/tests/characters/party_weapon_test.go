package characters

import (
	"testing"

	_ "github.com/genshinsim/gcsim/internal/weapons/claymore/torrentsofspring"
	_ "github.com/genshinsim/gcsim/internal/weapons/spear/fracturedhalo"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

// A party-wide weapon buff has to reach every party member no matter which slot the wearer is in.
func TestPartyWeaponBuffAnySlot(t *testing.T) {
	for weap, mod := range map[keys.Weapon]string{
		keys.TorrentsOfSpring: "torrents-ssc-danica",
		keys.FracturedHalo:    "fracturedhalo-lc-dmg",
	} {
		for _, party := range [][]keys.Char{{keys.Danica, keys.Diona}, {keys.Diona, keys.Danica}} {
			c, _ := makeCore(1)
			for _, k := range party {
				prof := testhelper.DefaultProfile(k, testhelper.TestWeaponKey)
				if k == keys.Danica {
					prof.Weapon.Key = weap
				}
				if _, err := c.AddChar(prof); err != nil {
					t.Fatalf("error adding char: %v", err)
				}
			}
			c.Player.SetActive(0)
			if err := c.Init(); err != nil {
				t.Fatalf("error initializing core: %v", err)
			}
			for _, char := range c.Player.Chars() {
				if !char.ReactBonusModIsActive(mod) {
					t.Errorf("%v, party %v: %v has no %v", weap, party, char.Base.Key, mod)
				}
			}
		}
	}
}
