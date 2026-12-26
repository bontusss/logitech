package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func writeReport(path string, summary importSummary) error {
	var b strings.Builder
	b.WriteString("# Nigeria Boundary Data Quality Report\n\n")
	fmt.Fprintf(&b, "Generated: %s  \n", summary.GeneratedAt.Format("2006-01-02 15:04 UTC"))
	fmt.Fprintf(&b, "Boundary version after import: `%d`\n\n", summary.BoundaryVersion)

	b.WriteString("## Source records\n\n")
	b.WriteString("| Kind | Source | Version | Licence | Attribution | Checksum (sha256) |\n")
	b.WriteString("|---|---|---|---|---|---|\n")
	for _, ds := range summary.Datasets {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | `%s` |\n",
			ds.Kind, ds.Source, ds.Version, ds.Licence, ds.Attribution, shortChecksum(ds.Checksum))
	}
	b.WriteString("\nPrimary boundary data: OCHA/HDX COD-AB. Fallback, when used: geoBoundaries `gbOpen` (CC BY 4.0, attribution required). GADM is not used.\n\n")

	statePolygonCount := map[string]int{}
	stateTotal := map[string]int{}
	for _, row := range summary.AdminRows {
		stateTotal[row.StateName]++
		if row.HasShape {
			statePolygonCount[row.StateName]++
		}
	}

	b.WriteString("## Summary\n\n")
	fmt.Fprintf(&b, "- Supported states (active listed provider routes): **%d**\n", len(summary.SupportedStates))
	fmt.Fprintf(&b, "- External LGA features read: **%d**\n", summary.OCHALGACount)
	fmt.Fprintf(&b, "- LGAs matched to polygons: **%d** (primary %d, fallback %d)\n", summary.MatchedPrimary+summary.MatchedFallback, summary.MatchedPrimary, summary.MatchedFallback)
	fmt.Fprintf(&b, "- BOL LGAs in supported states: **%d**\n", len(summary.AdminRows))
	fmt.Fprintf(&b, "- BOL LGAs without a polygon: **%d**\n", len(summary.Missing))
	fmt.Fprintf(&b, "- Unmatched external features in supported states: **%d**\n", len(summary.Unmatched))
	fmt.Fprintf(&b, "- Supported states without a state outline: **%d**\n\n", len(summary.MissingStateOutlin))

	b.WriteString("## Supported states\n\n")
	b.WriteString("| State | BOL LGAs | With polygon | Missing |\n|---|---:|---:|---:|\n")
	for _, state := range summary.SupportedStates {
		total := stateTotal[state.Name]
		withPolygon := statePolygonCount[state.Name]
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", state.Name, total, withPolygon, total-withPolygon)
	}
	if len(summary.MissingStateOutlin) > 0 {
		fmt.Fprintf(&b, "\nSupported states without an ADM1 outline (points there cannot resolve): %s\n", strings.Join(summary.MissingStateOutlin, ", "))
	}
	b.WriteString("\n")

	// Abia is the first launch state. Show every Abia LGA and its polygon state.
	abiaRows := make([]adminRow, 0)
	for _, row := range summary.AdminRows {
		if strings.EqualFold(row.StateName, "Abia") {
			abiaRows = append(abiaRows, row)
		}
	}
	b.WriteString("## Abia LGAs\n\n")
	if len(abiaRows) == 0 {
		b.WriteString("Abia is not a supported state in this run.\n\n")
	} else {
		b.WriteString("| LGA | Zone ID | Polygon imported | Official source name |\n|---|---|---|---|\n")
		for _, row := range abiaRows {
			polygon := "no"
			if row.HasShape {
				polygon = "yes"
			}
			official := row.Official
			if official == "" {
				official = "—"
			}
			fmt.Fprintf(&b, "| %s | `%s` | %s | %s |\n", row.LGA, row.GeoZoneID, polygon, official)
		}
		b.WriteString("\n")
	}

	b.WriteString("## BOL LGAs without a polygon\n\n")
	if len(summary.Missing) == 0 {
		b.WriteString("None in supported states.\n\n")
	} else {
		b.WriteString("These LGAs will return `unresolved` (boundary gap) or fall back to pin/manual until a polygon is supplied.\n\n")
		b.WriteString("| State | LGA | Zone ID |\n|---|---|---|\n")
		for _, target := range summary.Missing {
			fmt.Fprintf(&b, "| %s | %s | `%s` |\n", target.StateName, target.LGA, target.GeoZoneID)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Unmatched external LGA features\n\n")
	if len(summary.Unmatched) == 0 {
		b.WriteString("None in supported states.\n\n")
	} else {
		b.WriteString("These features were not matched by state + normalized name + explicit alias. They are reported, not guessed.\n\n")
		b.WriteString("| State | External LGA name | Code |\n|---|---|---|\n")
		for _, feature := range summary.Unmatched {
			state := feature.StateName
			if state == "" {
				state = "—"
			}
			fmt.Fprintf(&b, "| %s | %s | %s |\n", state, feature.LGAName, feature.OfficialCode)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Neighbourhoods\n\n")
	if len(summary.Neighbourhoods) == 0 {
		b.WriteString("No neighbourhood zones exist.\n\n")
	} else {
		b.WriteString("| State | LGA | Neighbourhood | Provider service zones | Shape | Radius (m) |\n|---|---|---|---:|---|---:|\n")
		for _, row := range summary.Neighbourhoods {
			shape := row.ShapeKind
			if shape == "" {
				shape = "missing"
			} else {
				shape = row.Source
			}
			radius := "—"
			if row.RadiusM != nil {
				radius = fmt.Sprintf("%d", *row.RadiusM)
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %d | %s | %s |\n", row.StateName, row.LGA, row.Name, row.ProviderUses, shape, radius)
		}
		b.WriteString("\n")
		missingUsed := make([]neighbourhoodRow, 0)
		for _, row := range summary.Neighbourhoods {
			if row.ShapeKind == "" && row.ProviderUses > 0 {
				missingUsed = append(missingUsed, row)
			}
		}
		sort.SliceStable(missingUsed, func(i, j int) bool {
			if missingUsed[i].StateName != missingUsed[j].StateName {
				return missingUsed[i].StateName < missingUsed[j].StateName
			}
			return missingUsed[i].Name < missingUsed[j].Name
		})
		if len(missingUsed) > 0 {
			b.WriteString("Neighbourhoods used by at least one provider service zone but missing a shape: ")
			names := make([]string, 0, len(missingUsed))
			for _, row := range missingUsed {
				names = append(names, fmt.Sprintf("%s (%s, %s)", row.Name, row.LGA, row.StateName))
			}
			b.WriteString(strings.Join(names, "; ") + ".\n\n")
		}
	}

	b.WriteString("## Notes\n\n")
	b.WriteString("- Only LGAs in supported states are imported. Run `geoimport` again when a new state gets its first active listed provider route.\n")
	b.WriteString("- A point outside every supported-state polygon is `unsupported`. A point inside a supported state but outside every imported LGA polygon is `unresolved` with a boundary-gap flag.\n")
	b.WriteString("- Neighbourhood shapes are BOL-maintained. Missing shapes do not block LGA resolution; the pin resolves to the LGA only until a polygon or point+radius shape is approved.\n")
	b.WriteString("- LGAs in supported states with no polygon remain visible here; the UI falls back to pin/manual for them.\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func shortChecksum(sum string) string {
	if len(sum) <= 16 {
		return sum
	}
	return sum[:16] + "…"
}
