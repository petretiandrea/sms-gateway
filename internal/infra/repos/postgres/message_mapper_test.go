package postgres

import (
	"testing"

	"sms-gateway/internal/domain"
)

func TestFailedAttemptKeepsWhetherItIsRetryable(t *testing.T) {
	for _, retryable := range []bool{true, false} {
		var entity messageEntity
		applyAttemptToEntity(&entity, domain.FailedAttempt{AttemptCount: 1, Reason: "boom", Retryable: retryable})

		got, ok := entityToAttempt(entity).(domain.FailedAttempt)
		if !ok {
			t.Fatalf("retryable=%v: stored failure did not come back as a FailedAttempt", retryable)
		}
		if got.Retryable != retryable {
			t.Fatalf("retryable = %v, want %v", got.Retryable, retryable)
		}
	}
}

func TestFailureStoredBeforeRetryableWasReportedIsRetryable(t *testing.T) {
	failure, count, reason := "failure", int32(1), "Error sending sms"
	entity := messageEntity{lastAttemptType: &failure, lastAttemptCount: &count, lastAttemptFailureReason: &reason}

	got, ok := entityToAttempt(entity).(domain.FailedAttempt)
	if !ok || !got.Retryable {
		t.Fatalf("got %#v, want a retryable FailedAttempt", got)
	}
}
