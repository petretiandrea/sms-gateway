-- Whether the message can still be sent after its last failed attempt. NULL means it was not
-- reported (a success, no attempt, or a failure stored before the phone reported it), which is
-- treated as retryable.
ALTER TABLE sms_messages ADD COLUMN last_attempt_retryable BOOLEAN NULL;
