package geo

import (
	"encoding/json"
	"fmt"
	"math"
)

const earthRadiusMeters = 6371008.8

// Point is a WGS84 coordinate. GeoJSON stores longitude first; Point keeps
// named fields so callers cannot mix the order.
type Point struct {
	Lat float64
	Lng float64
}

// Ring is a closed linear ring of points.
type Ring []Point

// Polygon is an outer ring followed by optional hole rings.
type Polygon []Ring

// MultiPolygon is a list of polygons. It is the only geometry shape the
// resolver accepts; single Polygons are normalized into a one-element list.
type MultiPolygon []Polygon

// BBox is a latitude/longitude bounding box.
type BBox struct {
	MinLat float64
	MinLng float64
	MaxLat float64
	MaxLng float64
}

// ParseGeometry reads a GeoJSON geometry object of type Polygon or
// MultiPolygon and normalizes it to MultiPolygon coordinates.
func ParseGeometry(raw []byte) (MultiPolygon, BBox, error) {
	var geometry struct {
		Type        string          `json:"type"`
		Coordinates json.RawMessage `json:"coordinates"`
	}
	if err := json.Unmarshal(raw, &geometry); err != nil {
		return nil, BBox{}, fmt.Errorf("geo: parse geometry: %w", err)
	}
	var mp MultiPolygon
	switch geometry.Type {
	case "Polygon":
		var polygon [][][]float64
		if err := json.Unmarshal(geometry.Coordinates, &polygon); err != nil {
			return nil, BBox{}, fmt.Errorf("geo: parse polygon: %w", err)
		}
		mp = MultiPolygon{parsePolygon(polygon)}
	case "MultiPolygon":
		var multi [][][][]float64
		if err := json.Unmarshal(geometry.Coordinates, &multi); err != nil {
			return nil, BBox{}, fmt.Errorf("geo: parse multipolygon: %w", err)
		}
		mp = make(MultiPolygon, 0, len(multi))
		for _, polygon := range multi {
			mp = append(mp, parsePolygon(polygon))
		}
	default:
		return nil, BBox{}, fmt.Errorf("geo: unsupported geometry type %q", geometry.Type)
	}
	if len(mp) == 0 {
		return nil, BBox{}, fmt.Errorf("geo: geometry has no polygons")
	}
	bbox, ok := mp.BBox()
	if !ok {
		return nil, BBox{}, fmt.Errorf("geo: geometry has no points")
	}
	return mp, bbox, nil
}

// ParseGeoJSONFeatureGeometry reads the geometry object from a GeoJSON Feature.
func ParseGeoJSONFeatureGeometry(raw []byte) (MultiPolygon, BBox, error) {
	var feature struct {
		Geometry json.RawMessage `json:"geometry"`
	}
	if err := json.Unmarshal(raw, &feature); err != nil {
		return nil, BBox{}, fmt.Errorf("geo: parse feature: %w", err)
	}
	if len(feature.Geometry) == 0 || string(feature.Geometry) == "null" {
		return nil, BBox{}, fmt.Errorf("geo: feature has no geometry")
	}
	return ParseGeometry(feature.Geometry)
}

func parsePolygon(coords [][][]float64) Polygon {
	polygon := make(Polygon, 0, len(coords))
	for _, ring := range coords {
		points := make(Ring, 0, len(ring))
		for _, pair := range ring {
			if len(pair) < 2 {
				continue
			}
			// GeoJSON order is [longitude, latitude].
			points = append(points, Point{Lat: pair[1], Lng: pair[0]})
		}
		if len(points) > 0 {
			polygon = append(polygon, points)
		}
	}
	return polygon
}

// BBox calculates the bounding box over all points.
func (mp MultiPolygon) BBox() (BBox, bool) {
	first := true
	var box BBox
	for _, polygon := range mp {
		for _, ring := range polygon {
			for _, point := range ring {
				if first {
					box = BBox{MinLat: point.Lat, MaxLat: point.Lat, MinLng: point.Lng, MaxLng: point.Lng}
					first = false
					continue
				}
				box.MinLat = math.Min(box.MinLat, point.Lat)
				box.MaxLat = math.Max(box.MaxLat, point.Lat)
				box.MinLng = math.Min(box.MinLng, point.Lng)
				box.MaxLng = math.Max(box.MaxLng, point.Lng)
			}
		}
	}
	return box, !first
}

// Contains reports whether the point is inside the multipolygon. A point on a
// ring boundary counts as inside; the edge-distance check still marks it
// ambiguous when it is near an edge.
func (mp MultiPolygon) Contains(lat, lng float64) bool {
	for _, polygon := range mp {
		if len(polygon) == 0 || len(polygon[0]) < 3 {
			continue
		}
		if !pointInRing(lat, lng, polygon[0]) {
			continue
		}
		inHole := false
		for _, hole := range polygon[1:] {
			if pointInRing(lat, lng, hole) && !pointOnRing(lat, lng, hole) {
				inHole = true
				break
			}
		}
		if !inHole {
			return true
		}
	}
	return false
}

// DistanceToEdgeMeters returns the distance from the point to the nearest ring
// edge in metres, using a local projection around the point.
func (mp MultiPolygon) DistanceToEdgeMeters(lat, lng float64) float64 {
	best := math.Inf(1)
	for _, polygon := range mp {
		for _, ring := range polygon {
			for i := 0; i < len(ring); i++ {
				a := ring[i]
				b := ring[(i+1)%len(ring)]
				distance := pointSegmentMeters(lat, lng, a, b)
				if distance < best {
					best = distance
				}
			}
		}
	}
	return best
}

// HaversineMeters is the great-circle distance between two points.
func HaversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dPhi := (lat2 - lat1) * math.Pi / 180
	dLambda := (lng2 - lng1) * math.Pi / 180
	sinPhi := math.Sin(dPhi / 2)
	sinLambda := math.Sin(dLambda / 2)
	a := sinPhi*sinPhi + math.Cos(phi1)*math.Cos(phi2)*sinLambda*sinLambda
	return 2 * earthRadiusMeters * math.Asin(math.Min(1, math.Sqrt(a)))
}

func pointSegmentMeters(lat, lng float64, a, b Point) float64 {
	cosLat := math.Cos(lat * math.Pi / 180)
	toXY := func(p Point) (float64, float64) {
		x := (p.Lng - lng) * math.Pi / 180 * cosLat * earthRadiusMeters
		y := (p.Lat - lat) * math.Pi / 180 * earthRadiusMeters
		return x, y
	}
	ax, ay := toXY(a)
	bx, by := toXY(b)
	dx, dy := bx-ax, by-ay
	lengthSq := dx*dx + dy*dy
	t := 0.0
	if lengthSq > 0 {
		t = math.Max(0, math.Min(1, -(ax*dx+ay*dy)/lengthSq))
	}
	px := ax + t*dx
	py := ay + t*dy
	return math.Hypot(px, py)
}

func pointInRing(lat, lng float64, ring Ring) bool {
	inside := false
	for i, j := 0, len(ring)-1; i < len(ring); j, i = i, i+1 {
		pi, pj := ring[i], ring[j]
		if pointOnSegment(lat, lng, pi, pj) {
			return true
		}
		intersects := (pi.Lat > lat) != (pj.Lat > lat)
		if intersects {
			x := (pj.Lng-pi.Lng)*(lat-pi.Lat)/(pj.Lat-pi.Lat) + pi.Lng
			if lng < x {
				inside = !inside
			}
		}
	}
	return inside
}

func pointOnRing(lat, lng float64, ring Ring) bool {
	for i := 0; i < len(ring); i++ {
		if pointOnSegment(lat, lng, ring[i], ring[(i+1)%len(ring)]) {
			return true
		}
	}
	return false
}

func pointOnSegment(lat, lng float64, a, b Point) bool {
	const epsilon = 1e-12
	lengthSq := (b.Lng-a.Lng)*(b.Lng-a.Lng) + (b.Lat-a.Lat)*(b.Lat-a.Lat)
	if lengthSq <= epsilon {
		// A closed ring repeats its first point, which creates a zero-length
		// segment. It matches only a point at the same coordinates.
		return math.Abs(lat-a.Lat) <= epsilon && math.Abs(lng-a.Lng) <= epsilon
	}
	cross := (lng-a.Lng)*(b.Lat-a.Lat) - (lat-a.Lat)*(b.Lng-a.Lng)
	if math.Abs(cross) > epsilon {
		return false
	}
	dot := (lng-a.Lng)*(b.Lng-a.Lng) + (lat-a.Lat)*(b.Lat-a.Lat)
	if dot < -epsilon {
		return false
	}
	return dot <= lengthSq+epsilon
}

// Contains reports whether the point is inside the box.
func (b BBox) Contains(lat, lng float64) bool {
	return lat >= b.MinLat && lat <= b.MaxLat && lng >= b.MinLng && lng <= b.MaxLng
}
