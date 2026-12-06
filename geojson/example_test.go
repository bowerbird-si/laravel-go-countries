package geojson_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-countries/geojson"
)

// The quick start of the geojson package: the README and the guide show it, and CI runs it.
func Example() {
	nl, err := geojson.Lookup("NL")
	if err != nil {
		log.Fatal(err)
	}
	var collection struct {
		Type     string `json:"type"`
		Features []struct {
			Geometry struct {
				Type string `json:"type"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(nl, &collection); err != nil {
		log.Fatal(err)
	}
	fmt.Println(bytes.HasPrefix(nl, []byte(`{"type":"FeatureCollection"`)), len(collection.Features), collection.Features[0].Geometry.Type)
	// Output:
	// true 1 MultiPolygon
}
