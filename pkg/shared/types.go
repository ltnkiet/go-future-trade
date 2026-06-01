package shared

type OperationResult struct {
	Success  bool
	Data     any
	Message  string
	Code     string
	HttpCode int
}

