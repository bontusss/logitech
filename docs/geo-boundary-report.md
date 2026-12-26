# Nigeria Boundary Data Quality Report

Generated: 2026-12-25 08:17 UTC  
Boundary version after import: `19`

## Source records

| Kind | Source | Version | Licence | Attribution | Checksum (sha256) |
|---|---|---|---|---|---|
| country | ocha_hdx | COD-AB NGA v01 (2025-10-30) | CC BY-IGO | OCHA Nigeria / HDX | `80a0a3d76eee7af4…` |
| state | ocha_hdx | COD-AB NGA v01 (2025-10-30) | CC BY-IGO | OCHA Nigeria / HDX | `3792ea89ec11b216…` |
| lga | ocha_hdx | COD-AB NGA v01 (2025-10-30) | CC BY-IGO | OCHA Nigeria / HDX | `9a847cae5e294d6c…` |

Primary boundary data: OCHA/HDX COD-AB. Fallback, when used: geoBoundaries `gbOpen` (CC BY 4.0, attribution required). GADM is not used.

## Summary

- Supported states (active listed provider routes): **1**
- External LGA features read: **774**
- LGAs matched to polygons: **17** (primary 17, fallback 0)
- BOL LGAs in supported states: **17**
- BOL LGAs without a polygon: **0**
- Unmatched external features in supported states: **0**
- Supported states without a state outline: **0**

## Supported states

| State | BOL LGAs | With polygon | Missing |
|---|---:|---:|---:|
| Abia | 17 | 17 | 0 |

## Abia LGAs

| LGA | Zone ID | Polygon imported | Official source name |
|---|---|---|---|
| Aba North | `62714262-d624-4c9c-a5b7-e4b52932619a` | yes | Aba North |
| Aba South | `c1d54159-efbd-429b-b43c-4f4cf00bf458` | yes | Aba South |
| Arochukwu | `8e989f88-0e0d-4e64-b736-81485afd4a4c` | yes | Arochukwu |
| Bende | `33ce423e-bf93-49b6-8c59-e20816957fcc` | yes | Bende |
| Ikwuano | `be6571cc-6bde-4e14-8950-bfdc5bef57d2` | yes | Ikwuano |
| Isiala Ngwa North | `c17eb1ec-8e57-42db-9fa6-9169ee0b22e2` | yes | Isiala-Ngwa North |
| Isiala Ngwa South | `73eae962-8cdf-4bca-b1ae-f0f521accbf7` | yes | Isiala-Ngwa South |
| Isuikwuato | `e6eaa71a-3874-4c9a-b2f4-f57a29114d8f` | yes | Isiukwuato |
| Obi Ngwa | `901d47f1-0a6f-4e6f-9a3f-29c2d1d5586b` | yes | Obi Ngwa |
| Ohafia | `d7098f7c-dca8-47f7-94f3-d4822c3841a9` | yes | Ohafia |
| Osisioma | `3bdeea50-9e5a-4c98-b595-f8fb796c0fe3` | yes | Osisioma Ngwa |
| Ugwunagbo | `0f258bb9-17a3-4085-b7fa-0b5f7d69bd09` | yes | Ugwunagbo |
| Ukwa East | `5961dc30-03bd-43b4-91ac-71290dd2f266` | yes | Ukwa East |
| Ukwa West | `a7e0ecab-7202-418a-a074-c37352862936` | yes | Ukwa West |
| Umu Nneochi | `d0d924c6-9b6a-4191-9163-95159799a3ad` | yes | Umu-Nneochi |
| Umuahia North | `6d9b7d60-be65-4525-ac7d-734a1f4f47ff` | yes | Umuahia North |
| Umuahia South | `b5dc0484-4180-4aab-8a93-3db0b72a2162` | yes | Umuahia South |

## BOL LGAs without a polygon

None in supported states.

## Unmatched external LGA features

None in supported states.

## Neighbourhoods

| State | LGA | Neighbourhood | Provider service zones | Shape | Radius (m) |
|---|---|---|---:|---|---:|
| Abia | Aba North | Aba Town | 1 | missing | — |
| Abia | Aba North | Ariaria | 2 | missing | — |
| Abia | Aba South | Ariaria | 0 | missing | — |
| Abia | Aba South | Ngwa road | 1 | missing | — |

Neighbourhoods used by at least one provider service zone but missing a shape: Aba Town (Aba North, Abia); Ariaria (Aba North, Abia); Ngwa road (Aba South, Abia).

## Notes

- Only LGAs in supported states are imported. Run `geoimport` again when a new state gets its first active listed provider route.
- A point outside every supported-state polygon is `unsupported`. A point inside a supported state but outside every imported LGA polygon is `unresolved` with a boundary-gap flag.
- Neighbourhood shapes are BOL-maintained. Missing shapes do not block LGA resolution; the pin resolves to the LGA only until a polygon or point+radius shape is approved.
- LGAs in supported states with no polygon remain visible here; the UI falls back to pin/manual for them.
