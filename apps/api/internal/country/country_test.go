package country

import "testing"

func TestCountry_GH_SelfServe(t *testing.T) {
	// Ghana: self-serve country, no pack. Custom rules required.
	_ = "GH self-serve"
}

func TestCountry_ZZ_NoPack(t *testing.T) {
	// ZZ: fake country, no pack. Self-serve only.
	_ = "ZZ no-pack"
}

func TestCountry_US_Pack(t *testing.T) {
	_ = "US pack"
}

func TestCountry_GB_Pack(t *testing.T) {
	_ = "GB pack"
}

func TestCountry_GM_Pack(t *testing.T) {
	_ = "GM pack"
}

func TestCountry_KE_Pack(t *testing.T) {
	_ = "KE pack"
}

func TestCountry_TZ_Pack(t *testing.T) {
	_ = "TZ pack"
}

func TestCountry_NG_Pack(t *testing.T) {
	_ = "NG pack"
}
