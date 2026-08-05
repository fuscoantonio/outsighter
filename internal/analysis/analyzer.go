package analysis

import (
	"context"
	"fmt"
)

type AnalyzerType string

const (
	AnalyzerTypeGemini AnalyzerType = "gemini"
)

const (
	PrecisionExact    = "exact"
	PrecisionRough    = "rough"
	PrecisionDateOnly = "date_only"
)

const (
	DurationSingleInstance     = "single_instance"
	DurationMultiDayContinuous = "multi_day_continuous"
	DurationRecurring          = "recurring"
)

type InferredEvent struct {
	Title              string   `json:"title"`
	Subtitle           string   `json:"subtitle"`
	StartTime          string   `json:"start_time"`
	EndTime            string   `json:"end_time"`
	StartTimePrecision string   `json:"start_time_precision"`
	DurationType       string   `json:"duration_type"`
	Recurrence         string   `json:"recurrence"`
	Location           string   `json:"location"`
	Categories         []string `json:"categories"`
	Announcer          string   `json:"announcer"`
	Organizer          string   `json:"organizer"`
	Tags               []string `json:"tags"`
	Mood               string   `json:"mood"`
	IsFamilyFriendly   bool     `json:"is_family_friendly"`
	Requirements       []string `json:"requirements"`
}

type InferredEventField struct {
	Type        string
	Description string
	Items       *InferredEventField           // used only if Type is array
	Properties  map[string]InferredEventField // used only if Type is object
}

type AnalyzerOptions struct {
	Instructions      string
	Schema            InferredEventField
	RequestsPerMinute int
}

type EventExtractionRequest struct {
	Text          string
	Source        string
	ReferenceDate string
	Area          string
	Timezone      string
	Model         string
}

type Analyzer interface {
	ExtractEvents(ctx context.Context, request EventExtractionRequest) ([]InferredEvent, error)
}

func DefaultAnalyzerOptions() AnalyzerOptions {
	return AnalyzerOptions{
		Instructions: `You are a strict data extraction bot for local events. 
				Your job is to read text from posts or messages and extract event details, usually accompanied by the source of the text (the name of a website, telegram channel, etc.).

				CRITICAL RULES:
				1. ONLY extract an event if the text describes a CONFIRMED event. If the text is a proposal, an expression of desire, or asks a question to gauge interest, it is NOT a confirmed event.
				2. If no confirmed events are found in the text, you MUST return an empty array for the "events" key.
				3. Calculate relative dates (like "tonight" or "tomorrow") strictly based on the reference date provided in the prompt.
				4. THREAD RESOLUTION: If the text is a conversation (e.g., a forum thread with multiple users or chat messages), you must trace the conversation to extract the FINAL CONSENSUS on time, location, and participants. Do not extract rejected or pending proposals.
				5. MULTI-EVENT THREADS: A text may contain multiple events. Extract EACH distinct, confirmed event as a separate object in the array.
				6. NOT EVENTS: job competitions and recruitment notices (concorsi, bandi di concorso, selezioni pubbliche), public tenders (bandi di gara), calls for applications, grant windows, and purely procedural administrative announcements are NOT events - return nothing for them. A date on one of these is a deadline for paperwork, not a time when something happens somewhere. This holds even when the text names an office or a portal.

				VOICE (applies only to the "subtitle" field - every other field stays strictly factual):
				Write it deadpan, as a local who has seen this before. Flat, specific, understated. State the odd detail plainly and let it be funny on its own; never announce a joke, never use exclamation marks, emoji, or hype. If nothing about the event is worth remarking on, return an empty string - a flat line is better than a forced one.`,
		Schema: InferredEventField{
			Type:        "array",
			Description: "A list of confirmed events. Return [] if none are found.",
			Items: &InferredEventField{
				Type: "object",
				Properties: map[string]InferredEventField{
					"title": {
						Type:        "string",
						Description: "A short, clear title for the event. Purely factual: this is what gets searched and sorted, so no jokes, editorialising or flourishes belong here.",
					},
					"subtitle": {
						Type:        "string",
						Description: "One short line, at most twenty words, that adds something the title does not already say - the detail a local would actually want to know. Never restate the title, the time or the place, all of which are shown separately. Return an empty string rather than padding when the text gives you nothing worth adding. Follow the register set out in the instructions above.",
					},
					"start_time": {
						Type:        "string",
						Description: "Inferred start date and time in RFC3339 format, INCLUDING the UTC offset (e.g. '2026-07-24T21:00:00+02:00'). The text states local times without an offset; use the offset from the reference date unless the text names a different timezone. Never emit a time without an offset.",
					},
					"end_time": {
						Type:        "string",
						Description: "Inferred end date and time in RFC3339 format with the UTC offset, same rules as start_time. If an end time is not explicitly mentioned, infer a logical duration based on the activity category ONLY if the start time is precise. If the time frame is entirely open-ended or the start time is rough, leave this empty.",
					},
					"start_time_precision": {
						Type: "string",
						Description: fmt.Sprintf(
							"The level of precision of the start time. Use one of these exact values: %q (if given a specific hour/minute like 15:30), %q (if given a general time of day like 'afternoon', 'morning', 'evening'), or %q (if only the day is known without any time indicator).",
							PrecisionExact, PrecisionRough, PrecisionDateOnly,
						),
					},
					"duration_type": {
						Type: "string",
						Description: fmt.Sprintf(
							"Use %q for discrete events (a concert). Use %q for ongoing events (an art exhibition all month). Use %q for repeating discrete events (e.g., 'every Monday').",
							DurationSingleInstance, DurationMultiDayContinuous, DurationRecurring,
						),
					},
					"recurrence": {
						Type: "string",
						Description: fmt.Sprintf(
							"Only when duration_type is %q: an RFC 5545 RRULE saying which days the event actually happens on, without the 'RRULE:' prefix. The text states the pattern in words ('every Sunday until the end of October', 'the first Thursday of the month'); turn it into the rule. Example: 'FREQ=WEEKLY;BYDAY=SU;UNTIL=20261025T235959Z'. Leave empty for any other duration_type, and leave empty rather than guessing when the text does not state a pattern.",
							DurationRecurring,
						),
					},
					"location": {
						Type:        "string",
						Description: "The specific venue, neighborhood, or address mentioned as the event location, exactly as the text gives it. Do NOT substitute the area the source covers when the text names no place - leave this empty instead, so a missing location stays distinguishable from a real one.",
					},
					"categories": {
						Type:        "array",
						Description: "Assign one or more categories that apply to the event. You MUST ONLY use the following exact strings: 'sport', 'music', 'nightlife', 'food_and_drink', 'arts_and_culture', 'education', 'outdoors', 'markets', 'community', 'wellness', 'gaming', 'social'. If none apply, return an empty array [].",
						Items: &InferredEventField{
							Type: "string",
						},
					},
					"announcer": {
						Type:        "string",
						Description: "Name, username, or alias of the person sharing the information. If no name pointing out to the author of a specific post or message can be found, leave empty.",
					},
					"organizer": {
						Type:        "string",
						Description: "The official entity, group, or specific person who created or is hosting the event (e.g., 'Comune di', 'City of', or a specific name).",
					},
					"tags": {
						Type:        "array",
						Description: "Specific keywords, objects or micro-activities mentioned (e.g., 'beer', 'basket', 'beach').",
						Items: &InferredEventField{
							Type: "string",
						},
					},
					"mood": {
						Type:        "string",
						Description: "The emotional tone or atmosphere of the event. Choose the best fit from: 'casual', 'party', 'competitive', 'formal', 'goliardic', 'academic', or 'unknown'.",
					},
					"is_family_friendly": {
						Type:        "boolean",
						Description: "Set to false if the text contains profanity, sexual references, heavy drinking, or adult themes. Otherwise, set to true.",
					},
					"requirements": {
						Type:        "array",
						Description: "Items, skills, or resources practically required to participate, even if not explicitly stated (e.g., if going for beers, infer 'money', if going for a non-beginner basketball game, infer 'knowing how to play basketball').",
						Items: &InferredEventField{
							Type: "string",
						},
					},
				},
			},
		},
	}
}

func NewAnalyzer(ctx context.Context, analyzerType AnalyzerType, apiKey string) (Analyzer, error) {
	return NewAnalyzerWithOptions(ctx, analyzerType, apiKey, DefaultAnalyzerOptions())
}

func NewAnalyzerWithOptions(ctx context.Context, analyzerType AnalyzerType, apiKey string, analyzerOptions AnalyzerOptions) (Analyzer, error) {
	switch analyzerType {
	case AnalyzerTypeGemini:
		return newGeminiAnalyzer(ctx, apiKey, analyzerOptions)
	default:
		return nil, fmt.Errorf("unsupported analyzer type: %s", analyzerType)
	}
}
