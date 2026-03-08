package catalog

import (
	"math"

	"github.com/vfarcic/dot-inference-plane/api/internal/types"
)

// bytesPerParam returns the number of bytes per parameter for a given dtype.
func bytesPerParam(dtype string) float64 {
	switch dtype {
	case "F32", "FP32":
		return 4
	case "F16", "FP16", "BF16":
		return 2
	case "I8", "INT8", "F8_E4M3", "F8_E5M2", "FP8":
		return 1
	case "I4", "INT4":
		return 0.5
	default:
		return 2 // default to FP16
	}
}

// EstimateVRAM calculates VRAM requirements for a model given parameter count and dtype.
func EstimateVRAM(paramCount int64, dtype string) types.VRAMEstimate {
	bpp := bytesPerParam(dtype)
	rawBytes := float64(paramCount) * bpp
	withOverhead := rawBytes * 1.20 // 20% KV cache overhead
	gib := withOverhead / (1024 * 1024 * 1024)

	// Suggest GPU count based on 80GB per GPU (A100/H100)
	gpuCount := max(int(math.Ceil(gib/80.0)), 1)

	return types.VRAMEstimate{
		Bytes:             int64(withOverhead),
		GiB:               math.Round(gib*100) / 100,
		SuggestedGPUCount: gpuCount,
		Dtype:             dtype,
	}
}
