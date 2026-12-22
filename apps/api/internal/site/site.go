package site

type SearchKind struct {
	Key             string  `json:"key"`
	Label           string  `json:"label"`
	Searchable      bool    `json:"searchable"`
	ExclusionReason *string `json:"exclusionReason"`
}

func SearchableKinds() []SearchKind {
	return []SearchKind{
		{Key: "codex_entry", Label: "Codex entries", Searchable: true},
		{Key: "rule", Label: "Rules", Searchable: true},
		{Key: "summary", Label: "Summaries", Searchable: true},
		{Key: "quest_brief", Label: "Quest briefs", Searchable: true},
		{Key: "community", Label: "Community", Searchable: true},
		{Key: "member", Label: "Members", Searchable: true},
	}
}
