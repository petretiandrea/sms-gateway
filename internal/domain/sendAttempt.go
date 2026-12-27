package domain

type Attempt interface {
	AttemptNumber() int32
}

type SuccessAttempt struct {
	AttemptCount int32
	PhoneId      PhoneId
}

type FailedAttempt struct {
	AttemptCount int32
	PhoneId      PhoneId
	Reason       string
	// Retryable tells whether the message can still be sent after this failure. A message that
	// cannot is no longer pending, so it is not offered to the phone again.
	Retryable bool
}

func (s SuccessAttempt) AttemptNumber() int32 {
	return s.AttemptCount
}

func (f FailedAttempt) AttemptNumber() int32 {
	return f.AttemptCount
}

var (
	_ Attempt = (*FailedAttempt)(nil)
	_ Attempt = (*SuccessAttempt)(nil)
)
