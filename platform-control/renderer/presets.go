package renderer

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// ComputePreset is a named CPU and memory allocation.
type ComputePreset struct {
	VCPU   float64 `json:"vcpu"`
	Memory string  `json:"memory"`
}

// CPU returns the preset's CPU in Kubernetes resource notation.
func (p ComputePreset) CPU() string {
	millicores := int(math.Round(p.VCPU * 1000))
	if millicores%1000 == 0 {
		return strconv.Itoa(millicores / 1000)
	}

	return strconv.Itoa(millicores) + "m"
}

// Label returns the portal's display name, for example "Flex 512 MiB · 0.5 vCPU".
func (p ComputePreset) Label(name string) string {
	family, _, ok := strings.Cut(name, "-")
	if !ok || family == "" {
		return name
	}
	family = strings.ToUpper(family[:1]) + family[1:]

	return family + " " + MemoryLabel(p.Memory) + " · " + VCPULabel(p.VCPU) + " vCPU"
}

// DefaultComputePresets returns the built-in compute sizes. Callers get a copy
// so they may override prices or add presets from settings.
func DefaultComputePresets() map[string]ComputePreset {
	return map[string]ComputePreset{
		"flex-256": {VCPU: 0.25, Memory: "256Mi"},
		"flex-512": {VCPU: 0.5, Memory: "512Mi"},
		"flex-1g":  {VCPU: 1, Memory: "1Gi"},
		"pro-2g":   {VCPU: 2, Memory: "2Gi"},
	}
}

// PresetNames returns the preset names in a stable order.
func PresetNames(presets map[string]ComputePreset) []string {
	names := make([]string, 0, len(presets))
	for name := range presets {
		names = append(names, name)
	}
	sort.Strings(names)

	return names
}

// MemoryLabel spells a Kubernetes memory quantity in binary units.
func MemoryLabel(quantity string) string {
	switch {
	case strings.HasSuffix(quantity, "Gi"):
		return strings.TrimSuffix(quantity, "Gi") + " GiB"
	case strings.HasSuffix(quantity, "Mi"):
		return strings.TrimSuffix(quantity, "Mi") + " MiB"
	default:
		return quantity
	}
}

// VCPULabel drops a trailing zero from a vCPU count.
func VCPULabel(vcpu float64) string {
	return strconv.FormatFloat(vcpu, 'f', -1, 64)
}

// CPUValue converts a Kubernetes CPU quantity to vCPU.
func CPUValue(quantity string) float64 {
	value := strings.TrimSpace(quantity)
	if strings.HasSuffix(value, "m") {
		return parseQuantity(strings.TrimSuffix(value, "m")) / 1000
	}

	return parseQuantity(value)
}

// MemoryGiB converts a Kubernetes memory quantity to gibibytes.
func MemoryGiB(quantity string) float64 {
	value := strings.TrimSpace(quantity)
	switch {
	case strings.HasSuffix(value, "Gi"):
		return parseQuantity(strings.TrimSuffix(value, "Gi"))
	case strings.HasSuffix(value, "Mi"):
		return parseQuantity(strings.TrimSuffix(value, "Mi")) / 1024
	case strings.HasSuffix(value, "Ki"):
		return parseQuantity(strings.TrimSuffix(value, "Ki")) / (1024 * 1024)
	default:
		return parseQuantity(value) / (1024 * 1024 * 1024)
	}
}

func parseQuantity(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}

	return parsed
}

func presetFor(presets map[string]ComputePreset, name string) (ComputePreset, bool) {
	if len(presets) == 0 {
		presets = DefaultComputePresets()
	}
	preset, ok := presets[name]

	return preset, ok && name != ""
}

func presetsOrDefault(presets map[string]ComputePreset) map[string]ComputePreset {
	if len(presets) == 0 {
		return DefaultComputePresets()
	}

	return presets
}

// ApplyOverride returns the process with the environment's compute and scaling
// override applied.
func ApplyOverride(process Process, override ProcessOverride, presets map[string]ComputePreset) Process {
	return applyOverride(process, override, presets)
}

// Resources returns a process's effective CPU and memory.
func (p Process) Resources() (string, string) {
	return processCPU(p), processMemory(p)
}

// applyOverride replaces a process's compute and scaling with the override.
func applyOverride(process Process, override ProcessOverride, presets map[string]ComputePreset) Process {
	if preset, ok := presetFor(presets, override.Compute); ok {
		process.CPU = preset.CPU()
		process.Memory = preset.Memory
	}
	if override.MinScale > 0 {
		process.Scaling.MinScale = override.MinScale
	}
	if override.MaxScale > 0 {
		process.Scaling.MaxScale = override.MaxScale
	}
	if override.Target > 0 {
		process.Scaling.Target = override.Target
	}

	return process
}

// ScalingBounds is the effective autoscaling configuration of one process in
// one environment.
type ScalingBounds struct {
	Min               int
	Max               int
	Target            int
	ScaleToZero       bool
	SleepAfterMinutes int
}

// EffectiveScaling applies the environment's scale-to-zero choice and the
// tier guardrails to the process's overrides.
func EffectiveScaling(process Process, tier string, environmentScaleToZero *bool, override ProcessOverride) ScalingBounds {
	scaleToZero := tier != "prod"
	if tier == "staging" {
		scaleToZero = environmentScaleToZero != nil && *environmentScaleToZero
	}
	if override.ScaleToZero != nil {
		scaleToZero = *override.ScaleToZero
	}
	if tier == "prod" {
		scaleToZero = false
	}

	minimum := process.Scaling.MinScale
	if minimum < 0 {
		minimum = 0
	}
	if !scaleToZero && minimum < 1 {
		minimum = 1
	}
	if tier == "prod" && minimum < 1 {
		minimum = 1
	}

	maximum := 3
	switch tier {
	case "prod":
		maximum = 10
	case "preview":
		maximum = 2
	}
	if process.Scaling.MaxScale > 0 {
		maximum = process.Scaling.MaxScale
	}
	if tier == "preview" && maximum > 2 {
		maximum = 2
	}
	if maximum < minimum {
		maximum = minimum
	}

	sleepAfter := 0
	if scaleToZero && override.SleepAfterMinutes > 0 {
		sleepAfter = max(override.SleepAfterMinutes, MinimumSleepMinutes(tier))
	}

	return ScalingBounds{
		Min:               minimum,
		Max:               maximum,
		Target:            process.Scaling.Target,
		ScaleToZero:       scaleToZero,
		SleepAfterMinutes: sleepAfter,
	}
}

// MinimumSleepMinutes is the shortest scale-to-zero retention a tier allows.
func MinimumSleepMinutes(tier string) int {
	if tier == "prod" {
		return 0
	}

	return 1
}
