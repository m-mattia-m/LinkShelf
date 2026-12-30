// Package analytics talks to what analytics need outside the database.
package analytics

import (
	"net"

	"github.com/oschwald/maxminddb-golang"
)

// GeoIP looks up countries in a MaxMind format database (GeoLite2 or DB-IP).
type GeoIP struct {
	reader *maxminddb.Reader
}

func OpenGeoIP(path string) (*GeoIP, error) {
	reader, err := maxminddb.Open(path)
	if err != nil {
		return nil, err
	}
	return &GeoIP{reader: reader}, nil
}

// Country returns the two letter code of the address, "" if unknown.
func (g *GeoIP) Country(ip string) string {
	parsed := net.ParseIP(ip)
	if g == nil || parsed == nil {
		return ""
	}
	var record struct {
		Country struct {
			IsoCode string `maxminddb:"iso_code"`
		} `maxminddb:"country"`
	}
	if err := g.reader.Lookup(parsed, &record); err != nil {
		return ""
	}
	return record.Country.IsoCode
}
