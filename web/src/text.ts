import type { CategoryId, Mood } from './domain/event'
import type { EventGroupId } from './domain/time'

export const TEXT = {
	app: {
		name: "What's happening",
		scope: 'Trieste',
		tagline: 'Everything the town admitted to, in public, on the record.',
		liveCount: (count: number) => `${count} under way`,
	},

	search: {
		placeholder: 'Search titles, places, organisers…',
	},

	filters: {
		clear: 'clear',
	},

	categories: {
		sport: 'Sport',
		food_and_drink: 'Food & drink',
		markets: 'Markets',
		community: 'Community',
		outdoors: 'Outdoors',
		wellness: 'Wellness',
		education: 'Education',
		nightlife: 'Nightlife',
		music: 'Music',
		arts_and_culture: 'Arts & culture',
		gaming: 'Gaming',
		social: 'Social',
	} satisfies Record<CategoryId, string>,

	categoryFallback: 'Unfiled',

	moods: {
		casual: 'nothing fancy',
		party: 'a party, allegedly',
		competitive: 'someone will lose',
		formal: 'dress like you mean it',
		goliardic: 'consequences unclear',
		academic: 'there will be slides',
		unknown: 'tone unreadable',
	} satisfies Record<Mood, string>,

	sections: {
		live: 'Happening now',
		soon: 'Within the hour',
		later: 'Later',
		past: 'Already over',
		undated: 'No date given',
	} satisfies Record<EventGroupId, string>,

	list: {
		loadingTitle: 'Asking around…',
		loadingBody: 'Checking what the town has admitted to so far.',
		errorTitle: 'That did not work.',
		errorBody: 'The server did not answer. It may be having a moment.',
		emptyTitle: 'Nothing. Absolutely nothing.',
		emptyBody:
			'Either the town is asleep or your filters are too strict. Historically it is the filters.',
	},

	row: {
		live: 'live',
		notOnMap: 'not on the map — no address given',
	},

	card: {
		back: 'Back to the list',
		liveBadge: 'happening now',
		when: 'When',
		where: 'Where',
		who: 'Who',
		mood: 'Vibe',
		notPlaced: 'Couldn’t be placed on the map.',
		estimatedEnd: ' (estimated end)',
		reportedOnce: 'Reported once',
		reportedTimes: (count: number) => `Reported ${count} times`,
		notFamilyFriendly: 'Flagged as not one for the kids.',
	},

	legend: {
		inWindow: 'in this window',
		withoutAddress: (count: number) => `${count} without an address`,
	},

	timeWindow: {
		presets: {
			now: 'Now',
			hours3: '±3h',
			today: 'Today',
			days2: '2 days',
		},
		lookBack: 'How far back to look',
		lookAhead: 'How far ahead to look',
		now: 'now',
	},

	sidebar: {
		collapse: 'Collapse the list',
		expand: 'Show the list',
		resizeSheet: 'Resize the list',
	},

	time: {
		noDate: 'no date given',
		sometimeToday: 'sometime today',
		sometimeOn: (day: string) => `sometime ${day}`,
		approximately: (time: string) => `around ${time}`,
		onDayAt: (day: string, time: string) => `${day}, ${time}`,
		tomorrow: 'tomorrow',
		yesterday: 'yesterday',
		endsIn: (gap: string) => `ends in ${gap}`,
		endsAround: (time: string) => `ends around ${time}`,
		startsIn: (gap: string) => `in ${gap}`,
		ago: (gap: string) => `${gap} ago`,
		minutes: (count: number) => `${count} min`,
		hours: (label: string) => `${label}h`,
		oneDay: 'a day',
		days: (count: number) => `${count} days`,
	},
} as const

export const LOCALE = 'en-GB'
