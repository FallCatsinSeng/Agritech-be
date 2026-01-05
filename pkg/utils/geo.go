package utils

import (
	"math"
)

// Haversine calculates the distance between two points on earth (in kilometers)
func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371.0 // Earth radius in kilometers

	// Convert to radians
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLon := (lon2 - lon1) * math.Pi / 180

	// Haversine formula
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLon/2)*math.Sin(deltaLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

// CalculateBearing calculates the bearing (direction) from point 1 to point 2
func CalculateBearing(lat1, lon1, lat2, lon2 float64) float64 {
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLon := (lon2 - lon1) * math.Pi / 180

	x := math.Sin(deltaLon) * math.Cos(lat2Rad)
	y := math.Cos(lat1Rad)*math.Sin(lat2Rad) -
		math.Sin(lat1Rad)*math.Cos(lat2Rad)*math.Cos(deltaLon)

	bearing := math.Atan2(x, y)
	bearingDegrees := bearing * 180 / math.Pi

	// Normalize to 0-360
	return math.Mod(bearingDegrees+360, 360)
}

// IsRouteSimilar checks if two routes are similar enough to pool
// Returns true if route2 is "on the way" of route1
func IsRouteSimilar(origin1Lat, origin1Lon, dest1Lat, dest1Lon,
	origin2Lat, origin2Lon, dest2Lat, dest2Lon float64, tolerancePercent float64) bool {

	// Calculate direct distance for route 1
	directDistance1 := Haversine(origin1Lat, origin1Lon, dest1Lat, dest1Lon)

	// Calculate combined distance if we pool:
	// Origin1 -> Origin2 -> Dest2 -> Dest1
	distance12 := Haversine(origin1Lat, origin1Lon, origin2Lat, origin2Lon)
	distance23 := Haversine(origin2Lat, origin2Lon, dest2Lat, dest2Lon)
	distance34 := Haversine(dest2Lat, dest2Lon, dest1Lat, dest1Lon)
	combinedDistance := distance12 + distance23 + distance34

	// Calculate detour percentage
	detour := ((combinedDistance - directDistance1) / directDistance1) * 100

	// If detour is within tolerance, routes can be pooled
	return detour <= tolerancePercent
}
