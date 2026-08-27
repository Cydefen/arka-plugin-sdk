// Package arkaplugin contains safety-oriented helpers for Arka application plugins.
package arkaplugin

import (
	"errors"
	"regexp"
	"time"

	arkapluginv1 "github.com/Cydefen/arka-plugin-sdk/go/arkapluginv1"
)

const ProtocolVersion = "1.0.0"

var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,254}$`)

// ValidateLifecycle rejects unscoped, expired, or non-idempotent lifecycle calls.
func ValidateLifecycle(value *arkapluginv1.LifecycleContext, now time.Time) error {
	if value == nil || !identifierPattern.MatchString(value.GetRequestId()) ||
		!identifierPattern.MatchString(value.GetJobId()) ||
		!identifierPattern.MatchString(value.GetPluginInstanceId()) ||
		!identifierPattern.MatchString(value.GetIdempotencyKey()) {
		return errors.New("invalid plugin lifecycle scope")
	}
	deadline := time.UnixMilli(value.GetDeadlineUnixMillis())
	if !deadline.After(now) || deadline.After(now.Add(24*time.Hour)) {
		return errors.New("plugin lifecycle deadline is invalid")
	}
	return nil
}

// ValidateInstance enforces independent revisioned configuration instances.
func ValidateInstance(value *arkapluginv1.InstanceConfiguration) error {
	if value == nil || !identifierPattern.MatchString(value.GetPluginInstanceId()) ||
		!identifierPattern.MatchString(value.GetConfigRevisionId()) {
		return errors.New("invalid plugin instance identity")
	}
	if len(value.GetConfigJson()) == 0 || len(value.GetConfigJson()) > 1<<20 {
		return errors.New("plugin configuration must be between 1 byte and 1 MiB")
	}
	for name, handle := range value.GetSecretHandles() {
		if !identifierPattern.MatchString(name) || !identifierPattern.MatchString(handle) {
			return errors.New("invalid opaque secret handle")
		}
	}
	return nil
}
