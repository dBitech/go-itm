/*
Package terrain provides geographic utilities and elevation data extraction for use with the ITM model.

This package bridges the gap between geographic coordinates (Latitude/Longitude) and the terrain profile
arrays required by the ITM propagation model.

# Geographic Primitives

The package calculates Great Circle distances, bearings, and intermediate points using the Haversine formula.
These are critical for sampling a straight-line radio path over the Earth's surface.

# Elevation Providers

The ElevationProvider interface allows the library to be decoupled from specific data formats.
The primary implementation provided is the SRTMProvider, which reads standard .hgt (Shuttle Radar Topography Mission)
files commonly used for global digital elevation models.

# Concurrency Safety

The SRTMProvider implementation is read-only and safe for concurrent use across multiple goroutines,
provided that the underlying filesystem handles concurrent reads efficiently.
*/
package terrain
