package gddbvram

import "testing"

func TestTextureVRAMBytes(t *testing.T) {
	got := TextureVRAMBytes(2048, 2048, FormatBC7, false)
	if got != 4194304 {
		t.Fatalf("expected 4194304, got %d", got)
	}
	gotMip := TextureVRAMBytes(2048, 2048, FormatBC7, true)
	if gotMip <= got {
		t.Fatalf("expected mipmaps to increase bytes, got %d", gotMip)
	}
}

func TestComputeSpriteGrid(t *testing.T) {
	g := ComputeSpriteGrid(16, 64, 64, 0)
	if g.AtlasWidth != 256 || g.AtlasHeight != 256 {
		t.Fatalf("expected 256x256, got %dx%d", g.AtlasWidth, g.AtlasHeight)
	}
}

func TestSteamNetRevenue(t *testing.T) {
	net := SteamNetRevenue(100000, 0.10, 0.08)
	if net <= 0 || net >= 100000 {
		t.Fatalf("unexpected net revenue %f", net)
	}
}
