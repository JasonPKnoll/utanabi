package grammar

import "github.com/JasonPKnoll/utanabi/internal/dictionary"

// BuiltIn returns the grammar list built into the app (dictionary.Grammar), as the guide's points. It needs no
// dictionary.db.
func BuiltIn() ([]Point, error) {
	list, err := dictionary.Grammar()
	if err != nil {
		return nil, err
	}
	points := make([]Point, len(list))
	for i, g := range list {
		points[i] = Point{ID: g.ID, Kind: string(g.Kind), Pattern: g.Pattern, Title: g.Title, Meaning: g.Meaning,
			Explanation: g.Explanation, Formation: g.Formation, StandardID: g.StandardID}
	}
	return points, nil
}
