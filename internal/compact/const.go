package compact

const (
	// SingleResultLimit is the byte limit for one tool result before offloading.
	SingleResultLimit = 50000
	// MessageAggregateLimit is the byte limit for one RoleTool message.
	MessageAggregateLimit = 200000
	// SummaryReserve leaves room for the model's summary output.
	SummaryReserve = 20000
	// AutoSafetyMargin absorbs estimation error and next-turn growth.
	AutoSafetyMargin = 13000
	// ManualSafetyMargin is used for manual and emergency summary prechecks.
	ManualSafetyMargin = 3000
	// RecoveryFileLimit is the number of recent file snapshots to render.
	RecoveryFileLimit = 5
	// RecoveryTokensPerFile limits each rendered file snapshot.
	RecoveryTokensPerFile = 5000
	// RecentKeepTokens is the lower token bound for recent raw messages.
	RecentKeepTokens = 10000
	// RecentKeepMessages is the lower message count for recent raw messages.
	RecentKeepMessages = 5
	// MaxConsecutiveAutoCompactFailures trips automatic compacting.
	MaxConsecutiveAutoCompactFailures = 3
	// PTLRetryLimit is the number of one-group drops before percentage drops.
	PTLRetryLimit = 3
	// PTLDropPercentage controls percentage drops after direct retries.
	PTLDropPercentage = 0.2
	// EstimateCharsPerToken is the rough incremental token estimate.
	EstimateCharsPerToken = 3.5
	// PreviewHeadBytes limits preview head bytes in offloaded tool results.
	PreviewHeadBytes = 2048
	// PreviewHeadLines limits preview head lines in offloaded tool results.
	PreviewHeadLines = 20
)

const (
	DefaultAnthropicContextWindow = 200000
	DefaultOpenAIContextWindow    = 128000
)
