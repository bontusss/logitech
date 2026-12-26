package geo

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// BoundaryFeature is one feature parsed from an external boundary file.
type BoundaryFeature struct {
	StateName    string
	LGAName      string
	OfficialCode string
	GeometryJSON string
	Geometry     MultiPolygon
	BBox         BBox
	Source       string
}

// MatchTarget is an existing BOL LGA row that a feature can map to.
type MatchTarget struct {
	StateID   uuid.UUID
	StateName string
	StateCode string
	GeoZoneID uuid.UUID
	LGA       string
	Name      string
}

// LGAMatch is one external feature matched to a BOL LGA.
type LGAMatch struct {
	Feature BoundaryFeature
	Target  MatchTarget
}

// LGAMatchResult lists matches, unmatched external features and BOL LGAs that
// have no feature.
type LGAMatchResult struct {
	Matches   []LGAMatch
	Unmatched []BoundaryFeature
	Missing   []MatchTarget
}

// ParseBoundaryFile reads either an OCHA/HDX feature collection (features have
// adm1_name / adm2_name) or a geoBoundaries collection (shapeName only).
// level is 0 for country, 1 for state and 2 for LGA.
func ParseBoundaryFile(path string, level int) ([]BoundaryFeature, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var collection struct {
		Features []struct {
			Properties map[string]any  `json:"properties"`
			Geometry   json.RawMessage `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(raw, &collection); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	features := make([]BoundaryFeature, 0, len(collection.Features))
	for i, item := range collection.Features {
		geometry, bbox, parseErr := ParseGeometry(item.Geometry)
		if parseErr != nil {
			return nil, fmt.Errorf("%s feature %d: %w", path, i, parseErr)
		}
		feature := BoundaryFeature{
			GeometryJSON: string(item.Geometry),
			Geometry:     geometry,
			BBox:         bbox,
		}
		props := item.Properties
		switch level {
		case 0:
			feature.LGAName = firstString(props, "adm0_name", "shapeName")
			feature.OfficialCode = firstString(props, "adm0_pcode", "shapeID")
		case 1:
			feature.StateName = firstString(props, "adm1_name", "shapeName")
			feature.OfficialCode = firstString(props, "adm1_pcode", "shapeID")
		case 2:
			feature.StateName = firstString(props, "adm1_name")
			feature.LGAName = firstString(props, "adm2_name", "shapeName")
			feature.OfficialCode = firstString(props, "adm2_pcode", "shapeID")
		default:
			return nil, fmt.Errorf("unsupported boundary level %d", level)
		}
		if feature.LGAName == "" && feature.StateName == "" {
			return nil, fmt.Errorf("%s feature %d has no name", path, i)
		}
		features = append(features, feature)
	}
	return features, nil
}

// AssignStatesFromOutlines fills StateName for features that lack a parent
// state (for example geoBoundaries ADM2). It checks the bbox centre, then the
// first ring point, against the supplied state outlines.
func AssignStatesFromOutlines(features []BoundaryFeature, states []BoundaryFeature) {
	for i := range features {
		if features[i].StateName != "" {
			continue
		}
		lat := (features[i].BBox.MinLat + features[i].BBox.MaxLat) / 2
		lng := (features[i].BBox.MinLng + features[i].BBox.MaxLng) / 2
		matches := statesContaining(states, lat, lng)
		if len(matches) != 1 {
			// Fall back to the first outer-ring point, which often sits inside
			// a concave LGA even when the bbox centre does not.
			matches = nil
			if len(features[i].Geometry) > 0 && len(features[i].Geometry[0]) > 0 && len(features[i].Geometry[0][0]) > 0 {
				first := features[i].Geometry[0][0][0]
				matches = statesContaining(states, first.Lat, first.Lng)
			}
		}
		if len(matches) == 1 {
			features[i].StateName = matches[0].StateName
		}
	}
}

func statesContaining(states []BoundaryFeature, lat, lng float64) []BoundaryFeature {
	matches := make([]BoundaryFeature, 0, 1)
	for _, state := range states {
		if state.BBox.Contains(lat, lng) && state.Geometry.Contains(lat, lng) {
			matches = append(matches, state)
		}
	}
	return matches
}

// StateNameAliases maps external state spellings to BOL geo_states names.
var StateNameAliases = map[string]string{
	"federal capital territory": "FCT",
	"fct":                       "FCT",
}

// LGANameAliases maps a normalized BOL state and external LGA spelling to the
// BOL geo_zones LGA value. These are explicit, reviewed pairings. Unlisted
// spellings are never matched by fuzzy score.
var LGANameAliases = map[string]map[string]string{
	"abia": {
		"isiukwuato":    "Isuikwuato",
		"osisioma ngwa": "Osisioma",
	},
	"adamawa": {
		"fufore":  "Fufure",
		"girei":   "Grie",
		"guyuk":   "Gayuk",
		"lamurde": "Larmurde",
	},
	"bayelsa": {
		"yenegoa": "Yenagoa",
	},
	"cross river": {
		"bekwara": "Bekwarra",
		"yakurr":  "Yakuur",
	},
	"ekiti": {
		"aiyekire gbonyin": "Gbonyin",
		"ilejemeji":        "Ilejemeje",
	},
	"fct": {
		"abuja municipal": "Municipal Area Council",
	},
	"gombe": {
		"shomgom": "Shongom",
	},
	"jigawa": {
		"birni kudu":   "Birnin Kudu",
		"kiri kasamma": "Kiri Kasama",
	},
	"kaduna": {
		"markafi":     "Makarfi",
		"zango kataf": "Zangon Kataf",
	},
	"kano": {
		"garum mallam": "Garun Mallam",
	},
	"kogi": {
		"olamabolo": "Olamaboro",
	},
	"kwara": {
		"ekiti": "Ekiti Kwara State",
	},
	"lagos": {
		"ifako ijaye": "Ifako-Ijaiye",
		"surulere":    "Surulere Lagos State",
	},
	"nasarawa": {
		"nasarawa eggon": "Nasarawa Egon",
	},
	"niger": {
		"muya": "Moya",
	},
	"osun": {
		"aiyedade":       "Aiyedaade",
		"atakumosa east": "Atakunmosa East",
		"atakumosa west": "Atakunmosa West",
		"ilesha east":    "Ilesa East",
		"ilesha west":    "Ilesa West",
	},
	"oyo": {
		"atigbo":   "Atisbo",
		"oyo west": "Oyo",
		"surulere": "Surulere Oyo State",
	},
	"plateau": {
		"barikin ladi": "Barkin Ladi",
	},
	"rivers": {
		"emohua":     "Emuoha",
		"obia akpor": "Obio/Akpor",
		"omumma":     "Omuma",
	},
	"taraba": {
		"kurmi": "Kumi",
	},
	"yobe": {
		"tarmua": "Tarmuwa",
	},
	"zamfara": {
		"birnin magaji": "Birnin Magaji/Kiyaw",
	},
}

// NormalizeBoundaryName is the single normalization used for import matching.
func NormalizeBoundaryName(value string) string {
	return normalizeName(value)
}

// MatchLGAs maps external LGA features to BOL LGA targets by state and name.
// A feature with no state name is matched only when exactly one target has
// that LGA name. Anything else is reported as unmatched.
func MatchLGAs(features []BoundaryFeature, targets []MatchTarget) LGAMatchResult {
	stateTargets := make(map[string][]MatchTarget)
	lgaByState := make(map[string]map[string]MatchTarget)
	lgaByName := make(map[string][]MatchTarget)
	for _, target := range targets {
		stateKey := normalizeName(target.StateName)
		stateTargets[stateKey] = append(stateTargets[stateKey], target)
		if lgaByState[stateKey] == nil {
			lgaByState[stateKey] = make(map[string]MatchTarget)
		}
		for _, key := range []string{normalizeName(target.LGA), normalizeName(target.Name)} {
			if key != "" {
				lgaByState[stateKey][key] = target
			}
		}
		lgaByName[normalizeName(target.LGA)] = append(lgaByName[normalizeName(target.LGA)], target)
		lgaByName[normalizeName(target.Name)] = append(lgaByName[normalizeName(target.Name)], target)
	}

	matchedTarget := make(map[uuid.UUID]bool)
	result := LGAMatchResult{}
	for _, feature := range features {
		stateKey := normalizeStateName(feature.StateName)
		if feature.StateName == "" {
			candidates := dedupeTargets(lgaByName[normalizeName(feature.LGAName)])
			if len(candidates) == 1 && !matchedTarget[candidates[0].GeoZoneID] {
				result.Matches = append(result.Matches, LGAMatch{Feature: feature, Target: candidates[0]})
				matchedTarget[candidates[0].GeoZoneID] = true
				continue
			}
			result.Unmatched = append(result.Unmatched, feature)
			continue
		}
		stateLGAs, ok := lgaByState[stateKey]
		if !ok {
			// External feature is in a state we do not import. Not an error.
			continue
		}
		lookup := normalizeName(feature.LGAName)
		if alias, exists := LGANameAliases[stateKey][lookup]; exists {
			lookup = normalizeName(alias)
		}
		target, ok := stateLGAs[lookup]
		if !ok || matchedTarget[target.GeoZoneID] {
			result.Unmatched = append(result.Unmatched, feature)
			continue
		}
		result.Matches = append(result.Matches, LGAMatch{Feature: feature, Target: target})
		matchedTarget[target.GeoZoneID] = true
	}

	for _, target := range targets {
		if !matchedTarget[target.GeoZoneID] {
			result.Missing = append(result.Missing, target)
		}
	}
	sort.SliceStable(result.Matches, func(i, j int) bool {
		if result.Matches[i].Target.StateName != result.Matches[j].Target.StateName {
			return result.Matches[i].Target.StateName < result.Matches[j].Target.StateName
		}
		return result.Matches[i].Target.LGA < result.Matches[j].Target.LGA
	})
	return result
}

func dedupeTargets(values []MatchTarget) []MatchTarget {
	seen := make(map[uuid.UUID]bool)
	out := make([]MatchTarget, 0, len(values))
	for _, value := range values {
		if seen[value.GeoZoneID] {
			continue
		}
		seen[value.GeoZoneID] = true
		out = append(out, value)
	}
	return out
}

func normalizeStateName(value string) string {
	normalized := normalizeName(value)
	if alias, ok := StateNameAliases[normalized]; ok {
		return normalizeName(alias)
	}
	return normalized
}

func firstString(props map[string]any, keys ...string) string {
	for _, key := range keys {
		value, ok := props[key]
		if !ok || value == nil {
			continue
		}
		if text, ok := value.(string); ok {
			if trimmed := strings.TrimSpace(text); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}
