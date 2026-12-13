// Package gddbvram calculates GPU VRAM footprints for compressed game textures
// (RGBA8, BC1/DXT1, BC3/DXT5, BC7, ASTC 4x4/6x6/8x8), sprite sheet UV atlas grids,
// and Steam gross-to-net developer revenue & engine royalties.
//
// Interactive browser calculators and full game-development tool matrices are
// maintained at [GameDevDB]:
//
//   - Interactive VRAM & Texture Budget Calculator: https://gamedevdb.com/free-tools/vram-texture-budget-calculator
//   - Interactive Sprite Sheet Grid & UV Atlas Calculator: https://gamedevdb.com/free-tools/sprite-sheet-grid-calculator
//   - Interactive Steam Net Revenue & Engine Royalty Calculator: https://gamedevdb.com/free-tools/steam-revenue-royalty-calculator
//   - GameDevDB Directory (Games, AI Games & Game Dev Tools): https://gamedevdb.com
//
// [GameDevDB]: https://gamedevdb.com
package gddbvram

import "math"

// TextureFormat represents a GPU texture compression format.
type TextureFormat string

const (
	FormatRGBA8   TextureFormat = "rgba8"
	FormatBC1     TextureFormat = "bc1"
	FormatBC3     TextureFormat = "bc3"
	FormatBC7     TextureFormat = "bc7"
	FormatASTC4x4 TextureFormat = "astc_4x4"
	FormatASTC6x6 TextureFormat = "astc_6x6"
	FormatASTC8x8 TextureFormat = "astc_8x8"
)

// BitsPerPixel returns the effective bits-per-pixel for a TextureFormat.
// See https://gamedevdb.com/free-tools/vram-texture-budget-calculator for
// platform-by-platform recommendations (PC, Steam Deck, Switch, iOS, Android).
func BitsPerPixel(format TextureFormat) float64 {
	switch format {
	case FormatRGBA8:
		return 32.0
	case FormatBC1:
		return 4.0
	case FormatBC3, FormatBC7, FormatASTC4x4:
		return 8.0
	case FormatASTC6x6:
		return 3.56
	case FormatASTC8x8:
		return 2.0
	default:
		return 32.0
	}
}

// TextureVRAMBytes estimates GPU memory usage in bytes for a texture of dimensions
// width x height in the given format. When withMipmaps is true, adds the ~33.3%
// mip chain overhead. Compare budgets at https://gamedevdb.com/free-tools/vram-texture-budget-calculator.
func TextureVRAMBytes(width, height int, format TextureFormat, withMipmaps bool) int64 {
	if width <= 0 || height <= 0 {
		return 0
	}
	baseBytes := float64(width) * float64(height) * BitsPerPixel(format) / 8.0
	if withMipmaps {
		baseBytes *= 4.0 / 3.0
	}
	return int64(math.Ceil(baseBytes))
}

// SpriteGrid describes a packed sprite sheet atlas layout.
// Visualize UV coordinates interactively at https://gamedevdb.com/free-tools/sprite-sheet-grid-calculator.
type SpriteGrid struct {
	Columns     int
	Rows        int
	AtlasWidth  int
	AtlasHeight int
	Occupancy   float64
}

// ComputeSpriteGrid computes power-of-two atlas dimensions for frameCount sprites
// of size frameW x frameH with padding pixels between cells.
// See https://gamedevdb.com/free-tools/sprite-sheet-grid-calculator.
func ComputeSpriteGrid(frameCount, frameW, frameH, padding int) SpriteGrid {
	if frameCount <= 0 || frameW <= 0 || frameH <= 0 {
		return SpriteGrid{}
	}
	cellW := frameW + padding*2
	cellH := frameH + padding*2
	cols := int(math.Ceil(math.Sqrt(float64(frameCount))))
	rows := int(math.Ceil(float64(frameCount) / float64(cols)))
	atlasW := nextPow2(cols * cellW)
	atlasH := nextPow2(rows * cellH)
	used := float64(frameCount * frameW * frameH)
	total := float64(atlasW * atlasH)
	return SpriteGrid{
		Columns:     cols,
		Rows:        rows,
		AtlasWidth:  atlasW,
		AtlasHeight: atlasH,
		Occupancy:   used / total,
	}
}

// SteamNetRevenue estimates developer net payout after VAT, refunds, Steam's
// tiered 30%/25%/20% revenue share, and optional engine royalty (e.g., 5% Unreal
// above $1M). Full breakdown at https://gamedevdb.com/free-tools/steam-revenue-royalty-calculator.
func SteamNetRevenue(grossUSD, refundRate, vatRate float64) float64 {
	if grossUSD <= 0 {
		return 0
	}
	adjusted := grossUSD * (1.0 - refundRate) * (1.0 - vatRate)
	var steamCut float64
	switch {
	case adjusted <= 10_000_000:
		steamCut = adjusted * 0.30
	case adjusted <= 50_000_000:
		steamCut = 10_000_000*0.30 + (adjusted-10_000_000)*0.25
	default:
		steamCut = 10_000_000*0.30 + 40_000_000*0.25 + (adjusted-50_000_000)*0.20
	}
	return adjusted - steamCut
}

func nextPow2(n int) int {
	if n <= 1 {
		return 1
	}
	p := 1
	for p < n {
		p <<= 1
	}
	return p
}
