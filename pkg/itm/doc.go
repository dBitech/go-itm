/*
Package itm implements the Irregular Terrain Model (ITM), also known as the Longley-Rice model.

The ITM is a general purpose model for predicting the median attenuation of radio signals over irregular terrain.
This package is a high-fidelity Go port of the NTIA's C++ reference implementation (v1.2.2).

# Architectural Overview

The library is designed for high performance and thread safety. Unlike the original FORTRAN and C++ versions
which often relied on global or static state, this implementation encapsulates state within internal structures
(Prop, PropV, Propa).

High-level functions like PointToPoint and Area are safe for concurrent use across multiple goroutines,
as they initialize fresh state for each calculation.

# Key Models

The package supports two primary prediction modes:

1. Point-to-Point: Predicts path loss between two specific points using a detailed terrain profile.
2. Area: Predicts path loss for a general area based on terrain roughness statistics (DeltaH).

# Usage Data Structures

The core of the Point-to-Point model is the elevation profile array (`elev`).
The array is formatted as follows:
  - elev[0]: The number of points minus one.
  - elev[1]: The distance between points in meters.
  - elev[2...N]: The elevation at each sample point in meters.

# Geographic Integration

While the itm package focuses on the propagation physics, the sibling package "github.com/VA7DBI/go-itm/pkg/terrain"
provides utilities for extracting these elevation profiles from real-world coordinates and SRTM data.
*/
package itm
