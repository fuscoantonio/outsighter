package event

type InferredEvent struct {
	Title              string   `json:"title"`
	StartTime          string   `json:"start_time"`
	EndTime            string   `json:"end_time"`
	StartTimePrecision string   `json:"start_time_precision"`
	DurationType       string   `json:"duration_type"`
	Location           string   `json:"location"`
	Categories         []string `json:"categories"`
	Announcer          string   `json:"announcer"`
	Organizer          string   `json:"organizer"`
	Participants       []string `json:"participants"`
	MinHeadCount       *int     `json:"min_headcount"`
	MaxHeadCount       *int     `json:"max_headcount"`
	Tags               []string `json:"tags"`
	InviteStatus       string   `json:"invite_status"`
	Vibe               string   `json:"vibe"`
	IsFamilyFriendly   bool     `json:"is_family_friendly"`
	Requirements       []string `json:"requirements"`
}
