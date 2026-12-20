package model

type Preferences struct {
	Data map[string]any `json:"data"`
}

func preferencesDeclarations() []declaration {
	return []declaration{
		typeOf(Preferences{}),
	}
}
