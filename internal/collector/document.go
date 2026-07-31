package collector

type Document struct {
	Collector     string `json:"collector"`
	ExternalID    string `json:"external_id"`
	ContentHash   string `json:"content_hash"`
	Kind          string `json:"kind"`
	Source        string `json:"source"`
	SourceURL     string `json:"source_url"`
	ReferenceDate string `json:"reference_date"`
	Text          string `json:"text"`
	Scope         Scope  `json:"scope"`
}
