# go-itm Internal Architecture: Developer Guide

## Porting Strategy
This project is a direct port of the NTIA ITM C++ implementation (v1.2.2). The goal was to preserve numerical accuracy while improving the codebase for the Go ecosystem.

### Key Changes from C++
1. **Thread Safety**: The original C++ implementation made heavy use of `static` variables inside functions (`adiff`, `ascat`, `alos`, `lrprop`, `avar`). These have been migrated to internal fields within the `Propa` and `PropV` structs to ensure the core logic is re-entrant and thread-safe.
2. **Standard Math**: We use Go's standard `math` and `math/cmplx` packages.
3. **Complex Numbers**: The model's complex ground impedance calculations are handled using `complex128`.
4. **Stripped Windows Artifacts**: Removed `_stdcall` and `__declspec(dllexport)` to make the library cross-platform.

## Package Structure
- `pkg/itm/math.go`: Mathematical primitives (Qerf, Qerfi, QTile).
- `pkg/itm/terrain.go`: Terrain analysis (Horizon detection, Least squares fit).
- `pkg/itm/core.go`: Primary algorithms (Diffraction, Scatter, Line-of-sight).
- `pkg/itm/api.go`: Public entry points ensuring ease of use.

## Verification
Verification is handled by:
- **Math Unit Tests**: Comparing math primitives against high-precision reference values.
- **Integration Tests**: Running full model simulations and asserting expected dB ranges.
- **Reference Parity**: (Ongoing) Comparing against the archived C++ code output for standard test vectors.
