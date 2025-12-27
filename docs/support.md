# ITM Go Support Guide

## Common Issues

### Large Negative Elevations
The ITM model expects height to be in meters above sea level or mean ground. Extremely large values or negative values not representing valid terrain may cause numerical instability.

### Distance Limits
The ITM model is valid for distances between 1 km and 2000 km.
- Under 1 km: The model is less accurate; free-space loss or simple ground reflection models are preferred.
- Over 2000 km: The tropospheric scattering approximations may break down.

### Frequency Limits
Valid frequency range is 20 MHz to 20 GHz.

## Troubleshooting
If a link gives unexpected "0 dB loss":
1. Check the error code. A code of `4` indicates invalid inputs.
2. Verify the antenna heights. If antennas are very close to terrain (under 0.5m), the model may clip to free-space or return warnings.
3. Check the Wave Number (`Prop.WN`). If this is negative or zero, the frequency input was likely invalid.

## Contact Reference
For technical questions about the underlying ITM algorithm, refer to the [NTIA ITM Documentation](https://www.its.bldrdoc.gov/media/50674/itm.pdf).
For issues with the Go implementation, contact the package maintainers via GitHub.
