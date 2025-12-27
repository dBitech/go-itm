# ITM (Longley-Rice) Go Implementation: Product Overview

## Introduction
The Irregular Terrain Model (ITM), also known as the Longley-Rice model, is a classic radio propagation model used for predicting terrestrial radiowave propagation. It is a standard tool for telecommunications planning, radar coverage analysis, and spectrum management.

## Why Go?
Porting this model to Go brings several modern advantages:
- **Efficiency**: Go's performance is comparable to C++, but with safer memory management.
- **Concurrency**: Easy scaling for large-scale coverage simulations.
- **Portability**: Compiles to a single binary for multiple platforms without complex dependencies.
- **Maintainability**: Clear, idiomatic code with built-in testing and documentation.

## History
The original ITM was developed by Anita Longley and Phil Rice at the Institute for Telecommunication Sciences (ITS) in the 1960s and 1970s. It has since undergone several revisions, with version 1.2.2 being the most widely used stable implementation.

## Key Features
- **Broad Frequency Range**: Supports frequencies from 20 MHz up to 20 GHz.
- **Irregular Terrain**: Accounts for terrain diffraction and tropospheric scattering.
- **Statistical Variability**: Models time, location, and situation variability for reliable link planning.

## Target Audience
- **Telecommunications Engineers**: Planning wireless networks and link budgets.
- **Product Managers**: Evaluating coverage capabilities and regulatory compliance.
- **Research Scientists**: Modeling propagation in complex geographic regions.
